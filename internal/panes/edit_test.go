package panes

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

func TestARuleIsChangedInEveryPane(t *testing.T) {
	ctx, s, _ := running(t)
	const css = "/* caf\u00e9 \U0001F35E */ .shelf { color: red;\n  margin:\n4px }\n@media (min-width: 1000px) {\n  .shelf { font-size: 20px; }\n}\n"
	var file atomic.Value
	file.Store(css)
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/shop.css" {
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			_, _ = w.Write([]byte(file.Load().(string)))
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><meta name="viewport" content="width=device-width"><link rel="stylesheet" href="/shop.css?v=1">
<style>body { margin: 0 }
.shelf { padding: 1px }</style><div class="shelf">Bread</div>`))
	}))
	defer site.Close()
	if _, err := s.Open(ctx, site.URL); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	if got, err := s.Point(ctx, 4, 100, 10, true); err != nil || got.Name != "div.shelf" {
		t.Fatalf("got %+v, %v", got, err)
	}

	rules := func(pane int) []Ruled {
		t.Helper()
		all, err := s.Rules(ctx, pane)
		if err != nil {
			t.Fatal(err)
		}
		return all
	}
	// The one that wins is first, and what doesn't hold in a pane isn't there.
	wide, narrow := rules(4), rules(1)
	if len(wide) != 3 || len(narrow) != 2 {
		t.Fatalf("got %+v and %+v", wide, narrow)
	}
	for i, want := range []struct {
		file   string
		line   int
		around []string
		lines  []Declaration
	}{
		{"the page", 3, []string{}, []Declaration{{"padding", "1px", false, false}}},
		{"shop.css", 5, []string{"@media (min-width: 1000px)"}, []Declaration{{"font-size", "20px", false, false}}},
		{"shop.css", 1, []string{}, []Declaration{{"color", "red", false, false}, {"margin", "4px", false, false}}},
	} {
		got := wide[i]
		if got.File != want.file || got.Line != want.line || got.Selector != ".shelf" || got.Fixed || !reflect.DeepEqual(got.Around, want.around) || !reflect.DeepEqual(got.Declarations, want.lines) {
			t.Errorf("rule %d: got %+v", i, got)
		}
	}

	style := func(pane int, name string) string {
		return strings.Trim(ask(ctx, t, s, pane, "getComputedStyle(document.querySelector('.shelf'))['"+name+"']"), `"`)
	}
	everywhere := func(when, name, want string, but ...int) {
		t.Helper()
		for id := 1; id <= 6; id++ {
			if len(but) > 0 && id < but[0] {
				continue
			}
			if got := style(id, name); got != want {
				t.Errorf("%s, pane %d has %s %s, not %s", when, id, name, got, want)
			}
		}
	}
	edit := func(pane int, where Where, change Change) {
		t.Helper()
		if err := s.Edit(ctx, pane, where, change); err != nil {
			t.Fatal(err)
		}
	}
	shelf, media := wide[2].Where, wide[1].Where
	edit(4, shelf, Change{Line: 0, Text: "color: blue"})
	everywhere("rewritten", "color", "rgb(0, 0, 255)")
	edit(4, shelf, Change{Line: 1, Text: "margin: 4px", Off: true})
	everywhere("turned off", "margin", "0px")
	edit(4, shelf, Change{Line: -1, Text: "gap: 3px;"})
	everywhere("added", "gap", "3px")
	edit(4, media, Change{Line: 0, Text: "font-size: 30px !important"})
	everywhere("in a media query", "fontSize", "30px", 4)
	if got := style(1, "fontSize"); got != "16px" {
		t.Errorf("a phone has %s", got)
	}
	if got := rules(2)[1].Declarations; !reflect.DeepEqual(got, []Declaration{{"color", "blue", false, false}, {"margin", "4px", true, false}, {"gap", "3px", false, false}}) {
		t.Errorf("the rule has %+v", got)
	}
	// It is told as it would be written in the file.
	want := []Changed{
		{1, "shop.css", 1, []string{}, ".shelf", []string{"color: blue", "gap: 3px"}, []string{"color: red", "margin: 4px"}, []int{}, "", "", ""},
		{2, "shop.css", 5, []string{"@media (min-width: 1000px)"}, ".shelf", []string{"font-size: 30px !important"}, []string{"font-size: 20px"}, []int{}, "", "", ""},
	}
	if got := s.Changes(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}

	for _, bad := range []string{"color: red } body { color: blue", "nothing", "color: red */ margin: 1px"} {
		if err := s.Edit(ctx, 4, shelf, Change{Line: 0, Text: bad}); err == nil {
			t.Errorf("%q was taken: %+v", bad, rules(4)[2].Declarations)
		}
	}
	everywhere("after what is no CSS", "color", "rgb(0, 0, 255)")

	// A page that is loaded again has it again, and so has a pane that is added.
	if err := s.Go(ctx, "reload"); err != nil {
		t.Fatal(err)
	}
	loaded := func(id int) func() bool {
		return func() bool {
			return ask(ctx, t, s, id, "document.querySelector('.shelf') && getComputedStyle(document.querySelector('.shelf')).gap") == `"3px"`
		}
	}
	for id := 1; id <= 6; id++ {
		eventually(ctx, t, "it is changed again", loaded(id))
	}
	everywhere("reloaded", "color", "rgb(0, 0, 255)")
	added, err := s.Add(ctx, Pane{Width: 1100, Height: 700})
	if err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "a new pane has it", loaded(added.ID))

	// The file has a new rule above, and one that was changed is no longer what it was.
	file.Store(".shelf { order: 1 }\n" + strings.Replace(css, "20px", "22px", 1))
	if err := s.Go(ctx, "reload"); err != nil {
		t.Fatal(err)
	}
	for id := 1; id <= 6; id++ {
		eventually(ctx, t, "it is found further down", func() bool { return loaded(id)() && style(id, "order") == "1" })
	}
	eventually(ctx, t, "the other is missed", func() bool {
		all := s.Changes()
		return len(all[0].Missing) == 0 && len(all[1].Missing) == 7
	})
	everywhere("with another file", "fontSize", "22px", 4)

	if err := s.Revert(ctx, 1); err != nil {
		t.Fatal(err)
	}
	everywhere("put back", "color", "rgb(255, 0, 0)")
	everywhere("put back", "margin", "4px")
	if err := s.Revert(ctx, 0); err != nil || len(s.Changes()) != 0 {
		t.Errorf("%v, and there is still %+v", err, s.Changes())
	}
}

