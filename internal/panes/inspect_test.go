package panes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func TestAnElementIsInspectedInEveryPane(t *testing.T) {
	ctx, s, _ := running(t)
	var mu sync.Mutex
	told := map[int]Shape{}
	s.tell.Shaped = func(shape Shape) {
		mu.Lock()
		defer mu.Unlock()
		told[shape.Pane] = shape
	}
	latest := func(pane int) Shape {
		mu.Lock()
		defer mu.Unlock()
		return told[pane]
	}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><meta name="viewport" content="width=device-width">
			<style>body { margin: 0; height: 4000px } .shelf { margin: 10px 20px; padding: 5px; border: 1px solid; height: 60px; font-size: 16px }
			@media (min-width: 1000px) { .shelf { font-size: 20px; width: 500px } .small { display: none } }</style>
			<main id="shop"><div class="shelf wood">Bread</div><p class="small">Only on a phone</p></main>`))
	}))
	defer site.Close()
	if _, err := s.Open(ctx, site.URL); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	for id := 1; id <= 6; id++ { // Only one that is drawn is looked at again.
		if err := s.Show(ctx, id, 200, 200, 1); err != nil {
			t.Fatal(err)
		}
	}
	value := func(shape Shape, name string) string {
		for _, style := range shape.Styles {
			if style.Name == name {
				return style.Value
			}
		}
		return ""
	}

	got, err := s.Point(ctx, 4, 100, 30, false)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "div.shelf.wood" || !reflect.DeepEqual(got.Path, []string{"html", "body", "main#shop"}) || len(got.Shapes) != 6 {
		t.Fatalf("got %+v", got)
	}
	for i, shape := range got.Shapes {
		width, size := 390.0-40, "16px"
		switch shape.Pane {
		case 2:
			width = 430 - 40
		case 3:
			width = 768 - 40
		case 4, 5, 6:
			width, size = 512, "20px"
		}
		if shape.Pane != i+1 || shape.Problem != "" || shape.Box != (Box{20, 10, width, 72}) || value(shape, "font-size") != size ||
			shape.Margin != [4]float64{10, 20, 10, 20} || shape.Padding != [4]float64{5, 5, 5, 5} || shape.Border != [4]float64{1, 1, 1, 1} {
			t.Errorf("got %+v", shape)
		}
	}
	// What was only pointed at isn't followed.
	if wanted, _ := s.picking(); wanted != nil {
		t.Errorf("it picked %s", wanted)
	}

	if got, err = s.Point(ctx, 1, 50, 106, true); err != nil || got.Name != "p.small" {
		t.Fatalf("got %+v, %v", got, err)
	}
	for _, shape := range got.Shapes {
		if want := map[bool]string{true: "", false: "hidden"}[shape.Pane < 4]; shape.Problem != want {
			t.Errorf("pane %d: %q", shape.Pane, shape.Problem)
		}
	}

	// It is where it is, whatever happens to the page.
	if _, err = s.Point(ctx, 4, 100, 30, true); err != nil {
		t.Fatal(err)
	}
	ask(ctx, t, s, 2, "scrollTo(0, 5)")
	eventually(ctx, t, "it scrolls", func() bool { return latest(2).Box.Y == 5 })
	ask(ctx, t, s, 5, "document.querySelector('.shelf').style.fontSize = '30px'")
	eventually(ctx, t, "it changes", func() bool { return value(latest(5), "font-size") == "30px" })
	if err := s.Change(ctx, Pane{ID: 6, Width: 900, Height: 600}); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "the pane is narrower", func() bool { // There may be a scroll bar.
		return latest(6).Box.Width > 800 && value(latest(6), "font-size") == "16px"
	})
	ask(ctx, t, s, 3, "document.querySelector('main').innerHTML = '<b>Sold out</b>'")
	eventually(ctx, t, "it goes", func() bool { return latest(3).Problem == "missing" })
	if err := s.Go(ctx, "reload"); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "it is found again", func() bool { return latest(3).Problem == "" && value(latest(5), "font-size") == "20px" })

	s.Unpick()
	eventually(ctx, t, "the last look is over", func() bool { return !s.pages[1].shaping.due.Load() })
	s.reshape(s.pages[1])
	if s.pages[1].shaping.due.Load() {
		t.Error("it looks at what nobody has picked")
	}
}

func TestInspectingScrollsToWhatIsOutOfSight(t *testing.T) {
	ctx, s, at := running(t)
	if _, err := s.Open(ctx, at+"/text"); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	var at20 struct{ X, Y float64 }
	place := ask(ctx, t, s, 6, `(() => { const p = document.querySelectorAll('p')[20]; p.scrollIntoView({ block: 'center' }); const box = p.getBoundingClientRect(); return { X: box.x + 5, Y: box.y + 5 } })()`)
	if err := json.Unmarshal([]byte(place), &at20); err != nil {
		t.Fatal(err)
	}
	got, err := s.Point(ctx, 6, at20.X, at20.Y, true)
	if err != nil || !strings.HasPrefix(got.Name, "p") {
		t.Fatalf("got %s at %s, %v", got.Name, place, err)
	}
	for _, shape := range got.Shapes {
		pane := reference[shape.Pane-1]
		if shape.Problem != "" || shape.Box.Y+shape.Box.Height <= 0 || shape.Box.Y >= float64(pane.Height) {
			t.Errorf("pane %d has it at %v %s", shape.Pane, shape.Box, shape.Problem)
		}
	}
}
