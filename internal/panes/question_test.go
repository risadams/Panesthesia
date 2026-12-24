package panes

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/risadams/panesthesia/internal/fixtures"
)

// asker stands in for the window, and keeps every question it was given.
type asker struct {
	mu    sync.Mutex
	now   Question
	asked []int // The numbers of the questions, in order.
}

func (a *asker) current() Question {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.now
}

func (a *asker) count() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.asked)
}

func askerOf(s *Service) *asker {
	a := &asker{}
	s.tell.Questioned = func(q Question) {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.now = q
		if q.Kind != "" && (len(a.asked) == 0 || a.asked[len(a.asked)-1] != q.ID) {
			a.asked = append(a.asked, q.ID)
		}
	}
	return a
}

func openQuestions(ctx context.Context, t *testing.T, s *Service, site string) {
	t.Helper()
	if _, err := s.Open(ctx, site+fixtures.Questions); err != nil {
		t.Fatal(err)
	}
	for _, pane := range reference {
		ready(ctx, t, s, pane.ID, fixtures.Questions)
	}
}

func pressNamed(ctx context.Context, t *testing.T, s *Service, id int, name string) {
	t.Helper()
	var at struct{ X, Y float64 }
	evaluate(ctx, t, s, id, fmt.Sprintf(`(({ left, top }) => ({ x: left + 8, y: top + 8 }))(document.querySelector('[name=%s]').getBoundingClientRect())`, name), &at)
	pressAt(ctx, t, s, id, at.X, at.Y)
}

func TestOneAnswerForEveryPaneThatAsks(t *testing.T) {
	ctx, s, site := running(t)
	a := askerOf(s)
	for _, leader := range []int{1, 5} {
		openQuestions(ctx, t, s, site)
		for _, step := range []struct {
			name, message string
			answer        Answer
			want          string
			atOnce        bool // Whether it is answered before the others have asked.
		}{
			{"alert", "Saved", Answer{OK: true}, "seen", false},
			{"confirm", "Delete it?", Answer{OK: true}, "true", false},
			{"confirm", "Delete it?", Answer{}, "false", true},
			{"prompt", "Your name?", Answer{OK: true, Text: "Bea"}, "Bea", true},
			{"prompt", "Your name?", Answer{}, "", false},
		} {
			for _, pane := range reference {
				ask(ctx, t, s, pane.ID, "got.length = 0")
			}
			before := a.count()
			pressNamed(ctx, t, s, leader, step.name)
			many := len(reference)
			if step.atOnce {
				many = 1
			}
			eventually(ctx, t, "asked "+step.name, func() bool { q := a.current(); return q.Message == step.message && len(q.Panes) >= many })
			q := a.current()
			if q.Kind != step.name || q.Site != strings.TrimPrefix(site, "http://") || step.name == "prompt" && q.Value != "Ann" {
				t.Errorf("%s asked as %+v", step.name, q)
			}
			if err := s.Answer(ctx, q.ID, step.answer); err != nil {
				t.Fatal(err)
			}
			for _, pane := range reference {
				eventually(ctx, t, fmt.Sprintf("%s in pane %d answers pane %d", step.name, leader, pane.ID), func() bool {
					page, _ := s.page(pane.ID)
					return !page.stopped.Load() && ask(ctx, t, s, pane.ID, "String(got)") == fmt.Sprintf("%q", step.want)
				})
			}
			if got := a.count() - before; got != 1 {
				t.Errorf("%s was asked %d times", step.name, got)
			}
		}
	}
}

func TestLeavingAPageWithSomethingUnsaved(t *testing.T) {
	ctx, s, site := running(t)
	a := askerOf(s)
	openQuestions(ctx, t, s, site)
	for _, pane := range reference {
		ask(ctx, t, s, pane.ID, "window.clicks = 0, addEventListener('click', () => clicks++), clicks")
	}
	pressNamed(ctx, t, s, 5, "unsaved")
	repeated(ctx, t, s)
	seen := map[int]string{}
	for _, pane := range reference {
		seen[pane.ID] = ask(ctx, t, s, pane.ID, "`${clicks} clicks, used ${navigator.userActivation.hasBeenActive}`")
	}
	// It has failed once in CI, and nobody knows why (#107). This says what each pane had seen.
	defer func() {
		if t.Failed() {
			s.sync.mu.Lock()
			defer s.sync.mu.Unlock()
			t.Logf("asked by %+v, seen %v, notes %v", a.current(), seen, s.sync.notes)
		}
	}()
	for _, leave := range []bool{false, true} {
		opened := make(chan error, 1)
		go func() { _, err := s.Open(ctx, site+"/text"); opened <- err }()
		eventually(ctx, t, "asked in every pane", func() bool { q := a.current(); return q.Kind == "leave" && len(q.Panes) == len(reference) })
		if err := s.Answer(ctx, a.current().ID, Answer{OK: leave}); err != nil {
			t.Fatal(err)
		}
		if err := <-opened; err != nil {
			t.Fatal(err)
		}
		want := fixtures.Questions
		if leave {
			want = "/text"
		}
		for _, pane := range reference {
			ready(ctx, t, s, pane.ID, want)
		}
	}
}