func TestARuleIsFoundInAFile(t *testing.T) {
	where := Where{Head: ".a {", Nth: 1}
	for name, test := range map[string]struct {
		text string
		at   int
		body string
	}{
		"where it was":              {".a { x }.a { y }", 12, " y "},
		"further down":              {".a { x }.a { x }.a { y }", 20, " y "},
		"changed already":           {".a { x }.a { z }", 12, " z "},
		"not when there are two":    {".a { y }.a { x }.a { y }", -1, ""},
		"not when it isn't there":   {".a { x }", -1, ""},
		"not when it is a longer 1": {".a { x }.a { y y }", -1, ""},
	} {
		if at, body := find(test.text, where, []string{" z ", " y "}); at != test.at || body != test.body {
			t.Errorf("%s: got %d %q", name, at, body)
		}
	}
	text := "caf\u00e9 \U0001F35E\nb\U0001F35Ec"
	for _, at := range []int{0, 3, 5, len("caf\u00e9 \U0001F35E"), len(text) - 1, len(text)} {
		if line, column := lineAndColumn(text, at); place(text, line, column) != at {
			t.Errorf("%d is %d:%d, which is %d", at, line, column, place(text, line, column))
		}
	}
}

func TestChangesStayAfterARestart(t *testing.T) {
	ctx, s, elsewhere := running(t)
	var told atomic.Int64
	s.tell.Changed = func(rules int) { told.Store(int64(rules)) }
	var file atomic.Value
	file.Store(".shelf { color: red }\n.till { color: red }\n.door { color: red }")
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.URL.Path == "/shop.css" {
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write([]byte(file.Load().(string)))
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><meta name="viewport" content="width=device-width"><link rel="stylesheet" href="/shop.css"><div class="shelf">Bread</div><div class="till">Till</div><div class="door">Door</div>`))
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
	for i, name := range []string{"shelf", "till", "door"} {
		if _, err := s.Point(ctx, 4, 100, float64(15+i*18), true); err != nil {
			t.Fatal(err)
		}
		rules, err := s.Rules(ctx, 4)
		if err != nil || len(rules) != 1 || rules[0].Selector != "."+name {
			t.Fatalf("%s has %+v, %v", name, rules, err)
		}
		if err := s.Edit(ctx, 4, rules[0].Where, Change{Line: 0, Text: "color: blue"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.ServiceShutdown(); err != nil {
		t.Fatal(err)
	}

	// Meanwhile one of them was put in the file, and another rule was rewritten there.
	file.Store("/* new */ .shelf { color: red }\n.till { color: blue; }\n.door { color: green }")
	next := NewService(s.find, filepath.Dir(s.kept.path), s.tell)
	t.Cleanup(func() { _ = next.ServiceShutdown() })
	if _, err := next.Panes(ctx); err != nil {
		t.Fatal(err)
	}
	if got := next.Changes(); len(got) != 0 {
		t.Errorf("on no site there are %+v", got)
	}
	// The window hears of them all, also when another site was open first.
	if _, err := next.Open(ctx, elsewhere); err != nil {
		t.Fatal(err)
	}
	next.Settle(ctx)
	open(next)
	eventually(ctx, t, "the window hears of them", func() bool { return told.Load() == 2 })
	for _, pane := range reference {
		eventually(ctx, t, "it is changed again", func() bool {
			return ask(ctx, t, next, pane.ID, "[...document.querySelectorAll('div')].map(one => getComputedStyle(one).color).join()") == `"rgb(0, 0, 255),rgb(0, 0, 255),rgb(0, 128, 0)"`
		})
	}
	eventually(ctx, t, "what the file has is no change", func() bool {
		got := next.Changes()
		return len(got) == 2 && got[0].Selector == ".shelf" && len(got[0].Missing) == 0 && got[1].Selector == ".door" && len(got[1].Missing) == len(reference)
	})
	// So it does when the only one left is one that no page has.
	if err := next.Revert(ctx, next.Changes()[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := next.Open(ctx, elsewhere); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "another site has none", func() bool { return told.Load() == 0 })
	open(next)
	eventually(ctx, t, "it is told again", func() bool { return told.Load() == 1 })
	if err := next.Revert(ctx, 0); err != nil {
		t.Fatal(err)
	}
	if written, err := os.ReadFile(next.edits.path); err != nil || string(written) != "[]" {
		t.Errorf("%s is kept, %v", written, err)
	}
}

func TestAStylesheetThatIsToldOfTwiceIsNoChangeOfTheSite(t *testing.T) {
	ctx, s, site := running(t)
	if _, err := s.Open(ctx, site+"/text"); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	p, err := s.page(4)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.withSheets(ctx, func(sheets []sheet) error {
		for _, one := range sheets {
			text, err := p.sheetText(ctx, one.ID)
			head, rest, found := strings.Cut(text, "{")
			body, _, closed := strings.Cut(rest, "}")
			if err != nil || !found || !closed || strings.Contains(body, "{") {
				continue
			}
			where := Where{Site: Site(p.where.address()), Sheet: bare(one.Address), Head: head + "{"}
			twice := []sheet{one, one}
			if there, other := p.swapIn(ctx, twice, where, body+" ", []string{body}); !there || !other {
				t.Errorf("as it was: %v, %v", there, other)
			}
			if there, other := p.swapIn(ctx, twice, where, body+" ", []string{body}); !there || other {
				t.Errorf("with the change: %v, %v", there, other)
			}
			return nil
		}
		t.Error("the page has no rule to try")
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	// What an earlier launch changed stays if a page had the rule as it was, whatever is seen later.
	where := Where{Site: "http://localhost", Head: ".shelf {"}
	for _, asItWas := range []bool{true, false} {
		e := edits{all: []edit{{rule: Ruled{Where: where}, carried: true}}}
		first, second := e.arrive(where, asItWas), e.arrive(where, false)
		if first == asItWas || second || (len(e.all) == 1) != asItWas {
			t.Errorf("%v: %v, %v, and %d are left", asItWas, first, second, len(e.all))
		}
	}
}
