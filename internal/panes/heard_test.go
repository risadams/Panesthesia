package panes

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

func TestRolesAndLandmarks(t *testing.T) {
	ctx, s, _ := running(t)
	pages := map[string]string{
		"/fine": `<main><h1 id="title">Bread</h1><div role="tablist" aria-label="Kinds"><button role="tab" aria-selected="true" aria-controls="rye">Rye</button></div><div role="tabpanel" id="rye" aria-labelledby="title">All of it</div>
			<button aria-expanded="false" aria-controls="later">More</button><input type="checkbox" role="switch" aria-label="Sliced"><div role="checkbox" aria-checked="false" tabindex="0">Seeds</div>
			<label for="town">Town</label><input id="town" list="towns" aria-expanded="false"><datalist id="towns"></datalist><section role="doc-chapter region" aria-label="One">One</section>
			<p style="color: #767676">Enough</p><x-thing aria-checked="true">Its own</x-thing><a href="#title" aria-current="page">Here</a></main>`,
		"/wrong": `<main>One</main><div role="main" id="second">Two</div><div role="buton" id="typo">Buy</div><div role="widget" id="none">Abstract</div><button id="misspelt" aria-lable="Buy">Buy</button>
			<div id="opens" aria-expanded="true">Menu</div><button id="ticks" aria-checked="true">Rye</button><span id="named" aria-label="Rye">R</span><div id="unticked" role="checkbox" tabindex="0">Seeds</div>
			<p id="gone" aria-describedby="nothing">Rye</p><label id="astray" for="nowhere">Town</label><button id="pops" aria-controls="notyet">Pop</button><div aria-hidden="true"><div role="buton">Not heard</div></div>`,
		"/bare":  `<p id="grey" style="color: #999">Grey</p><p id="navy" style="background: #001; color: #337">Blue on dark</p><p id="stricter" style="color: #767676">Enough, but not for all</p>`,
		"/heard": `<main><h2 id="say" aria-label="All our bread" title="From the oven">Bread</h2><button id="open" aria-expanded="false" aria-haspopup="menu">More</button><button id="bare"></button><p id="hush" aria-hidden="true">Hush</p><div id="box"><i>Rye</i></div></main>`,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><style>* { margin: 0 } button { padding: 5px }</style>` + pages[r.URL.Path]))
	}))
	defer server.Close()
	const pane = 5
	check := func(path string) []string {
		t.Helper()
		if _, err := s.Open(ctx, server.URL+path); err != nil {
			t.Fatal(err)
		}
		s.Settle(ctx)
		all := []string{}
		for _, one := range s.Check(ctx)[pane-1].Findings {
			if slices.Contains([]string{"heading", "nameless", "lang"}, one.Kind) {
				continue
			}
			all = append(all, strings.TrimSpace(fmt.Sprintf("%s %s %v %v %s", one.Kind, one.Name, one.A, one.Bad, one.What)))
		}
		return all
	}
	same := func(path string, want ...string) {
		t.Helper()
		if got := check(path); !slices.Equal(got, want) {
			t.Errorf("%s has\n%s", path, strings.Join(got, "\n"))
		}
	}
	same("/fine")
	same("/wrong", "role div#typo 0 true buton", "role div#none 0 true widget", "aria button#misspelt 0 true aria-lable", "unfit div#opens 0 true aria-expanded generic", "unfit button#ticks 0 true aria-checked button",
		"unfit span#named 0 false aria-label generic", "needs div#unticked 0 true aria-checked checkbox", "lost p#gone 0 true aria-describedby nothing", "lost label#astray 0 true for nowhere", "lost button#pops 0 false aria-controls notyet", "main div#second 2 true")

	// The colours pass, and are close to what they were.
	same("/bare", "main html 0 false", "faint p#grey 2.8 true #767676", "faint p#navy 1.8 true #6a6fb9")
	if err := s.Strictly(true); err != nil {
		t.Fatal(err)
	}
	same("/bare", "main html 0 false", "faint p#grey 2.8 true #595959", "faint p#navy 1.8 true #8990dd", "faint p#stricter 4.5 true #595959")
	if err := s.Strictly(false); err != nil {
		t.Fatal(err)
	}

	check("/heard")
	hears := func(id string) string {
		t.Helper()
		box := ask(ctx, t, s, pane, fmt.Sprintf("(({ x, y, height }) => [x + 2, y + height / 2] + '')(document.getElementById(%q).getBoundingClientRect())", id))
		var x, y float64
		if _, err := fmt.Sscanf(strings.Trim(box, `"`), "%g,%g", &x, &y); err != nil {
			t.Fatal(err)
		}
		if element, err := s.Point(ctx, pane, x, y, true); err != nil || !strings.HasSuffix(element.Name, "#"+id) {
			t.Fatalf("picked %s instead of %s, %v", element.Name, id, err)
		}
		heard, err := s.Heard(ctx, pane)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprintf("%+v", heard)
	}
	for id, want := range map[string]string{
		"say":  "{Problem: Left: Role:heading Name:All our bread From:aria-label About:From the oven Value: States:[level 2]}",
		"open": "{Problem: Left: Role:button Name:More From:contents About: Value: States:[not expanded opens menu]}",
		"bare": "{Problem: Left: Role:button Name: From: About: Value: States:[]}",
		"hush": "{Problem: Left:ariaHiddenElement Role: Name: From: About: Value: States:[]}",
	} {
		if got := hears(id); got != want {
			t.Errorf("of %s it is told %s", id, got)
		}
	}

	// Its rules are asked for at the same time, and neither lets go of what the other holds.
	hears("say")
	var each sync.WaitGroup
	for range 40 {
		each.Go(func() {
			if heard, err := s.Heard(ctx, pane); err != nil || heard.Role != "heading" {
				t.Errorf("with its rules it is told %+v, %v", heard, err)
			}
		})
		each.Go(func() {
			if rules, err := s.Rules(ctx, pane); err != nil || len(rules) == 0 {
				t.Errorf("while it is heard its rules are %v, %v", rules, err)
			}
		})
	}
	each.Wait()
}
