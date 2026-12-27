package panes

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestHowAFunctionIsCalled(t *testing.T) {
	for source, want := range map[string]string{
		"function add(a, b) { return a + b }": "add(a, b)",
		"async function (a) {}":               "(a)",
		"(a, b = f(1)) => a":                  "(a, b = f(1))",
		"a => a":                              "(a)",
		"class Kite extends Toy { fly() {} }": "class Kite extends Toy",
		"fly(high,\n  far) {}":                "fly(high, far)",
		"":                                    "()",
	} {
		if got := signature(source); got != want {
			t.Errorf("%q is called as %q", source, got)
		}
	}
}

const logging = `<!doctype html><title>Shop</title><meta name="viewport" content="width=device-width">
<main><p>Two</p><a id="buy" class="button" href="/order">Buy <b>now</b></a></main>
<script src="/node_modules/kit/kit.js"></script>
<script>
class Kite { #secret = 1; constructor() { this.name = 'Delta' } get cost() { window.read = (window.read || 0) + 1; return 3 } }
window.kite = new Kite
const lexical = { wide: innerWidth }
if (innerWidth < 600) window.smallOnly = 1
console.log('Cart', { items: 2, wide: innerWidth, at: { deep: [1, { more: true }] } })
console.log('%cSale%c now', 'color: red', '', kite)
console.table([{ name: 'a', cost: innerWidth, no: 0 }, { name: 'b', cost: 2 }], ['name', 'cost'])
console.group('Outer'); console.log('in it'); console.groupCollapsed('Inner'); console.log('deeper'); console.groupEnd(); console.groupEnd()
console.log(document.querySelector('#buy'))
console.log('Deep', { same: { a: [{ b: new Map([['k', document.body]]) }] }, not: { a: [{ b: new Set([{ wide: innerWidth }]) }] }, get lazy() { return innerWidth } })
console.log(Array.from({ length: 1000 }, (_, i) => i), new Map([['k', { v: 1 }]]))
function outer() { kit(() => { throw new TypeError('no such kite') }) }
setTimeout(outer)
</script>`

func consoleSite(t *testing.T) string {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(logging))
		case "/node_modules/kit/kit.js":
			w.Header().Set("Content-Type", "text/javascript")
			_, _ = w.Write([]byte("function kit(then) { then() }"))
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	t.Cleanup(site.Close)
	return site.URL
}

// heldBy returns what opens a part of a line, for every pane that said it.
func heldBy(line Line, part int) []int {
	var all []int
	for _, said := range line.Said {
		all = append(all, said.Held[part])
	}
	return all
}

func inside(opened Opened, name string) (Field, bool) {
	i := slices.IndexFunc(opened.Fields, func(field Field) bool { return field.Name == name })
	if i < 0 {
		return Field{}, false
	}
	return opened.Fields[i], true
}

