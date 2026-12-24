package panes

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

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
	if _, err := s.Open(ctx, strings.Replace(url, "://", "://baker:secret@", 1)+"/?loaf=rye"); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	site := t.TempDir()
	if _, err := s.watchFolder(ctx, site); err != nil {
		t.Fatal(err)
	}
	if err := s.ServiceShutdown(); err != nil {
		t.Fatal(err)
	}
	want := []Pane{reference[0], reference[2], reference[3], reference[4], wide, {Width: 600, Height: 700, Motion: "reduce"}}
	for i := range want {
		want[i].ID = i + 1
	}
	next := NewService(chromium.Find, filepath.Dir(s.kept.path), s.tell)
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

	// Nothing is written once the app has quit, whatever the panes still say.
	if err := os.Remove(s.kept.path); err != nil {
		t.Fatal(err)
	}
	s.keep()
	time.Sleep(2 * soon)
	if _, err := os.Stat(s.kept.path); err == nil {
		t.Error("it was written after the app had quit")
	}
	if err := os.WriteFile(s.kept.path, written, 0o600); err != nil {
		t.Fatal(err)
	}

	// The page and the folder come back when they are asked for, and only the first time.
	next.keepNow()
	if _, err := next.Panes(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = next.ServiceShutdown() })
	if at, err := next.Resume(ctx); at != url+"/?loaf=rye" || err != nil {
		t.Errorf("it opened %q, %v", at, err)
	}
	next.Settle(ctx)
	if at, folder := next.common(), next.Watched().Folder; at != url+"/?loaf=rye" || folder != site {
		t.Errorf("it is at %q and watches %q", at, folder)
	}
	if at, err := next.Resume(ctx); at != "" || err != nil {
		t.Errorf("a second time it opened %q, %v", at, err)
	}

	// Neither a site that is down nor a folder that is gone stays unsaid.
	gone := NewService(chromium.Find, t.TempDir(), s.tell)
	gone.kept.address, gone.kept.folder = "http://127.0.0.1:1/", filepath.Join(site, "gone")
	if _, err := gone.Panes(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = gone.ServiceShutdown() })
	if at, err := gone.Resume(ctx); at != "http://127.0.0.1:1/" || err == nil || !strings.Contains(err.Error(), "there is no folder") || !strings.Contains(err.Error(), ". Also, ") {
		t.Errorf("it opened %q, %v", at, err)
	}
}

func TestWhatIsWorthGoingBackTo(t *testing.T) {
	for address, want := range map[string]string{
		"http://localhost:5173/a?b=c#d": "http://localhost:5173/a?b=c#d",
		"https://me:pass@example.com/":  "https://example.com/",
		"chrome-error://chromewebdata/": "",
		"file:///c:/bread.html":         "",
		"javascript:alert(1)":           "",
		"":                              "",
	} {
		if got := openable(address); got != want {
			t.Errorf("%q is kept as %q", address, got)
		}
	}
}
