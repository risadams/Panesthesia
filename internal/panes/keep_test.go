package panes

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/risadams/panesthesia/internal/chromium"
)

func TestWhatIsKeptOfThePanes(t *testing.T) {
	folder := t.TempDir()
	if got := NewService(nil, folder, Tell{}).panes; !slices.Equal(got, reference) {
		t.Errorf("the first launch begins with %v", got)
	}
	file := filepath.Join(folder, "panes.json")
	for written, want := range map[string][]Pane{
		`{"panes":[{"id":7,"width":1280,"height":800,"scheme":"dark"},{"id":3,"width":390,"height":844,"touch":true,"agent":"iphone"}]}`: {
			{ID: 1, Width: 1280, Height: 800, Scheme: "dark"}, {ID: 2, Width: 390, Height: 844, Touch: true, Agent: "iphone"},
		},
		`{"panes":[]}`: {},
		`{"panes":[{"width":5,"height":5},{"width":500,"height":600}]}`:                        {{ID: 1, Width: 500, Height: 600}},
		`{"panes":[{"width":500,"height":600,"agent":"netscape"},{"width":500,"height":600}]}`: {{ID: 1, Width: 500, Height: 600}},
		`{"panes":[{"width":5,"height":5}]}`:                                                   reference,
		`{"panes":[{"width":500,"height":600,"later":true}],"more":1}`:                         {{ID: 1, Width: 500, Height: 600}},
		`{"panes":[{"width":500,`:                                                              reference,
		`{"panes":"none"}`:                                                                     reference,
		`{}`:                                                                                   reference,
		``:                                                                                     reference,
	} {
		if err := os.WriteFile(file, []byte(written), 0o600); err != nil {
			t.Fatal(err)
		}
		s := NewService(nil, folder, Tell{})
		if !slices.Equal(s.panes, want) || s.last != len(want) {
			t.Errorf("%s gives %v", written, s.panes)
		}
	}
}

func TestThePanesAreThereAgain(t *testing.T) {
	ctx, s, url := running(t)
	folder := t.TempDir()
	s.kept.path = filepath.Join(folder, "new", "panes.json") // Its folder isn't there yet.
	if err := s.Remove(ctx, 2); err != nil {
		t.Fatal(err)
	}
	wide := reference[5]
	wide.Width, wide.Scheme = 1700, "dark"
	if err := s.Change(ctx, wide); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Add(ctx, Pane{Width: 600, Height: 700, Motion: "reduce"}); err != nil {
		t.Fatal(err)
	}
	// What it is stretched to is only for now.
	if err := s.Focus(ctx, 1, 1100, 700); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open(ctx, url+"/?secret"); err != nil {
		t.Fatal(err)
	}
	if err := s.ServiceShutdown(); err != nil {
		t.Fatal(err)
	}
	want := []Pane{reference[0], reference[2], reference[3], reference[4], wide, {Width: 600, Height: 700, Motion: "reduce"}}
	for i := range want {
		want[i].ID = i + 1
	}
	next := NewService(chromium.Find, filepath.Dir(s.kept.path), Tell{})
	if !slices.Equal(next.panes, want) {
		t.Errorf("next time there are %v, not %v", next.panes, want)
	}
	written, err := os.ReadFile(s.kept.path)
	if err != nil || strings.Contains(string(written), "secret") {
		t.Errorf("%s was written, %v", written, err)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(s.kept.path), "*.new")); len(left) > 0 {
		t.Errorf("%v was left behind", left)
	}
}
