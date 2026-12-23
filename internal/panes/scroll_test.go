package panes

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/risadams/panesthesia/internal/fixtures"
)

// atTop names the fixture page's elements that are across the top of the view, smallest first, and
// says how far the page can still go.
const atTop = `(() => {
	const across = [...document.querySelectorAll('[data-fixture]')].map(e => [e.dataset.fixture, e.getBoundingClientRect()])
		.filter(([, box]) => box.width > 0 && box.top - visualViewport.offsetTop <= 3 && box.bottom - visualViewport.offsetTop > 3).sort((a, b) => a[1].height - b[1].height)
	return { names: across.map(([name]) => name), y: visualViewport.pageTop, most: document.documentElement.scrollHeight - visualViewport.height, scale: visualViewport.scale }
})()`

type top struct {
	Names   []string
	Y, Most float64
	Scale   float64 // Of a page that was shrunk to fit, which the wheel turns by less.
}

// wheel turns the wheel over the middle of a pane.
func wheel(pane Pane, right, down float64) Event {
	return Event{Kind: "wheel", X: float64(pane.Width) / 2, Y: float64(pane.Height) / 2, DeltaX: right, DeltaY: down}
}

func TestEveryPaneScrollsToTheSameContent(t *testing.T) {
	ctx, s, site := running(t)
	collect(s)
	for _, fixture := range fixtures.Pages() {
		if _, err := s.Open(ctx, site+fixture.Path); err != nil {
			t.Fatal(err)
		}
		for _, pane := range reference {
			ready(ctx, t, s, pane.ID, fixture.Path)
		}
		alike, ended := 0, 0
		for _, leader := range []Pane{reference[0], reference[4]} {
			for _, share := range []float64{0.2, 0.55, 0.8, 1, 0.4, 0} {
				var at top
				evaluate(ctx, t, s, leader.ID, atTop, &at)
				if at.Most < 1 {
					continue
				}
				goal := math.Round(at.Most * share)
				act(ctx, t, s, leader.ID, wheel(leader, 0, (goal-at.Y)*at.Scale))
				eventually(ctx, t, fixture.Path+" is scrolled", func() bool {
					evaluate(ctx, t, s, leader.ID, atTop, &at)
					return math.Abs(at.Y-goal) < 1.5
				})
				for _, pane := range reference {
					var got top
					deadline := time.Now().Add(3 * time.Second)
					for {
						evaluate(ctx, t, s, pane.ID, atTop, &got)
						end := got.Y > got.Most-1.5
						// Between two elements there is nothing to compare.
						same := len(at.Names) > 0 && slices.Contains(got.Names, at.Names[0])
						ok := same || len(at.Names) == 0 || end && share > 0
						switch share {
						case 0:
							ok = got.Y < 1
						case 1:
							ok = end
						}
						if ok {
							if same {
								alike++
							} else {
								ended++
							}
							break
						}
						if time.Now().After(deadline) {
							t.Errorf("%s: pane %d scrolled to %v shows %v: pane %d shows %v, at %v of %v", fixture.Path, leader.ID, share, at.Names, pane.ID, got.Names, got.Y, got.Most)
							break
						}
						time.Sleep(20 * time.Millisecond)
					}
				}
			}
		}
		t.Logf("%s: %d the same, %d at the end of the page or between elements", fixture.Path, alike, ended)
	}
}

