package panes

import (
	"cmp"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// shape is a console in short: each line's kind, words and place, and who said it how often.
func shape(lines []Line) []string {
	all := []string{}
	for _, line := range lines {
		by, unlike := map[int]int{}, ""
		for _, said := range line.Said {
			by[said.Pane] = said.Times
			if said.Given != nil {
				unlike += fmt.Sprintf(" %d says %s", said.Pane, said.Text)
			}
		}
		all = append(all, strings.TrimSpace(fmt.Sprintf("%s: %s %v %s%s", line.Kind, line.Text, by, line.Where, unlike)))
	}
	return all
}

func TestTheSameWordsFromSeveralPanesAreOneLine(t *testing.T) {
	s := NewService(nil, t.TempDir(), Tell{Logged: func(Errors) {}})
	c := &s.console
	say := func(pane int, words ...string) {
		for _, word := range words {
			c.add(pane, 0, Line{Kind: "log", Text: word})
		}
	}
	say(1, "a", "b", "a", "a")
	say(2, "a", "c", "b", "a")
	want := []string{"log: a map[1:1 2:1]", "log: b map[1:1 2:1]", "log: a map[1:2 2:1]", "log: c map[2:1]"}
	if got := shape(s.Console()); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q", got)
	}
	c.add(1, 0, Line{Kind: "error", Text: "a"})
	c.add(1, 7, Line{Kind: "answer", Text: "a"})
	c.add(2, 8, Line{Kind: "answer", Text: "a"}) // What another run came to is something else.
	c.forget(1)
	want = []string{"log: a map[2:1]", "log: b map[2:1]", "log: a map[2:1]", "log: c map[2:1]", "answer: a map[2:1]"}
	if got := shape(s.Console()); !reflect.DeepEqual(got, want) {
		t.Errorf("after one has gone: %q", got)
	}
	for i := range mostLines + 10 {
		say(1, fmt.Sprint(i))
	}
	say(1, strings.Repeat("é", mostSaid+1))
	got := s.Console()
	if last := []rune(got[len(got)-1].Text); len(got) != mostLines || len(last) != mostSaid+1 {
		t.Errorf("it keeps %d lines, and %d characters", len(got), len(last))
	}
	if len(c.under) > mostLines || len(c.held) != 0 {
		t.Errorf("it holds %d values, for %d lines", len(c.held), len(c.under))
	}
	s.ClearConsole()
	if got := s.Console(); got == nil || len(got) != 0 {
		t.Errorf("cleared, it has %v", got)
	}
}

