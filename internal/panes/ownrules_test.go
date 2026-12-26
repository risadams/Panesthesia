package panes

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLinesAreReadAsTheyAreTyped(t *testing.T) {
	for text, want := range map[string][]string{
		"color: red":                         {"color: red"},
		" color:red ;; gap : 4px; ":          {"color: red", "gap: 4px"},
		`content: "a;b:c"; width: calc(1px)`: {`content: "a;b:c"`, "width: calc(1px)"},
		"background: url(data:a;b)":          {"background: url(data:a;b)"},
		"":                                   nil,
		"red":                                {"?"},
	} {
		got, err := declared(text)
		var lines []string
		for _, line := range got {
			lines = append(lines, line.text())
		}
		if err != nil {
			lines = []string{"?"}
		}
		if !reflect.DeepEqual(lines, want) {
			t.Errorf("%q is %q, not %q", text, lines, want)
		}
	}
}

func TestARuleOfOnesOwnAndOtherWords(t *testing.T) {
	ctx, s, elsewhere := running(t)
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><meta name="viewport" content="width=device-width"><style>body { margin: 0; font: 16px/20px sans-serif } div { color: red }</style>
<div class="shelf">
  Bread
</div><p>Open <b>daily</b> from eight</p><div id="late"></div><script>setTimeout(() => (late.innerHTML = '<h2>Rye</h2>'), 600)</script>`))
	}))
	defer site.Close()
	open := func(s *Service) {
		t.Helper()
		if _, err := s.Open(ctx, site.URL); err != nil {
			t.Fatal(err)
		}
		s.Settle(ctx)
	}
	open(s)
	looks := func(s *Service, when, script, want string, wide ...string) {
		t.Helper()
		for id := 1; id <= 6; id++ {
			expected := want
			if id >= 4 && len(wide) > 0 {
				expected = wide[0]
			}
			eventually(ctx, t, fmt.Sprintf("%s, pane %d has %s", when, id, expected), func() bool {
				return strings.Trim(ask(ctx, t, s, id, script), `"`) == expected
			})
		}
	}
	const styles = "(({ color, order }) => [color, order].join(' '))(getComputedStyle(document.querySelector('.shelf')))"
	const words = "[document.querySelector('.shelf').textContent.trim(), document.querySelector('h2')?.textContent].join()"

	// For a width, and on top of the site's own.
	if err := s.AddRule(ctx, 4, ".shelf", 1000, 0, "color: blue; order: 2"); err != nil {
		t.Fatal(err)
	}
	looks(s, "written", styles, "rgb(255, 0, 0) 0", "rgb(0, 0, 255) 2")
	if got, err := s.Point(ctx, 4, 100, 10, true); err != nil || got.Name != "div.shelf" {
		t.Fatalf("got %+v, %v", got, err)
	}
	rules, err := s.Rules(ctx, 4)
	if err != nil || len(rules) != 2 {
		t.Fatalf("got %+v, %v", rules, err)
	}
	own := rules[0]
	if own.File != "yours" || own.Selector != ".shelf" || own.Fixed || !reflect.DeepEqual(own.Around, []string{"@media (min-width: 1000px)"}) || !reflect.DeepEqual(own.Declarations, []Declaration{{"color", "blue", false, false}, {"order", "2", false, false}}) {
		t.Errorf("got %+v", own)
	}
	// Its lines are changed as any rule's are, and one that is off is still listed.
	for _, change := range []Change{{Line: 1, Text: "order: 2", Off: true}, {Line: 0, Text: "color: green"}, {Line: -1, Text: "gap: 3px"}} {
		if err := s.Edit(ctx, 4, own.Where, change); err != nil {
			t.Fatal(err)
		}
	}
	looks(s, "changed", styles, "rgb(255, 0, 0) 0", "rgb(0, 128, 0) 0")
	if rules, err = s.Rules(ctx, 4); err != nil || !reflect.DeepEqual(rules[0].Declarations, []Declaration{{"color", "green", false, false}, {"order", "2", true, false}, {"gap", "3px", false, false}}) {
		t.Errorf("got %+v, %v", rules, err)
	}
	for _, bad := range [][2]string{{".shelf {} body", "color: red"}, {"..", "color: red"}, {".shelf", "color: nothing"}, {".shelf", ""}, {".shelf", "color: red } body { color: blue"}, {"", "color: red"}} {
		if err := s.AddRule(ctx, 4, bad[0], 0, 0, bad[1]); err == nil {
			t.Errorf("%q was taken", bad)
		}
	}

	// Other words, and only words.
	if got, err := s.Words(ctx, 4); err != nil || got != "Bread" {
		t.Errorf("it says %q, %v", got, err)
	}
	for _, text := range []string{"Loaf", "<b>Brot</b> $&"} {
		if err := s.Reword(ctx, 4, text); err != nil {
			t.Fatal(err)
		}
	}
	looks(s, "reworded", words, "<b>Brot</b> $&,Rye")
	if got, err := s.Point(ctx, 4, 30, 45, true); err != nil || got.Name != "p" {
		t.Fatalf("got %+v, %v", got, err)
	}
	if _, err := s.Words(ctx, 4); err == nil {
		t.Error("words in several parts were taken for one")
	}
	if got, err := s.Point(ctx, 4, 20, 85, true); err != nil || got.Name != "h2" {
		t.Fatalf("got %+v, %v", got, err)
	}
	if err := s.Reword(ctx, 4, "Roggen"); err != nil {
		t.Fatal(err)
	}
	const all = "<b>Brot</b> $&,Roggen"
	looks(s, "both", words, all)
	got := s.Changes()
	if len(got) != 3 || got[0].Kind != "own" || got[1].Kind != "words" || got[1].From != "Bread" || got[1].To != "<b>Brot</b> $&" || got[1].Selector != "div.shelf" || got[2].To != "Roggen" {
		t.Errorf("got %+v", got)
	}

	// All of it is there again after loading, also what the page writes late, and in the next launch.
	if err := s.Go(ctx, "reload"); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	looks(s, "loaded again", words, all)
	looks(s, "loaded again", styles, "rgb(255, 0, 0) 0", "rgb(0, 128, 0) 0")
	if err := s.ServiceShutdown(); err != nil {
		t.Fatal(err)
	}
	next := NewService(s.find, filepath.Dir(s.kept.path), s.tell)
	t.Cleanup(func() { _ = next.ServiceShutdown() })
	if _, err := next.Panes(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := next.Open(ctx, elsewhere); err != nil {
		t.Fatal(err)
	}
	if got := next.Changes(); len(got) != 0 {
		t.Errorf("on another site there are %+v", got)
	}
	open(next)
	looks(next, "in the next launch", words, all)
	looks(next, "in the next launch", styles, "rgb(255, 0, 0) 0", "rgb(0, 128, 0) 0")
	eventually(ctx, t, "none is missing", func() bool {
		for _, one := range next.Changes() {
			if len(one.Missing) > 0 {
				return false
			}
		}
		return len(next.Changes()) == 3
	})
	if err := next.Revert(ctx, next.Changes()[1].ID); err != nil {
		t.Fatal(err)
	}
	looks(next, "one undone", words, "Bread,Roggen")
	if err := next.Revert(ctx, 0); err != nil || len(next.Changes()) != 0 {
		t.Errorf("%v, and there is still %+v", err, next.Changes())
	}
	looks(next, "undone", words, "Bread,Rye")
	looks(next, "undone", styles, "rgb(255, 0, 0) 0")
}
