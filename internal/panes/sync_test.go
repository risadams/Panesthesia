package panes

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/risadams/panesthesia/internal/fixtures"
)

// heard has a page write down what it is given, and where.
const heard = `window.did = []; for (const kind of ['pointerdown', 'pointercancel', 'click', 'keydown', 'copy', 'paste'])
	addEventListener(kind, e => { if (kind === 'click') e.preventDefault(); if (e.isTrusted) did.push(kind + ' ' + (e.target.closest?.('[data-fixture]')?.dataset.fixture ?? e.target.localName)) }, true); 0`

func click(x, y float64) []Event {
	return []Event{{Kind: "press", X: x, Y: y, Button: "left", Held: 1, Clicks: 1}, {Kind: "release", X: x, Y: y, Button: "left", Clicks: 1}}
}

// notes collects what the panes say about following.
type notes struct {
	mu     sync.Mutex
	newest map[int]string
}

func (n *notes) of(id int) string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.newest[id]
}

func collect(s *Service) *notes {
	n := &notes{newest: map[int]string{}}
	s.tell.Followed = func(note Note) {
		n.mu.Lock()
		defer n.mu.Unlock()
		n.newest[note.Pane] = note.Problem
	}
	return n
}

// repeated waits until the other panes have done everything.
func repeated(ctx context.Context, t *testing.T, s *Service) {
	t.Helper()
	eventually(ctx, t, "the other panes are done", func() bool {
		s.sync.mu.Lock()
		defer s.sync.mu.Unlock()
		return !s.sync.busy
	})
}

func act(ctx context.Context, t *testing.T, s *Service, id int, events ...Event) {
	t.Helper()
	if err := s.Input(ctx, id, events); err != nil {
		t.Fatal(err)
	}
	repeated(ctx, t, s)
}

// pointedAt names the fixture page's element the pointer is on, and says whether another is in
// sight where the pointer could be on it.
const pointedAt = `(name => {
	const on = [...document.querySelectorAll('[data-fixture]:hover')].at(-1)?.dataset.fixture ?? ''
	const spots = [...document.querySelector('[data-fixture="' + name + '"]').getClientRects()].filter(box => box.width > 0)
	return { on, sight: spots.some(box => box.top < innerHeight - 1 && box.bottom > 1 && box.left < innerWidth - 1 && box.right > 1) }
})`

// The pass mark of the syncing proof (docs/PLAN.md): the pointer and a press reach the same
// element in every pane that shows it, on every fixture page, and nothing in one that doesn't.
func TestAPressReachesTheSameElementInEveryPane(t *testing.T) {
	t.Run("with touch screens and mice", func(t *testing.T) { everyPress(t, reference) })
	mice := slices.Clone(reference)
	for i := range mice {
		mice[i].Touch = false
	}
	t.Run("with mice", func(t *testing.T) { everyPress(t, mice) })
}