func TestWhatPagesSayAndWhatGoesWrongInThem(t *testing.T) {
	ctx, s, _ := running(t)
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<!doctype html><title>Shop</title><meta name="viewport" content="width=device-width"><script src="/js/shop.js?v=1"></script>
				<iframe src="` + strings.Replace("http://"+r.Host, "127.0.0.1", "localhost", 1) + `/frame"></iframe>`))
		case "/frame":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<script>console.log('from a frame')</script>`))
		case "/js/shop.js":
			w.Header().Set("Content-Type", "text/javascript")
			_, _ = w.Write([]byte(`console.log('%cbread: %d of %s', 'color: red', 3, 'ten', true)
console.warn({ name: 'Rye', left: 2, tags: ['a'], more: null }, [1, 'two'], new Map([['a', 1]]), undefined)
console.assert(1 > 2, 'counts')
if (innerWidth < 600) console.info('small')
setTimeout(() => basket.add(1))
`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer site.Close()
	var mu sync.Mutex
	var told Errors
	s.tell.Logged = func(errors Errors) {
		mu.Lock()
		defer mu.Unlock()
		told = errors
	}
	defer func() {
		if t.Failed() {
			t.Logf("it has:\n%s", strings.Join(shape(s.Console()), "\n"))
		}
	}()
	if _, err := s.Open(ctx, site.URL); err != nil {
		t.Fatal(err)
	}
	all := " map[1:1 2:1 3:1 4:1 5:1 6:1] "
	want := map[string]bool{
		"log: bread: 3 of ten true" + all + "shop.js:1": true,
		`warning: {name: "Rye", left: 2, tags: Array(1), more: null} [1, "two"] Map(1) {"a" => 1} undefined` + all + "shop.js:2": true,
		"error: Assertion failed: counts" + all + "shop.js:3":                                                                    true,
		"log: small map[1:1 2:1] shop.js:4":                                                                                      true,
		"error: Uncaught ReferenceError: basket is not defined" + all + "shop.js:5":                                              true,
		"log: from a frame" + all + "frame:1":                                                                                    true,
	}
	both := func() map[string]bool {
		got := map[string]bool{}
		for _, line := range shape(s.Console()) {
			if !strings.Contains(line, "favicon") {
				got[line] = true
			}
		}
		return got
	}
	eventually(ctx, t, "everything is heard", func() bool { return reflect.DeepEqual(both(), want) })

	if err := s.Run(ctx, "(await fetch('/nothing')).status"); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "a file that isn't there is told of", func() bool {
		got := strings.Join(shape(s.Console()), "\n")
		return strings.Contains(got, "answer: 404"+strings.TrimRight(all, " ")) &&
			strings.Contains(got, "error: Failed to load resource: the server responded with a status of 404 (Not Found)"+all+"nothing")
	})

	// How many of them are errors is told of each pane.
	eventually(ctx, t, "the errors of each pane are counted", func() bool {
		each, all := map[int]int{}, 0
		for _, line := range s.Console() {
			if line.Kind == "error" {
				all++
				for _, said := range line.Said {
					each[said.Pane]++
				}
			}
		}
		mu.Lock()
		defer mu.Unlock()
		return all > 1 && told.Lines == all && reflect.DeepEqual(told.Panes, each)
	})

	// Loading again starts it again, and so it doesn't say everything twice.
	s.ClearConsole()
	if err := s.Go(ctx, "reload"); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "it is the same after loading again", func() bool { return reflect.DeepEqual(both(), want) })
	if err := s.Go(ctx, "reload"); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	eventually(ctx, t, "it doesn't pile up", func() bool { return reflect.DeepEqual(both(), want) })
}

func TestAScriptIsRunInEveryPane(t *testing.T) {
	ctx, s, at := running(t)
	if _, err := s.Open(ctx, at+"/text"); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	run := func(script string) []string {
		t.Helper()
		s.ClearConsole()
		if err := s.Run(ctx, script); err != nil {
			t.Fatal(err)
		}
		return shape(s.Console())
	}
	all := " map[1:1 2:1 3:1 4:1 5:1 6:1]"
	for script, want := range map[string][]string{
		"'a' + 1":                       {`answer: "a1"` + all},
		"{a: 1}":                        {"answer: {a: 1}" + all},
		"{ let a = 1; a + 1 }":          {"answer: 2" + all},
		"await Promise.resolve([1, 2])": {"answer: [1, 2]" + all},
		"nope":                          {"error: Uncaught ReferenceError: nope is not defined" + all},
		"1 +":                           {"error: Uncaught SyntaxError: Unexpected end of input" + all},
		"Promise.resolve(3)":            {"answer: Promise {fulfilled: 3}" + all},
		"new Promise(() => 1)":          {"answer: Promise {pending}" + all},
		"[]":                            {"answer: []" + all},
	} {
		got := run(script)
		if len(got) == 0 || got[0] != "run: "+script+all {
			t.Errorf("%s: began with %q", script, got)
			continue
		}
		rest := map[string]bool{}
		for _, line := range got[1:] {
			rest[line] = true
		}
		for _, line := range want {
			if !rest[line] || len(rest) != len(want) {
				t.Errorf("%s: got %q, not %q", script, got[1:], want)
				break
			}
		}
	}
	// What it comes to is one line, however much that differs.
	run("innerWidth > 800")
	lines := s.Console()
	if len(lines) != 2 || len(lines[1].Said) != 6 {
		t.Fatalf("it came to %q", shape(lines))
	}
	for _, said := range lines[1].Said {
		if got := cmp.Or(said.Text, lines[1].Text); got != fmt.Sprint(said.Pane > 3) {
			t.Errorf("pane %d came to %s", said.Pane, got)
		}
	}
	// A pane that is alone is the only one that runs it.
	if err := s.Focus(ctx, 4, 0, 0); err != nil {
		t.Fatal(err)
	}
	if got := run("1"); !reflect.DeepEqual(got, []string{"run: 1 map[4:1]", "answer: 1 map[4:1]"}) {
		t.Errorf("with focus on one: %q", got)
	}
	if got := run("  "); len(got) != 0 {
		t.Errorf("nothing at all came to %q", got)
	}
}
