package panes

import (
	"testing"
	"time"
)

func TestAPaneOnASlowNetwork(t *testing.T) {
	ctx, s, site := running(t)
	if _, err := s.Open(ctx, site+"/text"); err != nil {
		t.Fatal(err)
	}
	for _, pane := range reference {
		ready(ctx, t, s, pane.ID, "/text")
	}
	slow, none := reference[4], reference[5]
	slow.Network, slow.Slowed, none.Network = "slow", 6, "none"
	for _, pane := range []Pane{slow, none} {
		if err := s.Change(ctx, pane); err != nil {
			t.Fatal(err)
		}
	}
	// What one is on is its own affair.
	fetched := func(id int) (took float64) {
		page, _ := s.page(id)
		var answer struct{ Result struct{ Value float64 } }
		if err := page.Call(ctx, "Runtime.evaluate", map[string]any{"expression": `(async () => { const from = performance.now(); try { await (await fetch('/layout?' + Math.random())).text() } catch { return -1 } return performance.now() - from })()`, "awaitPromise": true, "returnByValue": true}, &answer); err != nil {
			t.Fatal(err)
		}
		return answer.Result.Value
	}
	if took := fetched(5); took < 500 {
		t.Errorf("on a slow network an answer took %v ms", took)
	}
	if took := fetched(6); took != -1 {
		t.Errorf("without a network an answer took %v ms", took)
	}
	if took := fetched(4); took < 0 || took > 400 {
		t.Errorf("in a pane beside them an answer took %v ms", took)
	}
	work := `(() => { const from = performance.now(); let n = 0; for (let i = 0; i < 3e7; i++) n += i % 7; return performance.now() - from })()`
	var quick, slowed float64
	evaluate(ctx, t, s, 4, work, &quick)
	evaluate(ctx, t, s, 5, work, &slowed)
	if slowed < 2*quick {
		t.Errorf("work took %v ms, and %v ms with a slow processor", quick, slowed)
	}

	// One without a network keeps no other from opening a page, and nobody is told that something is wrong.
	if _, err := s.Open(ctx, site+"/layout"); err != nil {
		t.Errorf("opening a page while one pane has no network: %v", err)
	}
	ready(ctx, t, s, 4, "/layout")
	none.Network, slow.Network, slow.Slowed = "", "", 0
	for _, pane := range []Pane{slow, none} {
		if err := s.Change(ctx, pane); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Open(ctx, site+"/text"); err != nil {
		t.Fatal(err)
	}
	ready(ctx, t, s, 6, "/text")
	ready(ctx, t, s, 5, "/text")
	time.Sleep(100 * time.Millisecond)
	if took := fetched(6); took < 0 || took > 400 {
		t.Errorf("with its network back an answer took %v ms", took)
	}
	for _, wrong := range []Pane{{Network: "carrier pigeon"}, {Slowed: 21}, {Slowed: -1}} {
		wrong.ID, wrong.Width, wrong.Height = 1, 400, 800
		if err := s.Change(ctx, wrong); err == nil {
			t.Errorf("%+v was accepted", wrong)
		}
	}
}
