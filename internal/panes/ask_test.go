package panes

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/risadams/panesthesia/internal/fixtures"
)

// window stands in for the window, and keeps what it was last asked and told.
type window struct {
	mu   sync.Mutex
	last Ask
	tip  Tip
}

func (w *window) ask() Ask {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.last
}

func windowOf(s *Service) *window {
	w := &window{}
	s.tell.Asked = func(ask Ask) { w.mu.Lock(); w.last = ask; w.mu.Unlock() }
	s.tell.Tipped = func(tip Tip) { w.mu.Lock(); w.tip = tip; w.mu.Unlock() }
	return w
}

func openPickers(ctx context.Context, t *testing.T, s *Service, site string) {
	t.Helper()
	if _, err := s.Open(ctx, site+fixtures.Pickers); err != nil {
		t.Fatal(err)
	}
	for _, pane := range reference {
		ready(ctx, t, s, pane.ID, fixtures.Pickers)
		eventually(ctx, t, "the frame is there", func() bool {
			return ask(ctx, t, s, pane.ID, "!!document.querySelector('iframe').contentDocument?.querySelector('select')") == "true"
		})
	}
}

// inField is where a field is in a pane, from its left edge, or from its right if that is less than 0.
func inField(ctx context.Context, t *testing.T, s *Service, id int, field string, from float64) (x, y float64) {
	t.Helper()
	var at struct{ X, Y float64 }
	evaluate(ctx, t, s, id, fmt.Sprintf(`(() => {
		const all = root => [...root.querySelectorAll('*')].flatMap(e => [e, ...(e.shadowRoot ? all(e.shadowRoot) : []), ...(e.localName === 'iframe' ? all(e.contentDocument) : [])])
		const e = all(document).find(e => e.name === %q)
		;(e.ownerDocument.defaultView.frameElement ?? e).scrollIntoView({ block: 'center' })
		let { left, top, width, height } = e.getBoundingClientRect()
		const frame = e.ownerDocument.defaultView.frameElement
		if (frame) { const box = frame.getBoundingClientRect(); left += box.left + frame.clientLeft; top += box.top + frame.clientTop }
		return { x: %v < 0 ? left + width + %v : left + %v, y: top + height / 2 }
	})()`, field, from, from, from), &at)
	return at.X, at.Y
}

// pressAt presses as a hand does, which has to get there first. A calendar's icon only takes a
// press from a pointer that is already on it.
func pressAt(ctx context.Context, t *testing.T, s *Service, id int, x, y float64) {
	t.Helper()
	act(ctx, t, s, id, slices.Concat([]Event{{Kind: "move", X: x, Y: y}}, click(x, y))...)
}

// valueOf reads a field, in a shadow root or a frame as well.
func valueOf(field string) string {
	return fmt.Sprintf(`[document, document.querySelector('x-shaded').shadowRoot, document.querySelector('iframe').contentDocument].map(r => r.querySelector('[name=%s]')).find(Boolean).value`, field)
}

func TestWhatOpensOutsideThePage(t *testing.T) {
	ctx, s, site := running(t)
	w := windowOf(s)
	for _, leader := range []int{1, 5} {
		openPickers(ctx, t, s, site)
		for _, step := range []struct {
			press string
			from  float64
			field string // What it is about.
			kind  string
			pick  string
			want  string
		}{
			{"country", 30, "country", "select", "", "nl"},
			{"shaded", 30, "shaded", "select", "1", "large"},
			{"framed", 30, "framed", "select", "1", "green"},
			{"day", -14, "day", "date", "2026-05-17", "2026-05-17"},
			{"calendar", 30, "day", "date", "2026-06-01", "2026-06-01"},
			{"hour", -14, "hour", "time", "10:15", "10:15"},
			{"colour", 30, "colour", "color", "#ff0000", "#ff0000"},
			{"colour", 30, "colour", "color", "#00ff00", "#00ff00"},
		} {
			what := fmt.Sprintf("%s in pane %d", step.press, leader)
			w.mu.Lock()
			w.last = Ask{}
			w.mu.Unlock()
			x, y := inField(ctx, t, s, leader, step.press, step.from)
			pressAt(ctx, t, s, leader, x, y)
			eventually(ctx, t, "asked about "+what, func() bool { return w.ask().Kind == step.kind })
			got := w.ask()
			if got.Pane != leader {
				t.Errorf("%s: asked by pane %d", what, got.Pane)
			}
			if fx, fy := inField(ctx, t, s, leader, step.field, 0); got.X > fx+1 || got.X < fx-1 || got.Y > fy || got.Y+got.Height < fy || got.Width < 150 {
				t.Errorf("%s: said to be at %v,%v and %v by %v, and is at %v,%v", what, got.X, got.Y, got.Width, got.Height, fx, fy)
			}
			pick := step.pick
			if step.press == "country" {
				for i, option := range got.Options {
					if option.Label == "Netherlands" && option.Group == "Near" {
						pick = fmt.Sprint(i)
					}
				}
			}
			act(ctx, t, s, leader, Event{Kind: "choose", Text: pick})
			for _, pane := range reference {
				if value := ask(ctx, t, s, pane.ID, valueOf(step.field)); value != fmt.Sprintf("%q", step.want) {
					t.Errorf("%s: pane %d has %s, want %s", what, pane.ID, value, step.want)
				}
			}
		}
		for _, pane := range reference {
			if got := ask(ctx, t, s, pane.ID, "String(changed.slice(0, 2))"); got != `"input country=nl,change country=nl"` {
				t.Errorf("pane %d heard %s", pane.ID, got)
			}
			if got := ask(ctx, t, s, pane.ID, "document.querySelectorAll('select:open, input:open:not([type=color])').length"); got != "0" {
				t.Errorf("pane %d has %s still open", pane.ID, got)
			}
		}
	}
}