func TestWhatPagesSayCanBeOpened(t *testing.T) {
	ctx, s, _ := running(t)
	defer func() {
		if t.Failed() {
			t.Logf("it has:\n%s", strings.Join(shape(s.Console()), "\n"))
		}
	}()
	if _, err := s.Open(ctx, consoleSite(t)); err != nil {
		t.Fatal(err)
	}
	find := func(start string) Line {
		var found Line
		eventually(ctx, t, "every pane says "+start, func() bool {
			for _, line := range s.Console() {
				if strings.HasPrefix(line.Text, start) && len(line.Said) == 6 {
					found = line
					return true
				}
			}
			return false
		})
		return found
	}
	thrown := find("Uncaught TypeError")
	names := []string{}
	for _, call := range thrown.Calls {
		if call.Library {
			call.Name += " of a library"
		}
		names = append(names, call.Name)
	}
	if len(names) < 3 || names[1] != "kit of a library" || names[2] != "outer" {
		t.Errorf("it was called by %q", names)
	}

	// An object that differs is one line, and each pane has its own.
	cart := find("Cart")
	if len(cart.Given) != 3 || cart.Given[0].Text != "Cart" || cart.Given[2].Kind != "object" {
		t.Fatalf("it is %+v", cart.Given)
	}
	wide := map[string]bool{}
	for _, opened := range s.Inside(ctx, heldBy(cart, 2)) {
		if opened.Problem != "" {
			t.Fatal(opened.Problem)
		}
		field, _ := inside(opened, "wide")
		wide[field.Value.Text] = true
		at, _ := inside(opened, "at")
		deep := s.Inside(ctx, []int{at.Value.Held})[0]
		list, _ := inside(deep, "deep")
		if list.Value.Kind != "array" || list.Value.Held == 0 {
			t.Errorf("in it is %+v", list)
		}
		if words, err := s.InWords(ctx, at.Value.Held); err != nil || !strings.Contains(words, `"more": true`) {
			t.Errorf("it is copied as %q, %v", words, err)
		}
	}
	if len(wide) != 6 {
		t.Errorf("the panes have %v", wide)
	}

	// Reading a getter is the page's own code, so only a press does that.
	sale := find("Sale")
	if sale.Given[0].Style != "color: red" || sale.Given[1].Style != "" || sale.Given[1].Text != " now" {
		t.Errorf("it is styled %+v", sale.Given)
	}
	id := heldBy(sale, len(sale.Given)-1)[0]
	kite := s.Inside(ctx, []int{id})[0]
	if secret, ok := inside(kite, "#secret"); !ok || secret.Value.Text != "1" {
		t.Errorf("the kite has %+v", kite.Fields)
	}
	proto, _ := inside(kite, "[[Prototype]]")
	if cost, ok := inside(s.Inside(ctx, []int{proto.Value.Held})[0], "cost"); !ok || cost.Value.Kind != "getter" {
		t.Errorf("its class has %+v", cost)
	}
	if value, err := s.ReadField(ctx, id, "cost"); err != nil || value.Text != "3" {
		t.Errorf("it costs %+v, %v", value, err)
	}

	// What differs is known however deep it is.
	known := map[string]map[string]bool{}
	for _, opened := range s.Inside(ctx, heldBy(find("Deep"), 2)) {
		for _, field := range opened.Fields {
			if known[field.Name] == nil {
				known[field.Name] = map[string]bool{}
			}
			known[field.Name][field.Print] = true
		}
	}
	if len(known["same"]) != 1 || known["same"][""] || len(known["not"]) != 6 || len(known["lazy"]) != 1 {
		t.Errorf("what differs is told by %v", known)
	}

	var table, inner, outer, in, deeper Line
	for _, line := range s.Console() {
		switch {
		case line.Given[0].Kind == "table":
			table = line
		case line.Text == "Outer":
			outer = line
		case line.Text == "Inner":
			inner = line
		case line.Text == "in it":
			in = line
		case line.Text == "deeper":
			deeper = line
		}
	}
	if table.ID == 0 || len(table.Given[0].Inside) != 2 || len(table.Given[0].Inside[0].Value.Inside) != 2 || table.Given[0].Inside[1].Value.Inside[1].Value.Text != "2" {
		t.Errorf("the table is %+v", table.Given)
	}
	if !strings.Contains(table.Text, `{name: "b", cost: 2}`) || len(table.Said) != 6 || table.Said[5].Given == nil {
		t.Errorf("what differs in a table isn't told: %s %+v", table.Text, table.Said)
	}
	if outer.Group != "open" || inner.Group != "closed" || in.In != outer.ID || inner.In != outer.ID || deeper.In != inner.ID || cart.In != 0 {
		t.Errorf("the groups are %+v, %+v, %+v and %+v", outer, inner, in, deeper)
	}

	list := find("[0, 1, 2")
	if got := s.Inside(ctx, heldBy(list, 0)[:1])[0]; got.Left != 1000-mostFields || len(got.Fields) < mostFields {
		t.Errorf("a long list has %d, and %d more: %s", len(got.Fields), got.Left, got.Problem)
	}
	entries, _ := inside(s.Inside(ctx, heldBy(list, 2)[:1])[0], "[[Entries]]")
	if entries.Value.Held == 0 {
		t.Errorf("a map has %+v", entries)
	}

	buy := find("a#buy")
	link := heldBy(buy, 0)[0]
	opened := s.Inside(ctx, []int{link})[0]
	if href, ok := inside(opened, "href"); !ok || href.Value.Text != "/order" {
		t.Errorf("the link has %+v", opened)
	}
	if html, err := s.InWords(ctx, link); err != nil || !strings.HasPrefix(html, `<a id="buy"`) {
		t.Errorf("it is copied as %q, %v", html, err)
	}
	element, err := s.PointLogged(ctx, link, true)
	if err != nil || !strings.HasPrefix(element.Name, "a#buy") || len(element.Shapes) != 6 {
		t.Errorf("it is picked as %+v, %v", element, err)
	}
	for _, shape := range element.Shapes {
		if shape.Problem != "" {
			t.Errorf("in pane %d: %s", shape.Pane, shape.Problem)
		}
	}

	// Once the lines have gone, so has what was in them.
	s.ClearConsole()
	if got := s.Inside(ctx, []int{link}); got[0].Problem != errLetGo.Error() {
		t.Errorf("cleared, it has %+v", got)
	}
}

