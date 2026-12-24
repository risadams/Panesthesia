package panes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestTheElementsOfAPageAreATree(t *testing.T) {
	ctx, s, _ := running(t)
	var grown atomic.Int32
	s.tell.Grown = func(pane int) {
		if pane == 4 {
			grown.Add(1)
		}
	}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		if r.URL.Path == "/frame" {
			_, _ = w.Write([]byte(`<!doctype html><p id="inner">In a frame</p>`))
			return
		}
		_, _ = w.Write([]byte(`<!doctype html><meta name="viewport" content="width=device-width"><title>Shop</title>
			<main id="shop"><ul class="shelf"><li>Rye</li><li class="last">Brioche</li></ul><p hidden>Sold out</p></main>
			<x-card></x-card><iframe src="/frame"></iframe><div style="height: 3000px"></div><footer>Bye <b>now</b></footer>
			<script>document.querySelector('x-card').attachShadow({ mode: 'open' }).innerHTML = '<i>Shade</i>'</script>`))
	}))
	defer site.Close()
	if _, err := s.Open(ctx, site.URL); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	tree := func(flip int) Layers {
		t.Helper()
		got, err := s.Layers(ctx, 4, flip)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	drawn := func(tree Layers) string {
		var all strings.Builder
		for _, row := range tree.Rows {
			all.WriteString(strings.Repeat(" ", row.Depth) + map[bool]string{true: map[bool]string{true: "-", false: "+"}[row.Open]}[row.Kids] + row.Tag + row.Name)
			if row.Text != "" {
				all.WriteString(" '" + row.Text + "'")
			}
			if row.Hidden {
				all.WriteString(" hidden")
			}
			if row.Picked {
				all.WriteString(" picked")
			}
			all.WriteString("\n")
		}
		return all.String()
	}
	find := func(tree Layers, name string) int {
		t.Helper()
		for _, row := range tree.Rows {
			if row.Tag+row.Name == name {
				return row.ID
			}
		}
		t.Fatalf("there is no %s in\n%s", name, drawn(tree))
		return 0
	}
	first := tree(0)
	if got, want := drawn(first), "-html\n -body\n  +main#shop\n  +x-card\n  +iframe\n  div\n  +footer 'Bye'\n"; got != want {
		t.Errorf("got\n%s", got)
	}
	tree(find(first, "x-card"))
	tree(find(first, "iframe"))
	if got := drawn(tree(find(first, "main#shop"))); got != "-html\n -body\n  -main#shop\n   +ul.shelf\n   p 'Sold out' hidden\n  -x-card\n   i 'Shade'\n  -iframe\n   +html\n  div\n  +footer 'Bye'\n" {
		t.Errorf("got\n%s", got)
	}
	tree(find(first, "main#shop"))

	// What is picked in a pane is in sight in the tree, and what is picked in the tree is in every pane.
	got, err := s.Point(ctx, 4, 100, 25, true)
	if err != nil || got.Name != "li" {
		t.Fatalf("got %+v, %v", got, err)
	}
	if all := drawn(tree(0)); !strings.Contains(all, "\n    li 'Rye' picked\n    li.last 'Brioche'\n") {
		t.Errorf("got\n%s", all)
	}
	if got, err = s.PointLayer(ctx, 4, find(first, "footer"), true); err != nil || got.Name != "footer" || len(got.Shapes) != 6 {
		t.Fatalf("got %+v, %v", got, err)
	}
	for i, shape := range got.Shapes {
		if shape.Problem != "" || shape.Box.Y < 0 || shape.Box.Y >= float64(reference[i].Height) {
			t.Errorf("pane %d has it at %v %s", shape.Pane, shape.Box, shape.Problem)
		}
	}
	if got, err = s.PointLayer(ctx, 4, find(tree(0), "p"), true); err != nil || got.Name != "p" {
		t.Fatalf("got %+v, %v", got, err)
	}
	for _, shape := range got.Shapes {
		if shape.Problem != "hidden" {
			t.Errorf("pane %d says %q of what is hidden", shape.Pane, shape.Problem)
		}
	}

	// It is said once that there is something new, until the tree is asked for again.
	before := grown.Load()
	ask(ctx, t, s, 4, "document.querySelector('ul').append(document.createElement('hr'))")
	eventually(ctx, t, "it is said", func() bool { return grown.Load() == before+1 })
	if all := drawn(tree(0)); !strings.Contains(all, "    hr\n") {
		t.Errorf("got\n%s", all)
	}
	if err := s.Go(ctx, "reload"); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "a new page is said", func() bool { return grown.Load() > before+1 })
	if got, err := s.PointLayer(ctx, 4, find(first, "footer"), false); err != nil || got.Shapes[0].Problem != "missing" {
		t.Errorf("what was in the page before is %+v, %v", got, err)
	}
}
