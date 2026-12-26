package panes

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestWhatAPageGetsWrong(t *testing.T) {
	ctx, s, _ := running(t)
	const start = `<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Shop</title><style>body { margin: 0; font: 16px sans-serif } p, div { margin: 0 }</style>`
	pages := map[string]string{
		// None of these is wrong, or can be told to be.
		"/fine": start + `<main><h1>Bread</h1><h2>Rye</h2><h2 role="presentation"></h2>
			<p style="color: #767676">Just enough</p><p style="color: #949494; font-size: 24px">Large</p>
			<div style="background: #000"><p style="color: #fff">Light on dark</p><p style="color: oklch(0.9 0.05 200)">Another way to say a colour</p></div>
			<p style="color: #eee; opacity: 0">Can't be seen</p><p style="color: #eee; position: absolute; clip-path: inset(50%)">Only heard</p>
			<button disabled style="color: #ccc; width: 100px; height: 50px">Sold out</button><p style="color: #ddd">* * *</p>
			<img src="/x" alt="" width="50" height="50"><button style="width: 44px; height: 44px"><img src="/x" alt="Basket"></button>
			<label>Name <input style="height: 44px; width: 200px"></label><label for="town">Town</label><input id="town" style="height: 44px; width: 200px">
			<p>In a <a href="/x">line of text</a>, a link is as tall as it is.</p><div style="overflow: auto; width: 200px"><div style="width: 9000px">Wide</div></div>`,
		"/wrong": strings.Replace(start, ` lang="en"`, "", 1) + `<h2 id="late">No first</h2><h4 id="deep">Deep</h4><h5 id="none"></h5>
			<p id="grey" style="color: #999">Grey</p><p id="large" style="color: #aaa; font-size: 30px">Large grey</p>
			<div style="background: #333"><div style="background: rgb(255 255 255 / 0.1)"><p id="layers" style="color: #888">Through two</p></div></div>
			<div style="opacity: 0.4"><p id="pale">Black, but pale</p></div>
			<img id="mute" src="/x" width="50" height="50"><button id="icon" style="width: 50px; height: 50px"><svg width="9" height="9"></svg></button>
			<input id="bare" value="secret" style="height: 44px; width: 200px"><button id="tiny" style="width: 20px; height: 18px; padding: 0; border: 0">x</button>
			<button id="small" style="width: 80px; height: 30px; padding: 0; border: 0">Buy</button><a id="first" href="/x" tabindex="3" style="display: block; height: 50px">First</a>
			<x-card></x-card><iframe src="/frame" width="100" height="60"></iframe>
			<script>document.querySelector('x-card').attachShadow({ mode: 'open' }).innerHTML = '<p id="shade" style="color: #bbb">Shade</p>'</script>`,
		"/frame": start + `<p id="inner" style="color: #ccc">Inner</p>`,
		"/wide":  start + `<h1>Wide</h1><main><div id="shelf" style="width: 700px"><p>In it</p></div><p id="word">` + strings.Repeat("Long", 60) + `</p><div style="overflow: hidden"><p style="width: 3000px">Cut</p></div></main>`,
		// What is behind these can't be told, and faint letters are over something dark.
		"/unsure": start + `<main><h1>Unsure</h1><div style="background: linear-gradient(#000, #fff)"><p style="color: #888">On a picture</p></div>
			<div style="position: relative; height: 60px"><img src="/x" alt="" style="position: absolute; inset: 0; width: 100%; height: 100%"><p style="position: relative; color: #eee">Over one beside it</p></div>
			<p style="color: #888; filter: invert(1)">Changed after</p>`,
		// What is scrolled out of sight is on its box all the same, and not on what lies beside that.
		"/table": start + `<main><h1>Wind<br>and <b>k</b>ites</h1><table style="width: 3000px"><tr><th>Wind</th><th>What you see</th></tr><tr><td>5 mph</td><td>Leaves</td></tr></table>`,
		"/scrolled": start + `<style>.box { overflow: auto; width: 200px; height: 40px; white-space: nowrap } .box i { display: inline-block; width: 500px } .row { display: flex; width: 900px }</style><main><h1>Scrolled</h1>
			<div class="box" style="background: #000; color: #fff"><i></i><span>Light on dark</span></div>
			<div class="box" style="background: #000; color: #fff"><div style="height: 300px"></div><p>Further down</p></div>
			<p style="background: #000; color: #fff; overflow: hidden; width: 100px; white-space: nowrap; text-overflow: ellipsis">` + strings.Repeat("Cut short ", 9) + `</p>
			<div class="row"><div class="box" style="flex: none"><i></i><span>Beside a picture</span></div><img src="/x" alt="" width="700" height="40" style="flex: none"></div>
			<div class="box" style="background: #000; margin-bottom: 60px"><p style="position: absolute; margin-top: 50px; color: #333">Let out of its box</p></div>
			<div style="background: #000"><div class="box" style="background: #fff"><i></i><span id="end" style="color: #ccc">Faint in its box</span></div></div>`,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, there := pages[r.URL.Path]
		if !there {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(page))
	}))
	defer server.Close()
	check := func(path string) []Checked {
		t.Helper()
		if _, err := s.Open(ctx, server.URL+path); err != nil {
			t.Fatal(err)
		}
		s.Settle(ctx)
		all := s.Check(ctx)
		if len(all) != len(reference) {
			t.Fatalf("%d panes were looked at", len(all))
		}
		for _, one := range all {
			if one.Problem != "" {
				t.Fatalf("pane %d: %s", one.Pane, one.Problem)
			}
		}
		return all
	}
	lines := func(one Checked) []string {
		all := []string{}
		for _, found := range one.Findings {
			all = append(all, fmt.Sprintf("%s %s %v %v %v", found.Kind, found.Name, found.A, found.B, found.Bad))
		}
		slices.Sort(all)
		return all
	}

	for _, one := range check("/fine") {
		if len(one.Findings) > 0 || one.Unsure > 0 {
			t.Errorf("pane %d has %v, and %d unsure", one.Pane, lines(one), one.Unsure)
		}
	}

	wrong := check("/wrong")
	want := []string{
		"empty h5#none 5 0 true", "faint p#grey 2.8 4.5 true", "faint p#inner 1.6 4.5 true", "faint p#large 2.3 3 true", "faint p#layers 2.6 4.5 true",
		"faint p#pale 2.8 4.5 true", "faint p#shade 1.9 4.5 true", "field input#bare 0 0 true", "heading h2#late 2 0 false", "heading h4#deep 4 2 true",
		"lang html 0 0 true", "main html 0 0 false", "nameless button#icon 0 0 true", "order a#first 3 0 true", "picture img#mute 0 0 true",
	}
	if got := lines(wrong[4]); !slices.Equal(got, want) { // Without touch.
		t.Errorf("got\n%s", strings.Join(got, "\n"))
	}
	want = append(want, "small button#small 80 30 false", "small button#tiny 20 18 true")
	if got := lines(wrong[0]); !slices.Equal(got, want) {
		t.Errorf("with touch, got\n%s", strings.Join(got, "\n"))
	}
	if got := fmt.Sprintf("%d %s %v", len(wrong[0].Headings), wrong[0].Headings[1].Text, wrong[0].Headings[1].Skips); got != "2 Deep true" {
		t.Errorf("the outline is %s", got)
	}
	for _, found := range wrong[0].Findings {
		if strings.Contains(found.Text, "secret") {
			t.Error("what is typed in a field was told")
		}
		if found.Kind == "lang" && found.Text != "" {
			t.Errorf("the page's own text is %q", found.Text)
		}
		if found.Name == "button#tiny" {
			if element, err := s.PointLayer(ctx, wrong[0].Pane, found.Layer, true); err != nil || element.Name != found.Name || element.Shapes[0].Problem != "" {
				t.Errorf("showing it gives %+v, %v", element, err)
			}
		}
	}

	wide := check("/wide")
	if got, want := lines(wide[0]), []string{"wide div#shelf 700 390 true"}; len(got) != 2 || got[0] != want[0] || !strings.HasPrefix(got[1], "wide p#word ") {
		t.Errorf("at 390 there is %v", got)
	}
	if got := lines(wide[5]); len(got) > 1 {
		t.Errorf("at 1920 there is %v", got)
	}

	for _, one := range check("/scrolled") {
		got := slices.DeleteFunc(lines(one), func(line string) bool { return strings.HasPrefix(line, "wide div.row ") }) // It is, in the phones.
		if !slices.Equal(got, []string{"faint span#end 1.6 4.5 true"}) || one.Unsure > 0 {
			t.Errorf("scrolled, pane %d has %v, and %d unsure", one.Pane, got, one.Unsure)
		}
	}

	table := check("/table")[0]
	if len(table.Findings) != 1 || table.Findings[0].Text != "Wind What you see 5 mph Leaves" || table.Headings[0].Text != "Wind and kites" {
		t.Errorf("the words of a table are %+v, and the headings %+v", table.Findings, table.Headings)
	}

	unsure := check("/unsure")[0]
	if len(unsure.Findings) > 0 || unsure.Unsure != 3 {
		t.Errorf("%v, and %d unsure", lines(unsure), unsure.Unsure)
	}
}

