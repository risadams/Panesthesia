package panes

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWhatLiesOverWhat(t *testing.T) {
	ctx, s, _ := running(t)
	pages := map[string]string{
		"/": `<style>body > div, p, nav { position: absolute; left: 0; width: 200px; height: 100px; margin: 0 }</style>
			<nav id="bar" style="position: fixed; top: 0; z-index: 5; width: 100%; height: 50px; background: #fff">Bar</nav>
			<div id="card" style="z-index: 1; top: 20px; background: #eee"><p id="note" style="z-index: 9999; background: #fcc">Note</p></div>
			<div id="glass" style="z-index: 3; top: 60px; height: 20px"></div>
			<div id="passed" style="z-index: 4; top: 60px; height: 20px; pointer-events: none"></div>
			<div id="under" style="z-index: -1; top: 60px; background: #ddd">Under</div>
			<section id="idle" style="z-index: 7; padding-top: 200px">Idle</section>
			<div id="pale" style="top: 400px; z-index: auto; opacity: 0.5; background: #ccc">Pale</div>`,
		// The same boxes each time, thrown together. The browser itself says what is over what.
		"/heap": `<script>
			let seed = 7
			const roll = (all) => all[(seed = (seed * 48271) % 2147483647) % all.length]
			const boxes = [document.body]
			for (let i = 0; i < 90; i++) {
				const box = document.createElement('div')
				box.id = 'b' + i
				Object.assign(box.style, {
					position: roll(['static', 'static', 'relative', 'absolute']), zIndex: roll(['auto', 'auto', '-1', '0', '1', '2']), opacity: roll(['1', '1', '1', '0.9']),
					float: roll(['none', 'none', 'none', 'left']), transform: roll(['none', 'none', 'none', 'translate(5px)']), background: 'rgb(' + i + ' 90 90)', display: roll(['block', 'block', 'block', 'flex']),
					width: roll(['90px', '180px', '300px']), height: roll(['40px', '90px']), margin: roll(['-30px 0 0 10px', '10px -60px -20px 0', '0']), left: roll(['auto', '40px', '200px']), top: roll(['auto', '30px', '160px']),
				})
				roll(boxes).append(box)
				boxes.push(box)
			}
			function truth(id) {
				const own = document.getElementById(id)
				const [over, under] = [new Set(), new Set()]
				for (let x = 1; x < innerWidth; x += 9) for (let y = 1; y < innerHeight; y += 9) {
					const all = document.elementsFromPoint(x, y)
					const at = all.indexOf(own)
					if (at >= 0) for (const [i, one] of all.entries()) if (one.id && one !== own && !own.contains(one)) (i < at ? over : under).add(one)
				}
				return { over, under }
			}
			// What is wrong with what the app says lies over it.
			function wrong(id, heads) {
				const { over, under } = truth(id)
				const has = (one) => heads.some((head) => document.getElementById(head).contains(one))
				return [...[...over].filter((one) => !has(one)).map((one) => 'not told of ' + one.id), ...[...under].filter(has).map((one) => 'told of ' + one.id)].join()
			}
		</script>`,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><body style="margin: 0">` + pages[r.URL.Path]))
	}))
	defer server.Close()
	open := func(path string) {
		t.Helper()
		if _, err := s.Open(ctx, server.URL+path); err != nil {
			t.Fatal(err)
		}
		s.Settle(ctx)
	}
	const pane = 5

	open("/")
	stack, err := s.Stack(ctx, pane)
	if err != nil || stack.Problem != "" {
		t.Fatalf("%+v, %v", stack, err)
	}
	names := []string{}
	for _, one := range stack.Plates {
		names = append(names, fmt.Sprintf("%s %s %s %d", one.Name, one.Why, one.Z, len(one.Parts)))
	}
	want := "html page  1, div#under z-index -1 1, div#pale opacity  1, div#card z-index 1 1, p#note z-index 9999 1, div#glass z-index 3 0, div#passed z-index 4 0, nav#bar position 5 1"
	if got := strings.Join(names, ", "); got != want {
		t.Errorf("the sheets are\n%s, not\n%s", got, want)
	}

	if element, err := s.Point(ctx, pane, 20, 110, true); err != nil || element.Name != "p#note" {
		t.Fatalf("picked %+v, %v", element, err)
	}
	covered, err := s.Over(ctx, pane)
	if err != nil {
		t.Fatal(err)
	}
	got := fmt.Sprint(covered.Own, len(covered.Sheets))
	for _, one := range append(covered.Sheets, covered.Over[0].Plate) {
		got += " " + one.Name
	}
	for _, one := range covered.Over {
		got += fmt.Sprintf(", %s %.1f %v", one.Name, one.Share, one.Clear)
	}
	if want := "true 3 html div#card p#note nav#bar, nav#bar 0.3 false, div#glass 0.2 true"; got != want {
		t.Errorf("over the note: %s, not %s", got, want)
	}

	open("/heap")
	tried := map[string]bool{}
	for x := 15; x < 400; x += 35 {
		for y := 15; y < 700; y += 35 {
			element, err := s.Point(ctx, pane, float64(x), float64(y), true)
			if err != nil {
				t.Fatal(err)
			}
			id, is := strings.CutPrefix(element.Name, "div#")
			if !is || tried[id] {
				continue
			}
			tried[id] = true
			covered, err := s.Over(ctx, pane)
			if err != nil || covered.Problem != "" || covered.Left > 0 {
				t.Fatalf("%s: %+v, %v", id, covered, err)
			}
			heads := []string{}
			for _, one := range covered.Over {
				heads = append(heads, strings.TrimPrefix(one.Name, "div#"))
			}
			all, _ := json.Marshal(heads)
			if wrong := ask(ctx, t, s, pane, fmt.Sprintf("wrong(%q, %s)", id, all)); wrong != `""` {
				t.Errorf("%s: %s, with %s", id, wrong, all)
			}
		}
	}
	if len(tried) < 25 {
		t.Errorf("only %d were tried", len(tried))
	}
}