func TestScrollingWhenPagesDiffer(t *testing.T) {
	ctx, s, site := running(t)
	said := collect(s)
	if _, err := s.Open(ctx, site+"/flash"); err != nil {
		t.Fatal(err)
	}
	ready(ctx, t, s, 1, "/flash")
	ready(ctx, t, s, 5, "/flash")
	s.Together([]int{1, 5})
	fill := func(id int, html string) {
		var done bool
		evaluate(ctx, t, s, id, fmt.Sprintf(`document.body.innerHTML = %s, scrollTo(0, 0), true`, "`<style>body { margin: 0; padding: 0 }</style>"+html+"`"), &done)
	}
	measure := func(id int, expression string) float64 {
		var got float64
		evaluate(ctx, t, s, id, expression, &got)
		return got
	}
	settled := func(what, expression string, want float64) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for {
			got := measure(5, expression)
			if math.Abs(got-want) < 2 {
				return
			}
			if time.Now().After(deadline) {
				t.Errorf("%s: got %v, want %v", what, got, want)
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	list := func(height int, name string) string {
		return fmt.Sprintf("${Array.from({ length: 60 }, (_, i) => '<p style=\"margin:0;height:%dpx\" id=%s' + i + '>%s ' + i + '</p>').join('')}", height, name, name)
	}
	top := func(id string) string { return "document.querySelector('#" + id + "').getBoundingClientRect().top" }

	// A header that stays in sight, and is taller in one pane than in the other.
	header := func(height int) string {
		return fmt.Sprintf(`<header style="position:sticky;top:0;height:%dpx;background:#ccc">Site</header>`, height)
	}
	fill(1, header(50)+list(100, "row"))
	fill(5, header(120)+list(70, "row"))
	act(ctx, t, s, 1, wheel(reference[0], 0, 2000)) // Row 20 is just below the header.
	settled("below a header", top("row20"), 120)

	// Nothing in common, so the share of the page counts.
	fill(1, list(100, "here"))
	fill(5, list(70, "there"))
	act(ctx, t, s, 1, wheel(reference[0], 0, (6000-844)/2))
	settled("nothing in common", "scrollY / (document.documentElement.scrollHeight - innerHeight) * 100", 50)

	// A part of the page that scrolls by itself, both ways.
	box := func(width, height int) string {
		return fmt.Sprintf(`<div id=box style="width:%dpx;height:%dpx;overflow:auto"><div style="width:3000px">${Array.from({ length: 40 }, (_, i) => '<div style="display:flex">' + Array.from({ length: 30 }, (_, j) => '<span id=c' + i + '-' + j + ' style="flex:none;width:100px;height:50px">' + i + ' ' + j + '</span>').join('') + '</div>').join('')}</div></div>`, width, height)
	}
	fill(1, box(300, 800))
	fill(5, box(700, 500))
	act(ctx, t, s, 1, wheel(reference[0], 0, 500))
	settled("down in a box", "document.querySelector('#box').scrollTop", 500)
	act(ctx, t, s, 1, wheel(reference[0], 1000, 0))
	settled("across in a box", "document.querySelector('#box').scrollLeft", 1000)
	if got := measure(5, "scrollY"); got != 0 {
		t.Errorf("the page scrolled as well, by %v", got)
	}

	// It isn't there at all in the other pane, which says so.
	fill(5, list(70, "row"))
	act(ctx, t, s, 1, wheel(reference[0], 0, 300))
	eventually(ctx, t, "the pane says that it can't follow", func() bool { return said.of(5) == "missing" })

	// Following isn't scrolling: when the other pane is used next, nothing moves.
	fill(1, list(100, "row"))
	act(ctx, t, s, 1, wheel(reference[0], 0, 1030))
	settled("a list again", top("row10"), -21)
	was := measure(1, "scrollY")
	act(ctx, t, s, 5, Event{Kind: "move", X: 30, Y: 30})
	time.Sleep(300 * time.Millisecond)
	if got := measure(1, "scrollY"); got != was {
		t.Errorf("moving the pointer over a pane that followed scrolled the other from %v to %v", was, got)
	}
	act(ctx, t, s, 5, wheel(reference[4], 0, 700))
	eventually(ctx, t, "it leads now", func() bool { return math.Abs(measure(1, "scrollY")-was-1000) < 3 })
}

// A page that scrolls between a press and its release still gets the click, and gets it where it
// was meant.
func TestAScrollInTheMiddleOfAClick(t *testing.T) {
	ctx, s, site := running(t)
	for _, panes := range [][2]int{{1, 5}, {5, 1}, {5, 6}, {1, 2}} { // The first three have a touch screen.
		from, to := panes[0], panes[1]
		if _, err := s.Open(ctx, site+"/flash"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Open(ctx, site+"/text"); err != nil {
			t.Fatal(err)
		}
		for _, id := range panes {
			ready(ctx, t, s, id, "/text")
			ask(ctx, t, s, id, "scrollTo(0, 1000)")
			ask(ctx, t, s, id, heard)
		}
		// What one is scrolled by here, others may still be following.
		was := ""
		eventually(ctx, t, "the panes are still", func() bool {
			repeated(ctx, t, s)
			before := was
			was = ask(ctx, t, s, from, "scrollY") + " " + ask(ctx, t, s, to, "scrollY")
			time.Sleep(100 * time.Millisecond)
			return was == before
		})
		// Something that comes to be elsewhere in the pane when it is brought back into sight.
		var at struct {
			X, Y float64
			Name string
		}
		evaluate(ctx, t, s, from, `(() => {
			for (const element of document.querySelectorAll('p[data-fixture]')) {
				const { left, top } = element.getBoundingClientRect()
				if (top > 20) return { x: left + 20, y: top + 8, name: element.dataset.fixture }
			}
		})()`, &at)
		press := click(at.X, at.Y)
		act(ctx, t, s, from, press[0])
		ask(ctx, t, s, to, "scrollTo(0, 5000)")
		act(ctx, t, s, from, press[1])
		want := fmt.Sprintf(`"pointerdown %s,click %s"`, at.Name, at.Name)
		for _, id := range panes {
			eventually(ctx, t, fmt.Sprintf("from pane %d to %d, pane %d is pressed", from, to, id), func() bool {
				return strings.Contains(ask(ctx, t, s, id, "String(did)"), "click")
			})
			if got := ask(ctx, t, s, id, "String(did)"); got != want {
				t.Errorf("from pane %d to %d: pane %d heard %s, want %s", from, to, id, got, want)
			}
		}
	}
}

// Scrolling moves the page under the pointer, so the pointer has to find its place again.
func TestThePointerIsRightAfterAScroll(t *testing.T) {
	ctx, s, site := running(t)
	withMice(ctx, t, s)
	if _, err := s.Open(ctx, site+"/text"); err != nil {
		t.Fatal(err)
	}
	for _, pane := range reference {
		ready(ctx, t, s, pane.ID, "/text")
	}
	type pointed struct {
		On    string
		Sight bool
	}
	act(ctx, t, s, 1, Event{Kind: "move", X: 60, Y: 60})
	for _, distance := range []float64{1500, 900} {
		var before, on pointed
		eventually(ctx, t, "the pane points at something", func() bool {
			evaluate(ctx, t, s, 1, pointedAt+`("title")`, &before)
			return before.On != ""
		})
		act(ctx, t, s, 1, wheel(Pane{Width: 120, Height: 120}, 0, distance))
		eventually(ctx, t, "the pane that scrolled points at something else", func() bool {
			evaluate(ctx, t, s, 1, pointedAt+`("title")`, &on)
			return on.On != before.On && on.On != ""
		})
		for _, pane := range reference[1:] {
			var got pointed
			for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(20 * time.Millisecond) {
				evaluate(ctx, t, s, pane.ID, fmt.Sprintf("%s(%q)", pointedAt, on.On), &got)
				if got.On == on.On || !got.Sight && got.On == "" {
					break
				}
				if time.Now().After(deadline) {
					t.Errorf("after %v, pane %d points at %q, want %q", distance, pane.ID, got.On, on.On)
					break
				}
			}
		}
	}
}
