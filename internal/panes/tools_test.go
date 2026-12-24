package panes

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/jpeg" // The panes are streamed as that.
	"image/png"
	"math"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/risadams/panesthesia/internal/fixtures"
)

// inTools runs a script in DevTools, where `all` finds elements inside every component.
func inTools(ctx context.Context, t *testing.T, s *Service, expression string) string {
	t.Helper()
	page, _ := s.tools.now()
	if page == nil {
		t.Fatal("they aren't open")
	}
	var answer struct{ Result struct{ Value string } }
	script := `(async () => {
		const inside = (root) => [...root.querySelectorAll('*')].flatMap((one) => [one, ...(one.shadowRoot ? inside(one.shadowRoot) : [])])
		const all = (selector) => inside(document).filter((one) => one.matches(selector))
		const at = (one) => { const box = one?.getBoundingClientRect(); return box ? [box.x + box.width / 2, box.y + box.height / 2].join() : '' }
		return String(await ` + expression + `)
	})()`
	if err := page.Call(ctx, "Runtime.evaluate", map[string]any{"expression": script, "returnByValue": true, "awaitPromise": true}, &answer); err != nil {
		t.Fatal(err)
	}
	return answer.Result.Value
}

func TestDevToolsOfOnePane(t *testing.T) {
	ctx, s, site := running(t)
	var link atomic.Value
	s.tell.Linked = func(address string) { link.Store(address) }
	if _, err := s.Open(ctx, site+fixtures.Pickers); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	if err := s.ShowTools(ctx, 100, 100, 1); err == nil {
		t.Error("they can be shown before they are open")
	}
	was := ask(ctx, t, s, 1, "innerWidth + ' ' + screen.width + ' ' + matchMedia('(hover: none)').matches")
	if err := s.Tools(ctx, 1, 1200, 400, true); err != nil {
		t.Fatal(err)
	}
	if err := s.ShowTools(ctx, 2400, 800, 2); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "they show the pane's page", func() bool {
		return strings.Contains(inTools(ctx, t, s, "all('.elements-disclosure').map((one) => one.textContent).join()"), "html")
	})
	if got := inTools(ctx, t, s, "[innerWidth, innerHeight, matchMedia('(prefers-color-scheme: dark)').matches]"); got != "1200,400,true" {
		t.Errorf("they are %s", got)
	}
	// Nothing of them is beside an empty page.
	if got := inTools(ctx, t, s, "Math.round(all('.main-tabbed-pane')[0]?.getBoundingClientRect().width ?? document.body.innerHTML.length)"); got != "1200" {
		t.Errorf("their own part is %s wide", got)
	}
	if got := ask(ctx, t, s, 1, "innerWidth + ' ' + screen.width + ' ' + matchMedia('(hover: none)').matches"); got != was {
		t.Errorf("the pane was %s and is %s", was, got)
	}
	eventually(ctx, t, "they are drawn as sharp as the screen", func() bool {
		drawn, err := png.DecodeConfig(bytes.NewReader(s.frames.since(ctx, 0)[0].data))
		return err == nil && drawn.Width == 2400 && drawn.Height == 800
	})
	if out := os.Getenv("PANESTHESIA_TEST_PICTURES"); out != "" {
		_ = os.WriteFile(out+"/tools.png", s.frames.since(ctx, 0)[0].data, 0o600)
	}

	// A right press opens a menu that is in the picture.
	press := func(at, button string) {
		t.Helper()
		var x, y float64
		if _, err := fmt.Sscanf(at, "%g,%g", &x, &y); err != nil {
			t.Fatalf("%q: %v", at, err)
		}
		if err := s.UseTools(ctx, []Event{{Kind: "press", X: x, Y: y, Button: button, Clicks: 1}, {Kind: "release", X: x, Y: y, Button: button, Clicks: 1}}); err != nil {
			t.Fatal(err)
		}
	}
	press(inTools(ctx, t, s, "at(all('.elements-disclosure li').at(-1))"), "right")
	eventually(ctx, t, "a menu is open", func() bool { return inTools(ctx, t, s, "all('.soft-context-menu').length > 0") == "true" })
	if err := s.UseTools(ctx, []Event{{Kind: "keydown", Key: "Escape", Code: "Escape", KeyCode: 27}, {Kind: "keyup", Key: "Escape", Code: "Escape", KeyCode: 27}}); err != nil {
		t.Fatal(err)
	}

	inTools(ctx, t, s, "InspectorFrontendHost.openInNewTab('file:///etc/passwd')")
	inTools(ctx, t, s, "InspectorFrontendHost.openInNewTab('https://example.com/docs')")
	eventually(ctx, t, "a link is passed on", func() bool { return link.Load() == "https://example.com/docs" })

	// Nothing that takes a pane's number finds them.
	if _, err := s.page(0); err == nil {
		t.Error("they are a pane")
	}
	// For another pane they open again, and go when it does.
	if err := s.Tools(ctx, 4, 1200, 400, false); err != nil {
		t.Fatal(err)
	}
	if got := inTools(ctx, t, s, "matchMedia('(prefers-color-scheme: dark)').matches"); got != "false" {
		t.Error("they are still dark")
	}
	if err := s.Remove(ctx, 4); err != nil {
		t.Fatal(err)
	}
	if page, _ := s.tools.now(); page != nil {
		t.Error("they are open for a pane that has gone")
	}
	if err := s.CloseTools(ctx); err != nil {
		t.Error(err)
	}
}

