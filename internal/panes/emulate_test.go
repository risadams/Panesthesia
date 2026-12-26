package panes

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/risadams/panesthesia/internal/fixtures"
)

type said struct {
	Width, Height, Points int
	Touch, Mouse, Mobile  bool
	Scheme, Motion        string
	Contrast              string
	Forced, Opaque        bool
	Print, Saving         bool
	Agent, Platform       string
	Brands                []string
	Sent                  struct{ Agent, Mobile, Platform, Saving string }
	Framed                *said
	Worked                string
}

// hears waits until a pane's page, and the frame and worker in it, have said what they were told.
func hears(ctx context.Context, t *testing.T, s *Service, id int) said {
	t.Helper()
	var got said
	eventually(ctx, t, fmt.Sprintf("pane %d says what it was told", id), func() bool {
		return ask(ctx, t, s, id, `typeof told === 'function' && document.readyState === 'complete' && !!framed && !!worked`) == "true"
	})
	evaluate(ctx, t, s, id, `({ ...told(), sent, framed, worked })`, &got)
	return got
}

// The pass mark of the emulation proof (docs/PLAN.md): each setting on its own in each pane.
func TestEachPaneIsToldItsOwn(t *testing.T) {
	ctx, s, site := running(t)
	// Every setting differs from the pane before, and no two panes are the same.
	want := []Pane{
		{ID: 1, Width: 360, Height: 640, Touch: true, Scheme: "dark", Motion: "reduce", Agent: "iphone", Contrast: "more"},
		{ID: 2, Width: 500, Height: 900, Scheme: "light", Motion: "no-preference", Agent: "android", Saving: true},
		{ID: 3, Width: 800, Height: 1100, Touch: true, Scheme: "dark", Motion: "no-preference", Agent: "safari", Contrast: "less", Opaque: true},
		{ID: 4, Width: 1100, Height: 700, Scheme: "light", Motion: "reduce", Print: true},
		{ID: 5, Width: 1300, Height: 820, Touch: true, Scheme: "light", Motion: "no-preference", Forced: true},
		{ID: 6, Width: 1700, Height: 950, Scheme: "dark", Motion: "reduce", Agent: "iphone"},
	}
	agents := map[string]string{"iphone": "iPhone", "safari": "Macintosh", "android": "Android", "": "Chrome/"}
	check := func(when string) {
		t.Helper()
		for _, pane := range want {
			got := hears(ctx, t, s, pane.ID)
			if got.Width != pane.Width || got.Height != pane.Height {
				t.Errorf("%s: pane %d is %d by %d, want %d by %d", when, pane.ID, got.Width, got.Height, pane.Width, pane.Height)
			}
			for where, heard := range map[string]said{"the page": got, "the frame": *got.Framed} {
				if heard.Touch != pane.Touch || heard.Mouse == pane.Touch || heard.Scheme != pane.Scheme || heard.Motion != pane.Motion {
					t.Errorf("%s: %s in pane %d was told %+v, want %+v", when, where, pane.ID, heard, pane)
				}
				if heard.Forced != pane.Forced || !pane.Forced && heard.Contrast != pane.Contrast || heard.Opaque != pane.Opaque || heard.Print != pane.Print || heard.Saving != pane.Saving || (heard.Sent.Saving == "on") != pane.Saving {
					t.Errorf("%s: %s in pane %d was told %+v, want %+v", when, where, pane.ID, heard, pane)
				}
				for _, agent := range []string{heard.Agent, heard.Sent.Agent, got.Worked} {
					if !strings.Contains(agent, agents[pane.Agent]) || strings.Contains(agent, "Headless") {
						t.Errorf("%s: %s in pane %d heard that it is %s", when, where, pane.ID, agent)
					}
				}
				chromium := pane.Agent == "" || pane.Agent == "android"
				if heard.Mobile != (pane.Agent == "android") || slices.Contains(heard.Brands, "Chromium") != chromium || (heard.Sent.Mobile != "") != chromium {
					t.Errorf("%s: %s in pane %d was given the hints %v %v %+v", when, where, pane.ID, heard.Brands, heard.Mobile, heard.Sent)
				}
			}
		}
	}
	for _, pane := range want {
		if err := s.Change(ctx, pane); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Open(ctx, site+fixtures.Told); err != nil {
		t.Fatal(err)
	}
	check("opened")

	// Changed while the page is open. Each pane takes over what the next one had.
	first := want[0]
	for i := range want {
		next := first
		if i+1 < len(want) {
			next = want[i+1]
		}
		next.ID = want[i].ID
		want[i] = next
		ask(ctx, t, s, next.ID, "framed = worked = undefined; 0")
		if err := s.Change(ctx, next); err != nil {
			t.Fatal(err)
		}
	}
	for _, pane := range want {
		ask(ctx, t, s, pane.ID, "location.reload(); 0")
	}
	check("changed")
	if panes, err := s.Panes(ctx); err != nil || !slices.Equal(panes, want) {
		t.Errorf("the panes are %+v (%v)", panes, err)
	}
}

func TestAChangeThatCannotBeMade(t *testing.T) {
	s := NewService(nil, t.TempDir(), Tell{})
	for _, pane := range []Pane{
		{ID: 1, Width: 0, Height: 500}, {ID: 1, Width: 500, Height: 5000},
		{ID: 1, Width: 500, Height: 500, Scheme: "sepia"}, {ID: 1, Width: 500, Height: 500, Motion: "some"}, {ID: 1, Width: 500, Height: 500, Contrast: "most"}, {ID: 1, Width: 500, Height: 500},
	} {
		if err := s.Change(t.Context(), pane); err == nil {
			t.Errorf("%+v was accepted", pane)
		}
	}
}

// A change shows at once, but one that a page only learns as it loads has to load it again.
func TestAPageIsOnlyLoadedAgainIfItHasToBe(t *testing.T) {
	ctx, s, site := running(t)
	if _, err := s.Open(ctx, site+fixtures.Told+"#here"); err != nil {
		t.Fatal(err)
	}
	pane := reference[4]
	hears(ctx, t, s, pane.ID)
	ask(ctx, t, s, pane.ID, "window.old = 1")
	pane.Scheme, pane.Motion, pane.Width = "dark", "reduce", 900
	if err := s.Change(ctx, pane); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "the page is told", func() bool {
		return ask(ctx, t, s, pane.ID, "[told().scheme, told().motion, innerWidth, window.old].join()") == `"dark,reduce,900,1"`
	})
	pane.Agent = "android"
	if err := s.Change(ctx, pane); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "the page is loaded again", func() bool {
		return ask(ctx, t, s, pane.ID, "typeof told === 'function' && window.old === undefined && sent.agent.includes('Android')") == "true"
	})
}

