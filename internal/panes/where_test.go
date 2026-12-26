package panes

import (
	"fmt"
	"strings"
	"testing"

	"github.com/risadams/panesthesia/internal/fixtures"
)

// Each pane is somewhere of its own. None says where this computer is.
func TestAPaneIsSomewhereElse(t *testing.T) {
	ctx, s, site := running(t)
	want := []Pane{
		{ID: 1, Language: "ar-EG", Zone: "Africa/Cairo", Place: "30.04, 31.24", RTL: true},
		{ID: 2, Language: "fr", Zone: "Europe/Paris"},
		{ID: 3, Language: "ja-JP", Zone: "Asia/Tokyo", Place: "35.68,139.69"},
	}
	for i, pane := range want {
		pane.Width, pane.Height = reference[i].Width, reference[i].Height
		want[i] = pane
		if err := s.Change(ctx, pane); err != nil {
			t.Fatal(err)
		}
	}
	where := `new Promise(done => navigator.geolocation.getCurrentPosition(({ coords }) => done(coords.latitude + ' ' + coords.longitude), ({ code }) => done('refused ' + code)))`
	for range 2 { // The second page is told as well.
		if _, err := s.Open(ctx, site+fixtures.Told); err != nil {
			t.Fatal(err)
		}
		for _, pane := range want {
			page, _ := s.page(pane.ID)
			var got struct {
				Language, Written, Zone, Way string
				Sent                         struct{ Language string }
			}
			eventually(ctx, t, fmt.Sprintf("pane %d has opened", pane.ID), func() bool {
				return ask(ctx, t, s, pane.ID, "typeof told === 'function' && document.readyState === 'complete'") == "true"
			})
			evaluate(ctx, t, s, pane.ID, "({ ...told(), sent })", &got)
			way := map[bool]string{true: "rtl", false: "ltr"}[pane.RTL]
			if got.Language != pane.Language || got.Written != pane.Language || got.Zone != pane.Zone || got.Way != way || !strings.HasPrefix(got.Sent.Language, pane.Language) {
				t.Errorf("pane %d says %+v, want %+v", pane.ID, got, pane)
			}
			var answer struct{ Result struct{ Value string } }
			if err := page.Call(ctx, "Runtime.evaluate", map[string]any{"expression": where, "awaitPromise": true, "returnByValue": true}, &answer); err != nil {
				t.Fatal(err)
			}
			if at := map[int]string{1: "30.04 31.24", 2: "refused 2", 3: "35.68 139.69"}[pane.ID]; answer.Result.Value != at {
				t.Errorf("pane %d is at %q, want %q", pane.ID, answer.Result.Value, at)
			}
		}
	}

	// Put back, it is as this computer has it, and still doesn't say where that is.
	ours := ask(ctx, t, s, 5, "[navigator.language, Intl.DateTimeFormat().resolvedOptions().timeZone].join()")
	plain := want[0]
	plain.Language, plain.Zone, plain.Place, plain.RTL = "", "", "", false
	if err := s.Change(ctx, plain); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "the pane is here again", func() bool {
		return ask(ctx, t, s, 1, "document.readyState === 'complete' && [navigator.language, Intl.DateTimeFormat().resolvedOptions().timeZone].join()") == ours &&
			ask(ctx, t, s, 1, "getComputedStyle(document.documentElement).direction") == `"ltr"`
	})
	page, _ := s.page(1)
	var answer struct{ Result struct{ Value string } }
	if err := page.Call(ctx, "Runtime.evaluate", map[string]any{"expression": where, "awaitPromise": true, "returnByValue": true}, &answer); err != nil || !strings.HasPrefix(answer.Result.Value, "refused") {
		t.Errorf("the pane says it is at %q (%v)", answer.Result.Value, err)
	}

	for _, wrong := range []Pane{{Language: "english please"}, {Zone: "../etc"}, {Zone: "Mars/Olympus"}, {Place: "Cairo"}, {Place: "91, 0"}, {Place: "NaN, 0"}} {
		wrong.ID, wrong.Width, wrong.Height = 1, 400, 800
		if err := s.Change(ctx, wrong); err == nil {
			t.Errorf("%+v was accepted", wrong)
		}
	}
}