func everyPress(t *testing.T, panes []Pane) {
	ctx, s, site := running(t)
	for _, pane := range panes {
		if err := s.Change(ctx, pane); err != nil {
			t.Fatal(err)
		}
	}
	said := collect(s)
	for _, fixture := range fixtures.Pages() {
		if _, err := s.Open(ctx, site+fixture.Path); err != nil {
			t.Fatal(err)
		}
		shows := map[int]map[string]bool{}
		for _, pane := range panes {
			ready(ctx, t, s, pane.ID, fixture.Path)
			ask(ctx, t, s, pane.ID, heard)
			var all map[string]bool
			evaluate(ctx, t, s, pane.ID, `Object.fromEntries([...document.querySelectorAll('[data-fixture]')].map(e => [e.dataset.fixture, e.getClientRects().length > 0]))`, &all)
			shows[pane.ID] = all
		}
		reached, refused, crowded, hovered, unseen := 0, 0, 0, 0, 0
		for _, from := range []int{1, 5} {
			names := []string{}
			for name, shown := range shows[from] {
				if shown && worthTrying(name) {
					names = append(names, name)
				}
			}
			slices.Sort(names)
			for i := 0; i < len(names); i += max(1, len(names)/8) {
				var at struct {
					X, Y float64
					Name string
				}
				evaluate(ctx, t, s, from, fmt.Sprintf(`(() => {
					const element = document.querySelector('[data-fixture="%s"]')
					element.scrollIntoView({ block: 'center', inline: 'center', behavior: 'instant' })
					const box = element.getClientRects()[0]
					const x = box.left + Math.min(box.width / 2, 30) - visualViewport.offsetLeft, y = box.top + Math.min(box.height / 2, 8) - visualViewport.offsetTop
					return { x, y, name: (%s)(x, y) }
				})()`, names[i], namedAt), &at)
				for _, pane := range panes {
					ask(ctx, t, s, pane.ID, "did.length = 0")
				}
				act(ctx, t, s, from, Event{Kind: "move", X: at.X, Y: at.Y})
				for _, pane := range panes {
					// A finger is nowhere until it presses.
					if !shows[pane.ID][at.Name] || pane.Touch || panes[from-1].Touch {
						continue
					}
					var pointed struct {
						On    string
						Sight bool
					}
					eventually(ctx, t, fmt.Sprintf("%s: pane %d has the pointer on %s, if that is in sight", fixture.Path, pane.ID, at.Name), func() bool {
						evaluate(ctx, t, s, pane.ID, fmt.Sprintf("%s(%q)", pointedAt, at.Name), &pointed)
						return pointed.On == at.Name || !pointed.Sight && pointed.On == ""
					})
					if pointed.On == at.Name {
						hovered++
					} else {
						unseen++
					}
				}
				act(ctx, t, s, from, click(at.X, at.Y)...)
				if panes[from-1].Touch {
					// A phone takes a finger to mean the nearest thing that can be pressed. Then that
					// is what the others press.
					var meant string
					evaluate(ctx, t, s, from, `(name => document.querySelector('[data-fixture="' + name + '"]')?.matches('a, button, input') ? name : '')((did[0] ?? '').split(' ')[1])`, &meant)
					if meant != "" && meant != at.Name {
						t.Logf("%s: a finger on %s in pane %d means %s", fixture.Path, at.Name, from, meant)
						at.Name = meant
					}
				}
				for _, pane := range panes {
					got := ask(ctx, t, s, pane.ID, "String(did)")
					want := fmt.Sprintf(`"pointerdown %[1]s,click %[1]s"`, at.Name)
					switch {
					case said.of(pane.ID) == "crowded" && pane.Touch:
						// A finger there would press something else, so there is none.
						want = `""`
						crowded++
					case !shows[pane.ID][at.Name]:
						want = `""`
						refused++
						if said.of(pane.ID) == "" {
							t.Errorf("%s: %s isn't in pane %d, which doesn't say so", fixture.Path, at.Name, pane.ID)
						}
					default:
						reached++
					}
					if got != want {
						t.Errorf("%s: %s pressed in pane %d: pane %d heard %s, want %s (%s)", fixture.Path, at.Name, from, pane.ID, got, want, said.of(pane.ID))
					}
				}
			}
		}
		t.Logf("%s: %d pressed, %d rightly refused, %d too crowded for a finger, %d pointed at, %d out of sight", fixture.Path, reached, refused, crowded, hovered, unseen)
	}
}

// After a scroll the panes find the pointer's place again, a moment later. By then it may be
// somewhere else: in one of them.
func TestThePointerStaysInThePaneThatIsUsed(t *testing.T) {
	ctx, s, site := running(t)
	withMice(ctx, t, s)
	if _, err := s.Open(ctx, site+"/repeated"); err != nil {
		t.Fatal(err)
	}
	for _, pane := range reference {
		ready(ctx, t, s, pane.ID, "/repeated")
	}
	spot := func(id int, name string) Event {
		var at struct{ X, Y float64 }
		evaluate(ctx, t, s, id, fmt.Sprintf(`(() => { const box = document.querySelector('[data-fixture="%s"]').getBoundingClientRect(); return { x: box.left + 30, y: box.top + 8 } })()`, name), &at)
		return Event{Kind: "move", X: at.X, Y: at.Y}
	}
	on := func(id int, name string) func() bool {
		return func() bool {
			return ask(ctx, t, s, id, `[...document.querySelectorAll('[data-fixture]:hover')].at(-1)?.dataset.fixture`) == fmt.Sprintf("%q", name)
		}
	}
	act(ctx, t, s, 4, spot(4, "row-3"))
	eventually(ctx, t, "the others follow", on(5, "row-3"))
	s.sync.mu.Lock()
	late := *s.sync.pointer
	s.sync.mu.Unlock()
	act(ctx, t, s, 5, spot(5, "row-1"))
	eventually(ctx, t, "it is where it was put", on(5, "row-1"))
	if err := late.leader.inWorld(ctx, "describe", &late.target, late.event.X, late.event.Y); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int{5, 6} {
		page, err := s.page(id)
		if err != nil {
			t.Fatal(err)
		}
		s.repeat(ctx, page, late, false)
	}
	late.target = nil // Or the pane was too busy to say what it was on.
	used, err := s.page(5)
	if err != nil {
		t.Fatal(err)
	}
	s.repeat(ctx, used, late, false)
	eventually(ctx, t, "one that isn't used is moved", on(6, "row-3"))
	time.Sleep(100 * time.Millisecond)
	if !on(5, "row-1")() {
		t.Error("another pane moved the pointer in the one that is used")
	}
}

