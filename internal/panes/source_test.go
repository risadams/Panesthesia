package panes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestTheSourceAsItWasSentAndAsItIs(t *testing.T) {
	ctx, s, _ := running(t)
	if _, err := s.Source(ctx, 1); err == nil {
		t.Error("an empty pane has a source")
	}
	const markup = "<!DOCTYPE html>\n<html><head><title>Caf\u00e9</title></head><body>\n<p id=hours>Closed</p>\n<script>hours.textContent = 'Open'</script></body></html>"
	var served atomic.Int32
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/old" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Path == "/old" {
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}
		served.Add(1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write([]byte(markup))
	}))
	defer site.Close()
	if _, err := s.Open(ctx, site.URL+"/old"); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	var got Source
	for _, id := range []int{1, 5} {
		eventually(ctx, t, "it came", func() bool {
			var err error
			got, err = s.Source(ctx, id)
			return err == nil
		})
		if got.Sent != markup || got.Cut || !strings.HasPrefix(got.Now, "<!DOCTYPE html>\n<html>") || !strings.Contains(got.Now, `<p id="hours">Open</p>`) {
			t.Errorf("got %+v", got)
		}
	}
	// Another address of the same page is no other page.
	ask(ctx, t, s, 1, "history.pushState(null, '', '/elsewhere')")
	if got, err := s.Source(ctx, 1); err != nil || got.Sent != markup {
		t.Errorf("got %+v, %v", got, err)
	}
	if asked := served.Load(); asked != 6 {
		t.Errorf("the server was asked %d times", asked)
	}
}
