package panes

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// watched is a settler whose pictures are words. Sharp ones are in capitals.
type watched struct {
	*settler
	page  string // What the page would be drawn as, sharp.
	fails error
	shown []string
	took  int
}

func watch() *watched {
	w := &watched{}
	w.settler = &settler{
		show: func(picture []byte) { w.shown = append(w.shown, string(picture)) },
		still: func(context.Context) ([]byte, error) {
			w.took++
			page := w.page
			time.Sleep(50 * time.Millisecond) // About what the browser takes.
			return []byte(page), w.fails
		},
	}
	return w
}

func (w *watched) change(stream, sharp string) {
	w.page = sharp
	w.stream([]byte(stream))
}

func (w *watched) expect(t *testing.T, what string, want ...string) {
	t.Helper()
	synctest.Wait()
	if len(w.shown) != len(want) {
		t.Errorf("%s: showed %q, want %q", what, w.shown, want)
	} else {
		for i := range want {
			if w.shown[i] != want[i] {
				t.Errorf("%s: showed %q, want %q", what, w.shown, want)
				break
			}
		}
	}
	w.shown = nil
}

func TestAPaneStreamsWhileItMovesAndIsSharpOnceStill(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch()
		for _, picture := range []string{"a", "b", "c"} {
			w.change(picture, "C")
			time.Sleep(30 * time.Millisecond)
		}
		w.expect(t, "moving", "a", "b", "c")
		time.Sleep(time.Second)
		w.expect(t, "still", "C")
		if w.took != 1 {
			t.Errorf("%d sharp pictures were taken, want 1", w.took)
		}
	})
}

func TestTheStreamRepeatingItselfIsNoChange(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch()
		w.change("a", "A")
		time.Sleep(time.Second)
		w.expect(t, "still", "a", "A")
		w.change("a", "A")
		time.Sleep(time.Second)
		w.expect(t, "the same again")
		if w.took != 1 {
			t.Errorf("%d sharp pictures were taken, want 1", w.took)
		}
	})
}

func TestASmallChangeToASharpPaneStaysSharp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch()
		w.change("a", "A")
		time.Sleep(time.Second)
		w.shown = nil
		w.change("caret", "CARET")
		time.Sleep(time.Second)
		w.expect(t, "a caret", "CARET")
		// The browser drew the same thing a little differently, so there is nothing to show.
		w.change("caret, other bytes", "CARET")
		time.Sleep(time.Second)
		w.expect(t, "no real change")
	})
}

func TestMovementIsShownFromItsSecondPicture(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch()
		w.change("a", "A")
		time.Sleep(time.Second)
		w.shown = nil
		for _, picture := range []string{"b", "c", "d"} {
			w.change(picture, "D")
			time.Sleep(16 * time.Millisecond)
		}
		w.expect(t, "moving by itself", "c", "d")
	})
}

func TestAChangeAfterThePointerIsShownAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch()
		w.change("a", "A")
		time.Sleep(time.Second)
		w.shown = nil
		w.touch()
		w.change("pressed", "PRESSED")
		w.expect(t, "a press", "pressed")
	})
}

func TestASharpPictureOfAnOlderPageIsDropped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch()
		w.change("a", "A")
		time.Sleep(calm + 10*time.Millisecond) // The sharp picture of "a" is being taken.
		w.change("b", "B")
		time.Sleep(time.Second)
		w.expect(t, "a change meanwhile", "a", "b", "B")
	})
}

func TestAChangeThatCantBeDrawnSharpIsShownAnyway(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch()
		w.change("a", "A")
		time.Sleep(time.Second)
		w.shown = nil
		w.fails = errors.New("no")
		w.change("b", "B")
		time.Sleep(time.Second)
		w.expect(t, "a failure", "b")
	})
}

func TestAPaneOutOfSightIsLeftAlone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch()
		w.change("a", "A")
		w.stop()
		time.Sleep(time.Second)
		w.expect(t, "stopped", "a")
		w.again()
		time.Sleep(time.Second)
		w.expect(t, "back in sight", "A")
	})
}