func TestTypingAndThePointerAreFollowed(t *testing.T) {
	ctx, s, site := running(t)
	withMice(ctx, t, s)
	said := collect(s)
	copied := make(chan string, 20)
	s.tell.Copied = func(text string) { copied <- text }
	if _, err := s.Open(ctx, site+"/moved"); err != nil {
		t.Fatal(err)
	}
	every := func(expression, want string) {
		t.Helper()
		for _, pane := range reference {
			if got := ask(ctx, t, s, pane.ID, expression); got != want {
				t.Errorf("pane %d: %s is %s, want %s", pane.ID, expression, got, want)
			}
		}
	}
	for _, pane := range reference {
		ready(ctx, t, s, pane.ID, "/moved")
		ask(ctx, t, s, pane.ID, heard)
	}
	point := func(id int, selector string) (x, y float64) {
		t.Helper()
		var at struct{ X, Y float64 }
		evaluate(ctx, t, s, id, fmt.Sprintf(`(() => { const box = document.querySelector('%s').getBoundingClientRect(); return { x: box.left + box.width / 2, y: box.top + box.height / 2 } })()`, selector), &at)
		return at.X, at.Y
	}

	// The field is in the header of some panes and beside the content in others.
	x, y := point(1, "input")
	act(ctx, t, s, 1, slices.Concat(click(x, y), letter("h", 0), letter("i", 0))...)
	every("document.querySelector('input').value", `"hi"`)

	// All of them copy, and only the one in use is heard.
	act(ctx, t, s, 1, slices.Concat(letter("a", shortcut()), letter("c", shortcut()))...)
	every("did.filter(d => d.startsWith('copy')).length", "1")
	time.Sleep(200 * time.Millisecond)
	if len(copied) != 1 {
		t.Errorf("%d panes handed over what they copied, want 1", len(copied))
	}
	act(ctx, t, s, 1, Event{Kind: "paste", Text: "pasted"})
	every("document.querySelector('input').value", `"pasted"`)

	// Another pane takes over, in the middle of the same field.
	act(ctx, t, s, 5, letter("x", 0)...)
	every("document.querySelector('input').value", `"pastedx"`)

	// The pointer goes to the same place, and out of a pane that has no such place.
	x, y = point(5, "[data-fixture=menu-used]")
	act(ctx, t, s, 5, Event{Kind: "move", X: x, Y: y})
	for _, pane := range reference {
		// A pane where it is out of sight isn't scrolled for it.
		in := ask(ctx, t, s, pane.ID, "document.querySelector('[data-fixture=menu-used]').getBoundingClientRect().top < innerHeight")
		eventually(ctx, t, fmt.Sprintf("pane %d has the pointer there, if that is in sight", pane.ID), func() bool {
			return ask(ctx, t, s, pane.ID, "document.querySelector('[data-fixture=menu-used]').matches(':hover')") == in
		})
	}

	// A press that is let go of somewhere else isn't a click.
	for _, pane := range reference {
		ask(ctx, t, s, pane.ID, "did.length = 0")
	}
	ask(ctx, t, s, 5, `document.body.insertAdjacentHTML('beforeend', '<p id=only style="position:fixed;right:0;bottom:0;margin:0">Only here</p>')`)
	away, below := point(5, "#only")
	act(ctx, t, s, 5, Event{Kind: "press", X: x, Y: y, Button: "left", Held: 1, Clicks: 1})
	act(ctx, t, s, 5, Event{Kind: "release", X: away, Y: below, Button: "left", Clicks: 1})
	for _, pane := range reference {
		if got := ask(ctx, t, s, pane.ID, "String(did)"); strings.Contains(got, "click menu") || !strings.Contains(got, "pointerdown menu-used") {
			t.Errorf("pane %d heard %s", pane.ID, got)
		}
	}

	// A pane without the element does nothing, says so, and says when that is over.
	ask(ctx, t, s, 2, "document.querySelector('form').hidden = true")
	x, y = point(1, "input")
	act(ctx, t, s, 1, slices.Concat(click(x, y), letter("y", 0))...)
	if got := said.of(2); got != "hidden" {
		t.Errorf("pane 2 says %q", got)
	}
	if got := ask(ctx, t, s, 2, "document.querySelector('input').value"); got != `"pastedx"` {
		t.Errorf("a field that is hidden was typed in: %s", got)
	}
	ask(ctx, t, s, 2, "document.querySelector('form').hidden = false")
	act(ctx, t, s, 1, letter("z", 0)...)
	if got := said.of(2); got != "" {
		t.Errorf("pane 2 still says %q", got)
	}

	// A pane on its own neither follows nor leads.
	s.Together([]int{1, 2, 3, 4, 6})
	set := func() {
		for _, pane := range reference {
			ask(ctx, t, s, pane.ID, "document.querySelector('input').value = ''")
		}
	}
	values := func() string {
		var all []string
		for _, pane := range reference {
			all = append(all, strings.Trim(ask(ctx, t, s, pane.ID, "document.querySelector('input').value"), `"`))
		}
		return strings.Join(all, " ")
	}
	set()
	act(ctx, t, s, 1, letter("a", 0)...)
	if got := values(); got != "a a a a  a" {
		t.Errorf("typing in pane 1 gave %q", got)
	}
	act(ctx, t, s, 5, letter("b", 0)...)
	if got := values(); got != "a a a a b a" {
		t.Errorf("typing in pane 5 gave %q", got)
	}
}