func TestAPaneIsPausedInDevTools(t *testing.T) {
	ctx, s, site := running(t)
	if _, err := s.Open(ctx, site+fixtures.Pickers); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	if err := s.Tools(ctx, 1, 1200, 400, false); err != nil {
		t.Fatal(err)
	}
	page, err := s.page(1)
	if err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "they can pause it", func() bool {
		return inTools(ctx, t, s, `import(new URL('core/sdk/sdk.js', location.href)).then(({ DebuggerModel, TargetManager }) =>
			TargetManager.TargetManager.instance().models(DebuggerModel.DebuggerModel).some((one) => one.debuggerEnabled()))`) == "true"
	})
	paused := func(want bool) func() bool { return func() bool { return page.stopped.Load() == want } }
	pause := func() {
		t.Helper()
		if err := page.Send("Runtime.evaluate", map[string]any{"expression": "setTimeout(() => { debugger })"}); err != nil {
			t.Fatal(err)
		}
		eventually(ctx, t, "the page is paused", paused(true))
	}
	pause()
	// Nothing waits for it.
	began := time.Now()
	if err := s.Input(ctx, 2, []Event{{Kind: "press", X: 20, Y: 20, Button: "left", Clicks: 1}, {Kind: "release", X: 20, Y: 20, Button: "left", Clicks: 1}}); err != nil {
		t.Error(err)
	}
	if took := time.Since(began); took > 3*time.Second {
		t.Errorf("a press in another pane took %v", took)
	}
	eventually(ctx, t, "they offer to go on", func() bool {
		return inTools(ctx, t, s, `all('[aria-label^="Resume script"]').some((one) => one.getBoundingClientRect().width > 0)`) == "true"
	})
	if err := s.UseTools(ctx, []Event{{Kind: "keydown", Key: "F8", Code: "F8", KeyCode: 119}, {Kind: "keyup", Key: "F8", Code: "F8", KeyCode: 119}}); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "it goes on", paused(false))
	pause()
	if err := s.CloseTools(ctx); err != nil {
		t.Fatal(err)
	}
	if got := ask(ctx, t, s, 1, "1 + 1"); got != "2" || page.stopped.Load() {
		t.Errorf("once they are closed it answers %q", got)
	}
}

