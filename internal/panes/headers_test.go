package panes

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// told keeps what a server was sent in one header, by path.
type toldServer struct {
	*httptest.Server
	mu   sync.Mutex
	sent map[string]string
}

func (s *toldServer) got(path string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, came := s.sent[path]
	return value, came
}

func telling(t *testing.T, page func(path string, w http.ResponseWriter)) *toldServer {
	made := &toldServer{sent: map[string]string{}}
	made.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		made.mu.Lock()
		made.sent[r.URL.Path] = r.Header.Get("X-Staging-Key") + "|" + strings.Join(r.Header.Values("Accept-Language"), ",")
		made.mu.Unlock()
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/html")
		page(r.URL.Path, w)
	}))
	t.Cleanup(made.Close)
	return made
}

func TestAHeaderGoesToItsOwnSiteOnly(t *testing.T) {
	ctx, s, _ := running(t)
	other := telling(t, func(string, http.ResponseWriter) {})
	elsewhere := strings.Replace(other.URL, "127.0.0.1", "localhost", 1)
	site := telling(t, func(path string, w http.ResponseWriter) {
		switch path {
		case "/":
			// What it loads from itself and from another site, and what itself sends on to another.
			_, _ = fmt.Fprintf(w, `<!doctype html><script src="/own.js"></script><script src="%s/theirs.js"></script><script>new Worker("/worker.js")</script><img src="/away"><iframe src="%s/frame"></iframe>`, elsewhere, elsewhere)
		case "/worker.js":
			w.Header().Set("Content-Type", "text/javascript")
			_, _ = fmt.Fprint(w, "fetch('/by-worker')")
		case "/away":
			w.Header().Set("Location", elsewhere+"/sent-on")
			w.WriteHeader(http.StatusFound)
		}
	})
	const secret = "not-for-others"
	if _, err := s.SendHeader(Header{Site: site.URL + "/some/page", Name: "x-staging-key"}, secret); err != nil {
		t.Fatal(err)
	}
	all, err := s.SendHeader(Header{Site: site.URL, Name: "accept-language"}, "tlh")
	if err != nil || len(all) != 2 || all[0].Site != site.URL {
		t.Fatalf("%v, %v", all, err)
	}
	if _, err := s.Open(ctx, site.URL); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "everything was asked for", func() bool {
		_, sent := other.got("/sent-on")
		_, framed := other.got("/frame")
		_, theirs := other.got("/theirs.js")
		_, worked := site.got("/by-worker")
		return sent && framed && theirs && worked
	})
	for _, path := range []string{"/", "/own.js", "/away", "/by-worker"} {
		if got, _ := site.got(path); got != secret+"|tlh" {
			t.Errorf("%s was sent %q", path, got)
		}
	}
	for _, path := range []string{"/theirs.js", "/frame", "/sent-on"} {
		if got, _ := other.got(path); strings.Contains(got, secret) || strings.Contains(got, "tlh") {
			t.Errorf("another site was sent %q for %s", got, path)
		}
	}

	// A pane that comes later sends it too, and once it is stopped none does.
	if _, err := s.Add(ctx, Pane{Width: 500, Height: 500}); err != nil {
		t.Fatal(err)
	}
	for _, header := range all {
		if all, err = s.StopHeader(header); err != nil {
			t.Fatal(err)
		}
	}
	if len(all) != 0 {
		t.Errorf("%v are left", all)
	}
	if _, err := s.Open(ctx, site.URL+"/after"); err != nil {
		t.Fatal(err)
	}
	if got, came := site.got("/after"); !came || strings.Contains(got, secret) {
		t.Errorf("without the header the site was sent %q", got)
	}
}

func TestHeadersThatAreKept(t *testing.T) {
	folder := t.TempDir()
	s := NewService(nil, folder, Tell{})
	file := filepath.Join(folder, "headers.json")
	for name, keep := range map[string]bool{"X-Kept": true, "X-Gone": false} {
		if _, err := s.SendHeader(Header{Site: "staging.example.com", Name: name, Keep: keep}, "value of "+name); err != nil {
			t.Fatal(err)
		}
	}
	written, err := os.ReadFile(file)
	if err != nil || !strings.Contains(string(written), "value of X-Kept") || strings.Contains(string(written), "X-Gone") {
		t.Errorf("the file has %s (%v)", written, err)
	}
	next := NewService(nil, folder, Tell{})
	if all := next.Headers(); len(all) != 1 || all[0] != (Header{"https://staging.example.com", "X-Kept", true}) {
		t.Errorf("at the next launch there are %v", all)
	}
	if got := next.headers.of("https://staging.example.com"); got["X-Kept"] != "value of X-Kept" {
		t.Errorf("the next launch sends %v", got)
	}
	if _, err := next.StopHeader(Header{Site: "https://staging.example.com", Name: "x-kept"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Errorf("nothing is kept, and the file is still there (%v)", err)
	}
	for _, wrong := range []struct{ site, name, value string }{
		{"example.com", "Cookie", "a=b"}, {"example.com", "Sec-Fetch-Site", "none"}, {"example.com", "two words", "x"}, {"example.com", "X-A", ""},
		{"example.com", "X-A", "a\r\nX-B: c"}, {"javascript:x", "X-A", "b"}, {"", "X-A", "b"},
	} {
		if _, err := s.SendHeader(Header{Site: wrong.site, Name: wrong.name}, wrong.value); err == nil {
			t.Errorf("%q was accepted", wrong)
		}
	}
}
