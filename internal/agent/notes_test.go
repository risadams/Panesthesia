package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/risadams/panesthesia/internal/chromium"
	"github.com/risadams/panesthesia/internal/panes"
)

func TestTheUserShowsAnAgentWhatIsMeant(t *testing.T) {
	ctx, s, at := start(t)
	use := connect(ctx, t, s)
	if result, said := use("picked", nil); !result.IsError || !strings.Contains(said, "nothing is picked") {
		t.Errorf("with nothing picked, it is told %s", said)
	}
	_, said := use("notes", nil)
	contains(t, said, "There are no notes")
	if _, err := s.panes.Open(ctx, at); err != nil {
		t.Fatal(err)
	}
	s.panes.Settle(ctx)

	// The button, in the first pane.
	if got, err := s.panes.Point(ctx, 1, 10, 80, true); err != nil || got.Name == "" {
		t.Fatalf("picked %+v, %v", got, err)
	}
	if got, err := s.panes.Point(ctx, 6, 300, 100, true); err != nil || got.Name != "div.shelf" {
		t.Fatalf("picked %+v, %v", got, err)
	}
	result, said := use("picked", nil)
	if result.IsError {
		t.Fatal(said)
	}
	contains(t, said, "div.shelf “Buy a loaf”, in html > body > main", "Pane 1 (390 by 844, touch, density 3, says it is iphone): 700 by 80, margin 0 0 0 0",
		"The rules for it in panes 1, 2, 3, 4, 5, 6, and the first wins:", "the page:3  .shelf { width: 700px; height: 80px; background: teal; }")

	if err := s.panes.LeaveNote(ctx, 6, "  "); err == nil {
		t.Error("an empty note was left")
	}
	if err := s.panes.LeaveNote(ctx, 6, "Make this fit a phone"); err != nil {
		t.Fatal(err)
	}
	_, said = use("notes", nil)
	contains(t, said, "Note 1, still to be done.\nThe user wrote: Make this fit a phone", "div.shelf “Buy a loaf”", "on "+at+"/")
	// What the user wrote is the user's, and what the element says is the page's.
	if before, _, _ := strings.Cut(said, "What is between"); strings.Contains(before, "loaf") || !strings.Contains(before, "Make this fit") {
		t.Errorf("the page's words are outside the fence: %s", said)
	}
	if result, _ := use("answer_note", map[string]any{"note": 7, "text": "Done"}); !result.IsError {
		t.Error("a note that isn't there was answered")
	}
	if result, said := use("answer_note", map[string]any{"note": 1, "text": "It is 100% wide now", "done": true}); result.IsError {
		t.Error(said)
	}
	want := func(when string, done bool, said ...panes.Remark) {
		t.Helper()
		got := s.panes.Notes()
		if len(got) != 1 || got[0].Done != done || len(got[0].Said) != len(said) {
			t.Fatalf("%s, there is %+v", when, got)
		}
		for i, one := range said {
			if got[0].Said[i] != one {
				t.Errorf("%s, it says %+v and not %+v", when, got[0].Said[i], one)
			}
		}
	}
	first, answer := panes.Remark{Text: "Make this fit a phone"}, panes.Remark{By: "Test agent", Text: "It is 100% wide now"}
	want("answered", true, first, answer)
	if err := s.panes.AddToNote(1, "Not at 390"); err != nil {
		t.Fatal(err)
	}
	want("answered back", false, first, answer, panes.Remark{Text: "Not at 390"})
	did := s.State().Did
	if last := did[len(did)-1]; last.What != "Said that note 1 is done" || last.State != "done" {
		t.Errorf("the log says %+v", last)
	}

	// Where it may no longer look, it isn't told of the notes either.
	s.TakeBack(at)
	s.change(func() { s.allowed[at] = none })
	_, said = use("notes", nil)
	contains(t, said, "There are 1 more, on sites that aren't open")
	if strings.Contains(said, "phone") {
		t.Errorf("it was told %s", said)
	}
}

func TestNotesStay(t *testing.T) {
	ctx, s, at := start(t)
	folder := t.TempDir()
	open := func() *panes.Service {
		shown := panes.NewService(chromium.Find, folder, silent)
		t.Cleanup(func() { _ = shown.ServiceShutdown() })
		return shown
	}
	s.Stop()
	first := open()
	if _, err := first.Panes(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := first.Open(ctx, at); err != nil {
		t.Fatal(err)
	}
	first.Settle(ctx)
	if _, err := first.Point(ctx, 6, 300, 100, true); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"One", "Two"} {
		if err := first.LeaveNote(ctx, 6, text); err != nil {
			t.Fatal(err)
		}
	}
	if err := first.RemoveNote(1); err != nil {
		t.Fatal(err)
	}
	first.Unpick()
	_ = first.ServiceShutdown()

	next := open()
	if got := next.Notes(); len(got) != 1 || got[0].ID != 2 || got[0].Said[0].Text != "Two" {
		t.Fatalf("after another start there is %+v", got)
	}
	if _, err := next.Panes(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := next.PickNoted(ctx, 1, 2); err == nil {
		t.Error("a note was found on a page that isn't open")
	}
	if _, err := next.Open(ctx, at); err != nil {
		t.Fatal(err)
	}
	next.Settle(ctx)
	got, err := next.PickNoted(ctx, 1, 2)
	if err != nil || got.Name != "div.shelf" || len(got.Shapes) != 6 {
		t.Errorf("its element is %+v, %v", got, err)
	}
	if info, err := os.Stat(filepath.Join(folder, "notes.json")); err != nil || info.Size() == 0 {
		t.Errorf("the notes are in %v, %v", info, err)
	}
}
