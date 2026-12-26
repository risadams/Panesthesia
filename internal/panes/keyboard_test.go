package panes

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// raisedIn has the service write down what it says of keyboards.
func raisedIn(s *Service) func(id int) Keyboard {
	var mu sync.Mutex
	told := map[int]Keyboard{}
	s.tell.Raised = func(now Keyboard) {
		mu.Lock()
		defer mu.Unlock()
		told[now.Pane] = now
	}
	return func(id int) Keyboard {
		mu.Lock()
		defer mu.Unlock()
		return told[id]
	}
}

func fieldPage(t *testing.T, viewport string) string {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = fmt.Fprintf(w, `<!doctype html><meta name="viewport" content="width=device-width, viewport-fit=cover%s">
<style>body { margin: 0; height: 3000px } #safe { padding: env(safe-area-inset-top) env(safe-area-inset-right) env(safe-area-inset-bottom) env(safe-area-inset-left) }
#small { position: absolute; width: 1px; height: 100svh } #large { position: absolute; width: 1px; height: 100lvh }</style>
<div id="safe"></div><div id="small"></div><div id="large"></div>
<input name="tick" type="checkbox" style="position: absolute; top: 100px"><input name="low" style="position: absolute; top: 600px"><input name="next" style="position: absolute; top: 650px">
<script>heard = []; visualViewport.addEventListener('resize', () => heard.push(Math.round(visualViewport.height)))</script>`, viewport)
	}))
	t.Cleanup(site.Close)
	return site.URL
}

func TestWhatAPhoneTakesOfAPage(t *testing.T) {
	ctx, s, _ := running(t)
	if _, err := s.Open(ctx, fieldPage(t, "")); err != nil {
		t.Fatal(err)
	}
	ready(ctx, t, s, 1, "/")
	phone := reference[0]
	phone.Width, phone.Height, phone.Notch, phone.Strip, phone.Bars = 400, 800, 50, 30, 90
	const measure = `(() => { const { paddingTop, paddingRight, paddingBottom, paddingLeft } = getComputedStyle(document.querySelector('#safe'))
		return [paddingTop, paddingRight, paddingBottom, paddingLeft, document.querySelector('#small').offsetHeight, document.querySelector('#large').offsetHeight].join(' ') })()`
	for _, one := range []struct {
		width, height int
		want          string
	}{{400, 800, "50px 0px 30px 0px 710 800"}, {800, 400, "0px 50px 18px 50px 310 400"}} {
		phone.Width, phone.Height = one.width, one.height
		if err := s.Change(ctx, phone); err != nil {
			t.Fatal(err)
		}
		var got string
		if evaluate(ctx, t, s, 1, measure, &got); got != one.want {
			t.Errorf("at %d by %d the page has %s, not %s", one.width, one.height, got, one.want)
		}
	}
	// The browser forgets it with each page.
	const last = "0px 50px 18px 50px 310 400"
	if _, err := s.Open(ctx, fieldPage(t, "")+"/other"); err != nil {
		t.Fatal(err)
	}
	ready(ctx, t, s, 1, "/other")
	eventually(ctx, t, "another page has it as well", func() bool { return ask(ctx, t, s, 1, measure) == `"`+last+`"` })
	if err := s.Go(ctx, "reload"); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "a page loaded again has it as well", func() bool {
		return ask(ctx, t, s, 1, "performance.getEntriesByType('navigation')[0].type + "+measure) == `"reload`+last+`"`
	})

	var beside string
	if evaluate(ctx, t, s, 2, measure, &beside); beside[:3] != "0px" {
		t.Errorf("the pane beside it has %s", beside)
	}
	for _, wrong := range []Pane{{Notch: -1}, {Strip: 151}, {Bars: 401}} {
		wrong.ID, wrong.Width, wrong.Height = 1, 400, 800
		if err := s.Change(ctx, wrong); err == nil {
			t.Errorf("%+v was accepted", wrong)
		}
	}
}

func TestAKeyboardComesUpForAField(t *testing.T) {
	for viewport, room := range map[string]bool{"": false, ", interactive-widget=resizes-content": true} {
		t.Run(viewport, func(t *testing.T) {
			ctx, s, _ := running(t)
			up := raisedIn(s)
			phone := reference[0]
			phone.Width, phone.Height, phone.Keys = 400, 800, true
			if err := s.Change(ctx, phone); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Open(ctx, fieldPage(t, viewport)); err != nil {
				t.Fatal(err)
			}
			ready(ctx, t, s, 1, "/")
			ready(ctx, t, s, 2, "/")
			pressNamed(ctx, t, s, 1, "tick")
			pressNamed(ctx, t, s, 1, "low")
			want := Keyboard{Pane: 1, Height: 320, Room: room}
			eventually(ctx, t, "the keyboard comes up", func() bool { return up(1) == want })
			var got struct {
				Bottom, Seen, Inner float64
			}
			look := func() {
				evaluate(ctx, t, s, 1, `({ bottom: document.querySelector('[name=low]').getBoundingClientRect().bottom, seen: visualViewport.height, inner: innerHeight })`, &got)
			}
			look()
			inner := 800.0
			if room {
				inner = 480
			}
			if got.Seen != 480 || got.Inner != inner || got.Bottom > 480 {
				t.Errorf("with the keyboard up the page has %+v", got)
			}
			if other := up(2); other.Height != 0 {
				t.Errorf("a pane without one has %+v", other)
			}

			// It stays from one field to the next, and goes when it is put away.
			pressNamed(ctx, t, s, 1, "next")
			if err := s.PutAway(ctx, 1); err != nil {
				t.Fatal(err)
			}
			eventually(ctx, t, "the keyboard goes", func() bool { return up(1).Height == 0 })
			if look(); got.Seen != 800 || got.Inner != 800 {
				t.Errorf("without the keyboard the page has %+v", got)
			}
			var heard []int
			if evaluate(ctx, t, s, 1, "heard", &heard); len(heard) < 2 || heard[len(heard)-1] != 800 {
				t.Errorf("the page heard of %v", heard)
			}
			testLeaving(ctx, t, s, up)
		})
	}
}

// testLeaving checks that a keyboard goes with its page, and with the size it was for.
func testLeaving(ctx context.Context, t *testing.T, s *Service, up func(int) Keyboard) {
	pressNamed(ctx, t, s, 1, "next")
	eventually(ctx, t, "the keyboard comes up again", func() bool { return up(1).Height == 320 })
	turned := reference[0]
	turned.Width, turned.Height, turned.Keys = 800, 400, true
	if err := s.Change(ctx, turned); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "the keyboard goes when the pane is turned", func() bool { return up(1).Height == 0 })
	eventually(ctx, t, "the page has the whole pane", func() bool { return ask(ctx, t, s, 1, "innerHeight + visualViewport.height") == "800" })
	pressNamed(ctx, t, s, 1, "tick")
	ask(ctx, t, s, 1, "scrollTo(0, 500) ?? 0")
	pressNamed(ctx, t, s, 1, "next")
	eventually(ctx, t, "a flatter one comes up", func() bool { return up(1).Height == 200 })
	if err := s.Go(ctx, "reload"); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "the keyboard goes with its page", func() bool { return up(1).Height == 0 })
	eventually(ctx, t, "the next page has the whole pane", func() bool { return ask(ctx, t, s, 1, "innerHeight") == "400" })
}