// Closing what the browser opened takes focus away for a moment, and the page mustn't hear of it.
func TestAPageDoesntHearItsPickerClose(t *testing.T) {
	ctx, s, site := running(t)
	w := windowOf(s)
	openPickers(ctx, t, s, site)
	x, y := inField(ctx, t, s, 5, "country", 30)
	pressAt(ctx, t, s, 5, x, y)
	eventually(ctx, t, "asked", func() bool { return w.ask().Kind == "select" })
	if got := ask(ctx, t, s, 5, "String(moved)"); got != `"focus country,focusin country"` && got != `"focus ,focus country,focusin country"` {
		t.Errorf("it heard %s", got)
	}
	// A key opens it again, and the arrows that follow still work as in a browser.
	if got := ask(ctx, t, s, 5, "document.activeElement.name"); got != `"country"` {
		t.Errorf("%s has focus", got)
	}
	// It is forgotten with the page.
	if _, err := s.Open(ctx, site+"/text"); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "nothing is asked", func() bool { return w.ask().Kind == "" })
	act(ctx, t, s, 5, Event{Kind: "choose", Text: "1"})
}

func TestAListThatThePageDrawsItself(t *testing.T) {
	ctx, s, site := running(t)
	w := windowOf(s)
	openPickers(ctx, t, s, site)
	x, y := inField(ctx, t, s, 5, "own", 30)
	pressAt(ctx, t, s, 5, x, y)
	repeated(ctx, t, s)
	if got := ask(ctx, t, s, 5, "document.querySelector('[name=own]').matches(':open')"); got != "true" || w.ask().Kind != "" {
		t.Errorf("open: %s, asked: %+v", got, w.ask())
	}
}

func TestSuggestions(t *testing.T) {
	ctx, s, site := running(t)
	w := windowOf(s)
	openPickers(ctx, t, s, site)
	labels := func() string {
		var all []string
		for _, option := range w.ask().Options {
			all = append(all, option.Label+option.Group)
		}
		return w.ask().Kind + " " + strings.Join(all, ",")
	}
	is := func(want string) {
		t.Helper()
		eventually(ctx, t, want, func() bool { return labels() == want })
	}
	x, y := inField(ctx, t, s, 5, "fruit", 30)
	pressAt(ctx, t, s, 5, x, y)
	is("suggestions Apple,Apricot,BananaLong and yellow")
	act(ctx, t, s, 5, letter("a", 0)...)
	act(ctx, t, s, 5, letter("p", 0)...)
	is("suggestions Apple,Apricot")
	act(ctx, t, s, 5, Event{Kind: "choose", Text: "Apricot"})
	for _, pane := range reference {
		if got := ask(ctx, t, s, pane.ID, valueOf("fruit")); got != `"Apricot"` {
			t.Errorf("pane %d has %s", pane.ID, got)
		}
	}
	act(ctx, t, s, 5, letter("x", 0)...)
	is(" ")
}

func TestTooltips(t *testing.T) {
	ctx, s, site := running(t)
	w := windowOf(s)
	openPickers(ctx, t, s, site)
	says := func(where, want string) {
		t.Helper()
		var at struct{ X, Y float64 }
		evaluate(ctx, t, s, 5, fmt.Sprintf(`(() => { const { left, top, height } = document.querySelector(%q).getBoundingClientRect(); return { x: left + 5, y: top + height / 2 } })()`, where), &at)
		act(ctx, t, s, 5, Event{Kind: "move", X: at.X, Y: at.Y})
		eventually(ctx, t, where+" says "+want, func() bool {
			w.mu.Lock()
			defer w.mu.Unlock()
			return w.tip.Text == want && (want == "" || w.tip.Pane == 5)
		})
	}
	says("[name=country]", "Where to send it")
	says("p[title]", "Said by the paragraph")
	says("p b", "Said by the word")
	says("[name=calendar]", "")
}
