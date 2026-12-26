package panes

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestWhatIsMarkedOverAPage(t *testing.T) {
	ctx, s, _ := running(t)
	var mu sync.Mutex
	told := map[int]Marks{}
	s.tell.Marked = func(marks Marks) {
		mu.Lock()
		defer mu.Unlock()
		told[marks.Pane] = marks
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><style>body { margin: 0; font: 16px/20px sans-serif } * { margin: 0 }</style>
			<h1 style="height: 40px">Shop</h1><h3 style="height: 40px">Bread</h3><p style="color: #999; height: 20px">Faint</p>
			<button style="width: 30px; height: 20px; padding: 0; border: 0; display: block">Buy</button><a href="/x" tabindex="2" style="display: block; height: 50px">First</a>
			<div style="height: 3000px"></div><h2 id="late" style="height: 40px">Below</h2>`))
	}))
	defer server.Close()
	if _, err := s.Open(ctx, server.URL); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	marks := func(id int) []string {
		mu.Lock()
		defer mu.Unlock()
		all := []string{}
		for _, mark := range told[id].Marks {
			all = append(all, fmt.Sprintf("%s %s %v at %v", mark.Kind, mark.Label, mark.Bad, mark.Box.Y))
		}
		slices.Sort(all)
		return all
	}
	becomes := func(id int, want ...string) {
		t.Helper()
		deadline := time.Now().Add(10 * time.Second)
		for !slices.Equal(marks(id), want) {
			if time.Now().After(deadline) {
				t.Fatalf("pane %d has\n%s", id, strings.Join(marks(id), "\n"))
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	for id := range 6 {
		if err := s.Show(ctx, id+1, 200, 200, 1); err != nil {
			t.Fatal(err)
		}
	}

	if err := s.Mark([]string{"faint", "small", "order", "headings"}); err != nil {
		t.Fatal(err)
	}
	all := []string{"faint 2.8:1 true at 80", "headings h1 false at 0", "headings h3 true at 40", "order 1 true at 120", "order 2 false at 100", "small 30 × 20 true at 100"}
	becomes(1, all...)
	becomes(5, slices.DeleteFunc(slices.Clone(all), func(one string) bool { return strings.HasPrefix(one, "small") })...) // It has no touch screen.

	// They move with the page, and only those in sight are told of.
	ask(ctx, t, s, 1, "scrollTo(0, 90)")
	becomes(1, "faint 2.8:1 true at -10", "order 1 true at 30", "order 2 false at 10", "small 30 × 20 true at 10")
	// What the page does is found out.
	ask(ctx, t, s, 1, "document.querySelector('p').remove(); scrollTo(0, 0)")
	becomes(1, "headings h1 false at 0", "headings h3 true at 40", "order 1 true at 100", "order 2 false at 80", "small 30 × 20 true at 80")

	if err := s.Mark([]string{"stacked"}); err != nil {
		t.Fatal(err)
	}
	ask(ctx, t, s, 1, "const [h1, h3] = document.querySelectorAll('h1, h3'); h1.style.cssText += 'position: relative; z-index: 3'; h3.style.cssText += 'z-index: 4'; document.querySelector('button').style.opacity = 0.9")
	becomes(1, "stacked 3 false at 0", "stacked 4 does nothing true at 40", "stacked opacity false at 80")

	if err := s.Mark([]string{"boxes"}); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "every element in sight has a box", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(told[5].Boxes) == 8 && len(told[5].Marks) == 0
	})
	if got := ask(ctx, t, s, 1, "document.documentElement.outerHTML.includes('mark') || document.adoptedStyleSheets.length > 0"); got != "false" {
		t.Error("something was put into the page")
	}

	// Another page has its own, and once it ends nothing more is told.
	if _, err := s.Open(ctx, server.URL+"/other"); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	if err := s.Mark([]string{"headings"}); err != nil {
		t.Fatal(err)
	}
	becomes(1, "headings h1 false at 0", "headings h3 true at 40")
	if err := s.Mark(nil); err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	mu.Lock()
	clear(told)
	mu.Unlock()
	ask(ctx, t, s, 1, "scrollTo(0, 50)")
	time.Sleep(500 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if len(told) > 0 {
		t.Errorf("after it ended %v was told", told)
	}
	if s.Mark([]string{"nonsense"}) == nil {
		t.Error("nonsense can be marked")
	}
}