func TestLinesAreKeptWhenAPageLoadsAgain(t *testing.T) {
	ctx, s, _ := running(t)
	if _, err := s.Open(ctx, consoleSite(t)); err != nil {
		t.Fatal(err)
	}
	count := func(text string) int {
		n := 0
		for _, line := range s.Console() {
			if strings.HasPrefix(line.Text, text) && len(line.Said) == 6 {
				n++
			}
		}
		return n
	}
	eventually(ctx, t, "it is said once", func() bool { return count("Uncaught") == 1 && count("Cart") == 1 })
	s.KeepLines(true)
	if err := s.Go(ctx, "reload"); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "it is said again", func() bool { return count("Uncaught") == 2 && count("Cart") == 2 && count("A page was loaded") == 1 })
	for _, line := range s.Console() {
		if strings.HasPrefix(line.Text, "Cart") {
			if held := heldBy(line, 2); (line.ID < 10) != reflect.DeepEqual(held, make([]int, 6)) {
				t.Errorf("line %d is held as %v", line.ID, held)
			}
		}
	}
	s.KeepLines(false)
	if err := s.Go(ctx, "reload"); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "only the last page's are left", func() bool { return count("Uncaught") == 1 && count("Cart") == 1 && count("A page") == 0 })
}

func TestAScriptIsTriedWithoutChangingAnything(t *testing.T) {
	ctx, s, _ := running(t)
	if _, err := s.Open(ctx, consoleSite(t)); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	for _, one := range [][2]string{
		{"1 + 1", "2"},
		{"{a: 1}.a", "unfinished"},
		{"const n = 4\nn + 1", "5"},
		{"document.querySelectorAll('a').length", "1"},
		{"kite", "Kite"},
		{"kite.cost", "may change"},
		{"document.title = 'x'", "may change"},
		{"location.reload()", "may change"},
		{"const all = [1]; all.push(2)", "2"},
		{"1 +", "unfinished"},
		{"while (true) {}", "unfinished"},
		{"nope.x", "wrong"}, // After the one that never ends, which has to have been stopped.
	} {
		script, want := one[0], one[1]
		all := s.Ahead(ctx, script)
		// A computer that is slow enough takes seconds to stop a script, and then there is no answer in
		// time. The page still has to answer once it has been stopped.
		late := func(one Outcome) bool { return one.Says == "unfinished" && one.Text != "" }
		for want != "unfinished" && slices.ContainsFunc(all, late) && ctx.Err() == nil {
			t.Logf("%s: asked again, after %+v", script, all)
			all = s.Ahead(ctx, script)
		}
		if len(all) != 6 {
			t.Errorf("%s: %d panes answered", script, len(all))
		}
		for _, one := range all {
			got := one.Says
			if one.Value != nil {
				got = one.Value.Text
			}
			if got != want {
				t.Errorf("%s: pane %d says %q %q", script, one.Pane, got, one.Text)
			}
		}
	}
	lines := len(s.Console())
	if err := s.Run(ctx, "[typeof n, typeof all, window.read, document.title].join()"); err != nil {
		t.Fatal(err)
	}
	if all := s.Console(); len(all) != lines+2 || all[len(all)-1].Text != `"undefined,undefined,,Shop"` {
		t.Errorf("it left something: %q", shape(all[lines:]))
	}
}

func TestNamesThatCouldBeTypedNext(t *testing.T) {
	ctx, s, _ := running(t)
	if _, err := s.Open(ctx, consoleSite(t)); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	first := func(of, part string) Name {
		all := s.Names(ctx, of, part)
		if len(all) == 0 {
			return Name{}
		}
		return all[0]
	}
	if got := first("document", "querySel"); got.Name != "querySelector" || len(got.Panes) != 0 {
		t.Errorf("of the document: %+v", got)
	}
	if got := first("", "lexi"); got.Name != "lexical" || len(got.Values) != 6 {
		t.Errorf("of the page: %+v", got)
	}
	if got := first("", "smallO"); got.Name != "smallOnly" || !reflect.DeepEqual(got.Panes, []int{1, 2}) || got.Values[0].Value.Text != "1" {
		t.Errorf("what some have: %+v", got)
	}
	if got := first("lexical", ""); got.Name != "wide" || len(got.Values) != 6 || got.Values[0].Value.Text == got.Values[5].Value.Text {
		t.Errorf("of an object: %+v", got)
	}
	if got := first("kite", "co"); got.Name != "cost" || len(got.Values) != 0 {
		t.Errorf("of what must be read: %+v", got)
	}
	if got := first("'text'", "toUpp"); got.Name != "toUpperCase" {
		t.Errorf("of text: %+v", got)
	}
	if got := first("'text'", "len"); got.Name != "length" {
		t.Errorf("of how long text is: %+v", got)
	}
	if got := first("[1, 2]", "fil"); got.Name != "fill" {
		t.Errorf("of a list: %+v", got)
	}
	for _, none := range [][2]string{{"", ""}, {"location.reload()", ""}, {"nope", "a"}, {"null", "a"}, {"'text'", "zzz"}} {
		if got := s.Names(ctx, none[0], none[1]); len(got) != 0 {
			t.Errorf("%q has %+v", none, got)
		}
	}
	if err := s.Run(ctx, "window.read"); err != nil {
		t.Fatal(err)
	}
	if all := s.Console(); all[len(all)-1].Text != "undefined" {
		t.Error("a getter was read")
	}
}