// Following another pane never holds up the one that is used.
func TestAPaneThatIsStuckHoldsUpNoOther(t *testing.T) {
	ctx, s, site := running(t)
	if _, err := s.Open(ctx, site+"/moved"); err != nil {
		t.Fatal(err)
	}
	for _, pane := range reference {
		ready(ctx, t, s, pane.ID, "/moved")
	}
	stuck, _ := s.page(3)
	start := time.Now()
	if err := stuck.Send("Runtime.evaluate", map[string]any{"expression": "for (const end = Date.now() + 3000; Date.now() < end;);"}); err != nil {
		t.Fatal(err)
	}
	ask(ctx, t, s, 1, "document.querySelector('input').focus()")
	for range 5 {
		if err := s.Input(ctx, 1, letter("a", 0)); err != nil {
			t.Fatal(err)
		}
	}
	// It is stuck for 3 seconds, so anything less didn't wait for it.
	if took := time.Since(start); took > 2500*time.Millisecond {
		t.Errorf("five letters took %v", took)
	}
	repeated(ctx, t, s)
	if got := ask(ctx, t, s, 3, "document.querySelector('input').value"); got != `"aaaaa"` {
		t.Errorf("the stuck pane ended up with %s", got)
	}
}

func TestDescribingAFocusThatIsTheSame(t *testing.T) {
	ctx, s, site := running(t)
	if _, err := s.Open(ctx, site+"/moved"); err != nil {
		t.Fatal(err)
	}
	ready(ctx, t, s, 1, "/moved")
	page, _ := s.page(1)
	ask(ctx, t, s, 1, "document.querySelector('input').focus()")
	for i, want := range []bool{false, true, false} {
		var got json.RawMessage
		if err := page.inWorld(ctx, "describeFocus", &got, i == 2); err != nil {
			t.Fatal(err)
		}
		if same := string(got) == `"same"`; same != want {
			t.Errorf("%d: got %s", i, got)
		}
	}
}

// A page that is busy for a while takes its time to say what is typed in. The others wait for it.
func TestTypingInABusyPageIsFollowed(t *testing.T) {
	ctx, s, site := running(t)
	if _, err := s.Open(ctx, site+"/moved"); err != nil {
		t.Fatal(err)
	}
	for _, pane := range reference {
		ready(ctx, t, s, pane.ID, "/moved")
	}
	ask(ctx, t, s, 1, "document.querySelector('input').focus()")
	busy, _ := s.page(1)
	if err := busy.Send("Runtime.evaluate", map[string]any{"expression": "for (const end = Date.now() + 1000; Date.now() < end;);"}); err != nil {
		t.Fatal(err)
	}
	act(ctx, t, s, 1, slices.Concat(letter("o", 0), letter("k", 0))...)
	for _, pane := range reference {
		if got := ask(ctx, t, s, pane.ID, "document.querySelector('input').value"); got != `"ok"` {
			t.Errorf("pane %d has %s", pane.ID, got)
		}
	}
}