func TestAFingerInAPane(t *testing.T) {
	ctx, s, site := running(t)
	open := func(path string) {
		t.Helper()
		if _, err := s.Open(ctx, site+path); err != nil {
			t.Fatal(err)
		}
		for _, pane := range reference {
			ready(ctx, t, s, pane.ID, path)
			ask(ctx, t, s, pane.ID, heard)
			ask(ctx, t, s, pane.ID, "scrollTo(0, 0)") // It was opened before, and goes back to where it was.
		}
		time.Sleep(200 * time.Millisecond)
	}
	events := func(id int) string { return ask(ctx, t, s, id, "String(did)") }
	press := func(x, y float64) Event { return Event{Kind: "press", X: x, Y: y, Button: "left", Held: 1, Clicks: 1} }
	drag := func(x, y float64) Event { return Event{Kind: "move", X: x, Y: y, Held: 1} }
	lift := func(x, y float64) Event { return Event{Kind: "release", X: x, Y: y, Button: "left", Clicks: 1} }

	// Dragging a finger scrolls every pane, and presses nothing in any of them.
	open("/text")
	act(ctx, t, s, 1, press(100, 700))
	for y := 680.0; y >= 200; y -= 20 {
		act(ctx, t, s, 1, drag(100, y))
	}
	act(ctx, t, s, 1, lift(100, 200))
	for _, pane := range reference {
		eventually(ctx, t, fmt.Sprintf("pane %d is scrolled", pane.ID), func() bool { return ask(ctx, t, s, pane.ID, "scrollY > 50") == "true" })
	}
	repeated(ctx, t, s)
	if got := events(1); !strings.HasPrefix(got, `"pointerdown`) || strings.Contains(got, "click") {
		t.Errorf("the pane heard %s", got)
	}
	for _, pane := range reference[1:] {
		if got := events(pane.ID); got != `""` {
			t.Errorf("pane %d heard %s", pane.ID, got)
		}
	}

	// With a mouse, a drag selects. A pane with touch would scroll, so it is left alone.
	open("/text")
	act(ctx, t, s, 5, press(100, 300))
	for _, id := range []int{1, 2, 3} {
		ask(ctx, t, s, id, "window.was = scrollY") // What was pressed is brought into sight.
	}
	act(ctx, t, s, 5, drag(200, 400), drag(300, 500), lift(300, 500))
	if got := ask(ctx, t, s, 5, "String(getSelection()).length > 20"); got != "true" {
		t.Error("nothing is selected")
	}
	for _, id := range []int{1, 2, 3} {
		if got := ask(ctx, t, s, id, "scrollY - was + String(did.filter(d => d.startsWith('click')))"); got != `"0"` {
			t.Errorf("pane %d scrolled or was pressed: %s", id, got)
		}
	}

	// Something that is there to be dragged is dragged in all of them, whichever it starts in.
	for _, leader := range []int{1, 5} {
		open("/flash")
		for _, pane := range reference {
			ask(ctx, t, s, pane.ID, `document.body.innerHTML = '<input type=range aria-label=Size min=0 max=100 value=0 style="display:block;width:300px;height:40px;margin:20px 0">'; 0`)
		}
		act(ctx, t, s, leader, press(24, 56), drag(100, 56), drag(166, 56), lift(166, 56))
		for _, pane := range reference {
			got := ask(ctx, t, s, pane.ID, "+document.querySelector('input').value")
			if got < "45" || got > "55" || len(got) != 2 {
				t.Errorf("dragged in pane %d, the slider in pane %d is at %s", leader, pane.ID, got)
			}
		}
	}
}