// Pictures of DevTools have to be right while the pointer moves, and not only once it is still.
func TestDevToolsStaySharpUnderThePointer(t *testing.T) {
	ctx, s, site := running(t)
	if _, err := s.Open(ctx, site+fixtures.Pickers); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	// The size is the same all along at first, as it is in the window, so nothing puts it right by chance.
	for round, one := range []struct {
		width, height int // In the window's pixels.
		density       float64
	}{{1400, 380, 1}, {1400, 380, 1}, {1400, 380, 1.25}, {1200, 500, 1.5}, {1000, 300, 2}, {1400, 380, 1.2}, {1400, 380, 1}} {
		if round == 1 { // Closed, and opened again at once.
			if err := s.CloseTools(ctx); err != nil {
				t.Fatal(err)
			}
		}
		if err := s.Tools(ctx, 1, one.width, one.height, false); err != nil {
			t.Fatal(err)
		}
		width, height := int(math.Round(float64(one.width)*one.density)), int(math.Round(float64(one.height)*one.density))
		if err := s.ShowTools(ctx, width, height, one.density); err != nil {
			t.Fatal(err)
		}
		s.frames.mu.Lock()
		before := s.frames.last
		s.frames.mu.Unlock()
		inTools(ctx, t, s, "(window.moved = [], window.listens ??= (addEventListener('mousemove', (event) => moved.push([event.clientX, event.clientY]), true), 1))")
		pictures := map[uint32]string{}
		for i := range 80 {
			if err := s.UseTools(ctx, []Event{{Kind: "move", X: float64(20 + i*17%600), Y: float64(60 + i*7%200)}}); err != nil {
				t.Fatal(err)
			}
			time.Sleep(15 * time.Millisecond)
			s.frames.mu.Lock()
			newest := s.frames.newest[0]
			s.frames.mu.Unlock()
			if newest.number > before {
				drawn, kind, err := image.DecodeConfig(bytes.NewReader(newest.data))
				pictures[newest.number] = fmt.Sprintf("%s %d by %d %v", kind, drawn.Width, drawn.Height, err)
			}
		}
		want := fmt.Sprintf("png %d by %d <nil>", width, height)
		for _, got := range pictures {
			if got != want {
				t.Errorf("at %v a picture is %s, not %s", one.density, got, want)
			}
		}
		if len(pictures) < 3 {
			t.Errorf("at %v there were %d pictures", one.density, len(pictures))
		}
		// The pointer is where it is in the window, whatever the zoom came to.
		if err := s.UseTools(ctx, []Event{{Kind: "move", X: 300, Y: 150}}); err != nil {
			t.Fatal(err)
		}
		var across, down float64
		eventually(ctx, t, "it is over the same", func() bool {
			_, _ = fmt.Sscanf(inTools(ctx, t, s, "[moved.at(-1)[0] / innerWidth, moved.at(-1)[1] / innerHeight].join(' ')"), "%g %g", &across, &down)
			return math.Abs(across-300/float64(one.width)) < 0.01 && math.Abs(down-150/float64(one.height)) < 0.01
		})
	}
}

// The browser gives the page that DevTools are for another size as they open, and the page never knows.
// It would then be drawn too large, with its far corner cut off.
func TestThePaneThatDevToolsAreForStaysAsItIs(t *testing.T) {
	ctx, s, site := running(t)
	if _, err := s.Open(ctx, site+fixtures.Pickers); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	for _, pane := range []Pane{reference[3], reference[0]} { // With a mouse, and with a finger.
		if err := s.Show(ctx, pane.ID, pane.Width/4, pane.Height/4, 1); err != nil {
			t.Fatal(err)
		}
		ask(ctx, t, s, pane.ID, `(() => {
			const corner = document.createElement('div'); corner.id = 'corner'
			corner.style = 'position: fixed; right: 0; bottom: 0; width: 80px; height: 80px; background: black; z-index: 9'
			document.body.append(corner)
		})()`)
		for _, open := range []bool{true, false} {
			if open {
				if err := s.Tools(ctx, pane.ID, 1400, 380, false); err != nil {
					t.Fatal(err)
				}
				if err := s.ShowTools(ctx, 1400, 380, 1); err != nil {
					t.Fatal(err)
				}
				// They take room in the window, so the panes are shown smaller.
				if err := s.Show(ctx, pane.ID, pane.Width/5, pane.Height/5, 1); err != nil {
					t.Fatal(err)
				}
			} else if err := s.CloseTools(ctx); err != nil {
				t.Fatal(err)
			}
			looked, cut := 0, 0
			var last uint32
			for i := range 60 {
				if open { // What the pointer is on is marked in the page.
					if err := s.UseTools(ctx, []Event{{Kind: "move", X: 120, Y: float64(40 + i*11%120)}}); err != nil {
						t.Fatal(err)
					}
				} else {
					ask(ctx, t, s, pane.ID, fmt.Sprintf("document.body.style.background = 'rgb(%d, 200, 200)'", 100+i))
				}
				time.Sleep(20 * time.Millisecond)
				s.frames.mu.Lock()
				newest := s.frames.newest[pane.ID]
				s.frames.mu.Unlock()
				if i < 5 || newest.number == last { // Those before may be from before.
					continue
				}
				last = newest.number
				drawn, _, err := image.Decode(bytes.NewReader(newest.data))
				if err != nil {
					t.Fatal(err)
				}
				looked++
				at := drawn.Bounds().Max
				if red, _, _, _ := drawn.At(at.X-8, at.Y-8).RGBA(); red > 0x4000 {
					cut++
				}
			}
			if looked < 3 || cut > 0 {
				t.Errorf("with DevTools open %v, %d of %d pictures of pane %d lack its corner", open, cut, looked, pane.ID)
			}
		}
	}
}