func TestFilesAreChosenOnce(t *testing.T) {
	ctx, s, site := running(t)
	folder := t.TempDir()
	var paths []string
	for _, name := range []string{"a.png", "b.png"} {
		paths = append(paths, filepath.Join(folder, name))
		if err := os.WriteFile(paths[len(paths)-1], []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	wanted := make(chan Files, 9)
	s.tell.ChooseFiles = func(files Files) ([]string, error) { wanted <- files; return paths, nil }
	for _, leader := range []int{1, 5} {
		openQuestions(ctx, t, s, site)
		pressNamed(ctx, t, s, leader, "file")
		for _, pane := range reference {
			eventually(ctx, t, fmt.Sprintf("pane %d has the files", pane.ID), func() bool { return ask(ctx, t, s, pane.ID, "String(got)") == `"a.png,b.png"` })
		}
		if got := <-wanted; !got.Several || got.Folder || strings.Join(got.Accept, " ") != "image/* .pdf" {
			t.Errorf("asked for %+v", got)
		}
		if len(wanted) != 0 {
			t.Error("they were asked for more than once")
		}
		s.questions.clear()
	}
}

func TestANewWindowOpensInItsPane(t *testing.T) {
	ctx, s, site := running(t)
	said := collect(s)
	for _, leader := range []int{1, 5} {
		for name, path := range map[string]string{"new": "/text", "script": "/layout"} {
			openQuestions(ctx, t, s, site)
			pressNamed(ctx, t, s, leader, name)
			for _, pane := range reference {
				ready(ctx, t, s, pane.ID, path)
			}
		}
		openQuestions(ctx, t, s, site)
		pressNamed(ctx, t, s, leader, "blank")
		eventually(ctx, t, "it says so", func() bool { return said.of(leader) == "window" })
		pressNamed(ctx, t, s, leader, "download")
		eventually(ctx, t, "it says so", func() bool { return said.of(leader) == "download" })
	}
	var got struct {
		Infos []struct {
			Kind   string `json:"type"`
			Opener string `json:"openerId"`
		} `json:"targetInfos"`
	}
	eventually(ctx, t, "no window is left", func() bool {
		if err := s.browser.Call(ctx, "Target.getTargets", nil, &got); err != nil {
			t.Fatal(err)
		}
		for _, info := range got.Infos {
			if info.Opener != "" {
				return false
			}
		}
		return true
	})
}

func TestSigningIn(t *testing.T) {
	ctx, s, site := running(t)
	a := askerOf(s)
	open := func() {
		t.Helper()
		if _, err := s.Open(ctx, site+fixtures.Locked); err != nil {
			t.Fatal(err)
		}
	}
	answer := func(again bool, answer Answer) {
		t.Helper()
		eventually(ctx, t, fmt.Sprintf("asked, again: %v (%+v)", again, a.current()), func() bool {
			q := a.current()
			return q.Kind == "sign-in" && q.Again == again
		})
		if q := a.current(); q.Message != "The staging site" || q.Site != strings.TrimPrefix(site, "http://") {
			t.Errorf("asked %+v", q)
		}
		if err := s.Answer(ctx, a.current().ID, answer); err != nil {
			t.Fatal(err)
		}
	}
	s.Together([]int{}) // One answer does for every pane even so.
	open()
	answer(false, Answer{}) // Nobody signs in, and it isn't asked for over and over.
	eventually(ctx, t, "every pane has given up", func() bool {
		for _, pane := range reference {
			page, _ := s.page(pane.ID)
			page.signing.mu.Lock()
			state := page.signing.state
			page.signing.mu.Unlock()
			if state != "" {
				return false
			}
		}
		return a.current().Kind == "" && a.count() == 1
	})
	before := a.count()
	open()
	answer(false, Answer{OK: true, Text: "reader", Password: "wrong"})
	answer(true, Answer{OK: true, Text: "reader", Password: "open sesame"})
	for _, pane := range reference {
		eventually(ctx, t, fmt.Sprintf("pane %d is in", pane.ID), func() bool {
			return strings.Contains(ask(ctx, t, s, pane.ID, "document.body?.textContent ?? ''"), "You're in")
		})
	}
	if got := a.count() - before; got != 2 {
		t.Errorf("asked %d times", got)
	}
	// The browser remembers them.
	open()
	ready(ctx, t, s, 1, fixtures.Locked)
	if a.current().Kind != "" {
		t.Error("asked again")
	}
}

func TestPatterns(t *testing.T) {
	for accept, want := range map[string]string{
		"": "", ".pdf": "*.pdf", "image/png .pdf": "*.png;*.pdf", ".pdf model/unheard-of": "", ".pdf;*.exe": "", ".": "",
	} {
		if got := (Files{Accept: strings.Fields(accept)}).Patterns(); got != want {
			t.Errorf("%q gives %q, want %q", accept, got, want)
		}
	}
}