// A pane without a touch screen has a mouse, whatever else is changed and whatever this computer has.
func TestAPaneKeepsItsMouse(t *testing.T) {
	ctx, s, site := running(t)
	if _, err := s.Open(ctx, site+fixtures.Told); err != nil {
		t.Fatal(err)
	}
	pane := reference[4]
	for _, step := range []struct {
		width int
		touch bool
	}{{900, false}, {910, true}, {920, true}, {930, false}, {940, false}} {
		pane.Width, pane.Touch = step.width, step.touch
		if err := s.Change(ctx, pane); err != nil {
			t.Fatal(err)
		}
		eventually(ctx, t, fmt.Sprintf("with touch %v, a pane %d wide and its frame say so", step.touch, step.width), func() bool {
			got := hears(ctx, t, s, pane.ID)
			return got.Width == step.width && got.Touch == step.touch && got.Mouse != step.touch && got.Framed.Touch == step.touch && got.Framed.Mouse != step.touch
		})
	}
}

// A page that wasn't made for phones is shrunk to fit one. What the window calls a point is
// somewhere else in the page.
func TestAPageThatIsShrunkToFit(t *testing.T) {
	ctx, s, site := running(t)
	if _, err := s.Open(ctx, site+fixtures.Unfit); err != nil {
		t.Fatal(err)
	}
	for _, pane := range reference {
		ready(ctx, t, s, pane.ID, fixtures.Unfit)
		ask(ctx, t, s, pane.ID, heard)
	}
	if err := s.Show(ctx, 1, 390, 844, 1); err != nil {
		t.Fatal(err)
	}
	page, _ := s.page(1)
	eventually(ctx, t, "the page is shrunk", func() bool { return page.told.shrunk() < 0.5 })
	picture, _ := sharpOf(ctx, t, s, 1, 0)
	if got := picture.Bounds(); got.Dx() != 390 || got.Dy() != 844 {
		t.Errorf("its picture is %v", got)
	}
	shrunk := page.told.shrunk()
	act(ctx, t, s, 1, slices.Concat(click(700*shrunk, 320*shrunk), letter("h", 0), letter("i", 0))...)
	for _, pane := range reference {
		if got := ask(ctx, t, s, pane.ID, "document.querySelector('input').value"); got != `"hi"` {
			t.Errorf("pane %d has %s", pane.ID, got)
		}
	}
	// Its visible part is larger than it says, which counts when it is scrolled.
	act(ctx, t, s, 6, wheel(reference[5], 0, 900))
	for _, pane := range reference {
		eventually(ctx, t, fmt.Sprintf("pane %d is at the same place", pane.ID), func() bool { return ask(ctx, t, s, pane.ID, "Math.abs(scrollY - 900) < 3") == "true" })
	}
	// From a pane that isn't, to one that is.
	ask(ctx, t, s, 6, "document.querySelector('button').scrollIntoView({ block: 'center' })")
	var at struct{ X, Y float64 }
	evaluate(ctx, t, s, 6, "(({ left, top }) => ({ x: left + 80, y: top + 30 }))(document.querySelector('button').getBoundingClientRect())", &at)
	act(ctx, t, s, 6, click(at.X, at.Y)...)
	asked := time.Now()
	for _, pane := range reference {
		eventually(ctx, t, fmt.Sprintf("pane %d is pressed", pane.ID), func() bool {
			got := ask(ctx, t, s, pane.ID, "String(did) + ' at ' + scrollY")
			if ctx.Err() == nil && time.Since(asked) > 5*time.Second {
				t.Fatalf("pane %d heard %s", pane.ID, got)
			}
			return strings.Contains(got, "click far")
		})
	}
}
