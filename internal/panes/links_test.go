package panes

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

func TestWhereLinksGo(t *testing.T) {
	ctx, s, _ := running(t)
	var asked, cookies atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			http.SetCookie(w, &http.Cookie{Name: "signed", Value: "in", Path: "/"})
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<!doctype html><h1 id="here">Shop</h1><a name="old"></a>
				<a id="a" href="/fine">Fine</a><a href="/fine#part">Again</a><a href="/gone">Gone</a><a href="/moved">Moved</a>
				<a href="#here">Here</a><a href="#old">Old</a><a href="#top">Top</a><a href="#">Nothing</a><a href="#/route">Route</a><a href="#nowhere">Lost</a>
				<a href="mailto:a@b.example">Mail</a><a href="javascript:void 0">Script</a><a href="http://[">Bad</a><a>No link</a>
				<x-card></x-card><script>document.querySelector('x-card').attachShadow({ mode: 'open' }).innerHTML = '<a href="/shade">Shade</a>'</script>`))
			return
		case "/favicon.ico": // The panes ask for it by themselves, with the site's cookies.
			w.WriteHeader(http.StatusNotFound)
			return
		case "/moved":
			http.Redirect(w, r, "/fine", http.StatusFound)
		case "/fine", "/shade":
			w.Header().Set("Content-Type", "application/zip") // What a link downloads isn't waited for.
			for range 1000 {
				if _, err := w.Write(make([]byte, 100_000)); err != nil {
					break
				}
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
		asked.Add(1)
		if len(r.Cookies()) > 0 {
			cookies.Add(1)
		}
	}))
	defer server.Close()
	if _, err := s.Open(ctx, server.URL); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	before := asked.Load()
	all := s.Links(ctx)
	if len(all) != len(reference) {
		t.Fatalf("%d panes were looked at", len(all))
	}
	got := []string{}
	for _, link := range all[0].Links {
		got = append(got, fmt.Sprintf("%s %d %s %s", strings.TrimPrefix(link.Address, server.URL), len(link.Layers), link.Text, link.Problem))
	}
	want := []string{"/fine 2 Fine ", "/gone 1 Gone ", "/moved 1 Moved ", "/#nowhere 1 Lost part", "http://[ 1 Bad address", "/shade 1 Shade "}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s", strings.Join(got, "\n"))
	}
	if now := asked.Load(); now != before {
		t.Errorf("%d were asked for before anyone wanted it", now-before)
	}

	for path, want := range map[string]Followed{"/fine": {Status: 200}, "/moved": {Status: 200}, "/gone": {Status: 404}} {
		if got, err := s.Follow(ctx, server.URL+path); err != nil || got != want {
			t.Errorf("%s: %+v, %v", path, got, err)
		}
	}
	if cookies.Load() > 0 {
		t.Error("the site was sent its cookies")
	}
	closed := httptest.NewServer(nil)
	closed.Close()
	if got, err := s.Follow(ctx, closed.URL); err != nil || got.Problem != "unreachable" {
		t.Errorf("with no server: %+v, %v", got, err)
	}
	secret := httptest.NewTLSServer(nil)
	defer secret.Close()
	if got, err := s.Follow(ctx, secret.URL); err != nil || got.Problem != "certificate" {
		t.Errorf("with a certificate of nobody's: %+v, %v", got, err)
	}
	if _, err := s.Follow(ctx, "file:///etc/passwd"); err == nil {
		t.Error("a file was followed")
	}
}
