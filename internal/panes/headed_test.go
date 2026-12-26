package panes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHeadersThatMayBeSecretAreCovered(t *testing.T) {
	for name, want := range map[string][2]bool{ // Sent, and got.
		"Accept": {false, false}, "User-Agent": {false, false}, "sec-ch-ua-platform": {false, false}, ":path": {false, false},
		"Cookie": {true, true}, "authorization": {true, true}, "X-Api-Key": {true, true}, "X-Shop-Thing": {true, false}, "X-Accept": {true, false},
		"Set-Cookie": {true, true}, "Sec-WebSocket-Protocol": {true, false}, "WWW-Authenticate": {true, false}, "Access-Control-Allow-Credentials": {true, false},
	} {
		if got := [2]bool{secretive(name, true), secretive(name, false)}; got != want {
			t.Errorf("%s: got %v, not %v", name, got, want)
		}
	}
}

func TestTheHeadersOfARequest(t *testing.T) {
	ctx, s, _ := running(t)
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			http.SetCookie(w, &http.Cookie{Name: "basket", Value: "three-loaves", HttpOnly: true})
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<!doctype html><link rel="icon" href="data:,"><script>fetch('/old', { headers: { 'X-Shop': 'rye' } })</script>`))
		case "/old":
			w.Header().Set("X-Hop", "first")
			http.Redirect(w, r, "/new", http.StatusFound)
		case "/new":
			w.Header().Set("X-Hop", "second")
			w.Header().Add("Set-Cookie", "a=1")
			w.Header().Add("Set-Cookie", "b=2")
			_, _ = w.Write([]byte("{}"))
		}
	}))
	defer site.Close()
	if _, err := s.Open(ctx, site.URL); err != nil {
		t.Fatal(err)
	}
	// headers returns those of a request in the first pane, by their names in lower case.
	headers := func(name string) (id int, sent, got map[string]HeaderLine) {
		for _, request := range s.Requests() {
			if request.Name != name {
				continue
			}
			all, err := s.HeadersOf(request.ID, 1)
			if err != nil {
				return 0, nil, nil
			}
			sent, got = map[string]HeaderLine{}, map[string]HeaderLine{}
			for _, one := range all.Sent {
				sent[strings.ToLower(one.Name)] = one
			}
			for _, one := range all.Got {
				got[strings.ToLower(one.Name)] = one
			}
			return request.ID, sent, got
		}
		return 0, nil, nil
	}
	eventually(ctx, t, "each hop has its own", func() bool {
		_, old, first := headers("old")
		_, sent, got := headers("new")
		return first["x-hop"].Value == "first" && got["x-hop"].Value == "second" && old["cookie"].Covered && sent["cookie"].Covered && got["set-cookie"].Covered
	})
	id, sent, got := headers("new")
	if sent["cookie"].Value != "" || !sent["x-shop"].Covered || sent["user-agent"].Value == "" || got["set-cookie"].Value != "" {
		t.Errorf("sent %+v, got %+v", sent, got)
	}
	if value, err := s.Uncover(id, 1, true, sent["cookie"].Name); err != nil || !strings.Contains(value, "basket=three-loaves") {
		t.Errorf("the cookie is %q, %v", value, err)
	}
	if value, err := s.Uncover(id, 1, false, got["set-cookie"].Name); err != nil || value != "a=1\nb=2" {
		t.Errorf("what was set is %q, %v", value, err)
	}
	if err := s.Remove(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := s.HeadersOf(id, 1); err == nil {
		t.Error("they are still there after the pane went")
	}
}