// A page is told of once it is another, and a large one is looked at without the pane standing still.
func TestCheckingALargePage(t *testing.T) {
	ctx, s, _ := running(t)
	grown := make(chan int, 100)
	s.tell.Grown = func(pane int) { grown <- pane }
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><html lang="en"><main><h1>Many</h1>` + strings.Repeat(`<div style="background: #fff"><section><p style="color: #999">Grey <b>and bold</b></p></section></div>`, 3000)))
	}))
	defer server.Close()
	if _, err := s.Open(ctx, server.URL); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	begun := time.Now()
	all := s.Check(ctx)
	took := time.Since(begun)
	t.Logf("%d panes took %v", len(all), took.Round(time.Millisecond))
	if took > 10*time.Second {
		t.Errorf("it took %v", took)
	}
	if one := all[0]; len(one.Findings) != 100 || one.Left != 5900 {
		t.Errorf("%d are told and %d left, %s", len(one.Findings), one.Left, one.Problem)
	}
	for len(grown) > 0 {
		<-grown
	}
	ask(ctx, t, s, 1, "document.body.append(document.createElement('p'))")
	select {
	case pane := <-grown:
		if pane != 1 {
			t.Errorf("pane %d changed", pane)
		}
	case <-time.After(5 * time.Second):
		t.Error("nothing said that the page is another")
	}
}
