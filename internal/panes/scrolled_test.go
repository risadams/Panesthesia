package panes

import (
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestTheWindowKnowsHowFarAPaneIsScrolled(t *testing.T) {
	ctx, s, _ := running(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = fmt.Fprint(w, `<!doctype html><meta name="viewport" content="width=device-width"><div style="width:3000px;height:5000px;background:linear-gradient(#080,#008)">`)
	}))
	defer server.Close()
	var mu sync.Mutex
	said := map[int]Scrolled{}
	s.tell.Scrolled = func(now Scrolled) {
		mu.Lock()
		defer mu.Unlock()
		said[now.Pane] = now
	}
	// A phone's page is told that its screen is denser. It is still the page's own pixels that count.
	phone := s.panes[0]
	phone.Density = 3
	if err := s.Change(ctx, phone); err != nil {
		t.Fatal(err)
	}
	if err := s.Show(ctx, 1, phone.Width, phone.Height, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open(ctx, server.URL); err != nil {
		t.Fatal(err)
	}
	ready(ctx, t, s, 1, "/")
	is := func(x, y float64) func() bool {
		return func() bool {
			mu.Lock()
			defer mu.Unlock()
			now, known := said[1]
			return known && math.Abs(now.X-x) < 1 && math.Abs(now.Y-y) < 1 && now.Scale > 0
		}
	}
	evaluate(ctx, t, s, 1, `scrollTo(0, 100), 0`, new(int))
	s.FollowScrolling(true)
	eventually(ctx, t, "it is told where the pane is", is(0, 100))
	evaluate(ctx, t, s, 1, `scrollTo(70, 1234), 0`, new(int))
	eventually(ctx, t, "it is told that it scrolled", is(70, 1234))
	s.FollowScrolling(false)
}
