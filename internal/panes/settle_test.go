package panes

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// watched is a settler whose pictures are words. Sharp ones are in capitals.
type watched struct {
	*settler

	mu    sync.Mutex // The settler works on its own time, so everything below is shared with it.
	page  string     // What the page would be drawn as, sharp.
	fails error
	shown []string
	took  int
}

func watch() *watched {
	w := &watched{}
	w.settler = &settler{
		show: func(picture []byte) {
			w.mu.Lock()
			defer w.mu.Unlock()
			w.shown = append(w.shown, string(picture))
		},
		still: func(context.Context) ([]byte, error) {
			w.mu.Lock()
			w.took++
			page, fails := w.page, w.fails
			w.mu.Unlock()
			time.Sleep(50 * time.Millisecond) // About what the browser takes.
			return []byte(page), fails
		},
	}
	return w
}

// becomes changes the page without the browser streaming it.
func (w *watched) becomes(sharp string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.page = sharp
}

func (w *watched) change(stream, sharp string) {
	w.becomes(sharp)
	w.stream([]byte(stream), 0)
}

func (w *watched) forget() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.shown = nil
}

func (w *watched) expectTaken(t *testing.T, want int) {
	t.Helper()
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.took != want {
		t.Errorf("%d sharp pictures were taken, want %d", w.took, want)
	}
}

func (w *watched) expect(t *testing.T, what string, want ...string) {
	t.Helper()
	synctest.Wait()
	w.mu.Lock()
	defer w.mu.Unlock()
	if !slices.Equal(w.shown, want) {
		t.Errorf("%s: showed %q, want %q", what, w.shown, want)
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
		// One to show, one to check, and no more for as long as nothing changes.
		time.Sleep(time.Minute)
		w.expect(t, "still still")
		w.expectTaken(t, 2)
	})
}

func TestTheStreamRepeatingItselfIsNoChange(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch()
		w.change("a", "A")
		time.Sleep(2 * time.Second)
		w.expect(t, "still", "a", "A")
		w.change("a", "A")
		time.Sleep(2 * time.Second)
		w.expect(t, "the same again")
		w.expectTaken(t, 2)
	})
}

func TestASmallChangeToASharpPaneStaysSharp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch()
		w.change("a", "A")
		time.Sleep(time.Second)
		w.forget()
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
		w.forget()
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
		w.forget()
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
		w.touch()
		w.change("b", "B")
		time.Sleep(time.Second)
		w.expect(t, "a press meanwhile", "a", "b", "B")
	})
}

func TestAChangeThatCantBeDrawnSharpIsShownAnyway(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch()
		w.change("a", "A")
		time.Sleep(time.Second)
		w.forget()
		w.mu.Lock()
		w.fails = errors.New("no")
		w.mu.Unlock()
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

func TestAChangeSwallowedByTheSharpPictureIsFound(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch()
		w.change("a", "A")
		time.Sleep(calm + 10*time.Millisecond) // The sharp picture of "a" is being taken.
		w.becomes("B")
		time.Sleep(2 * time.Second)
		w.expect(t, "a swallowed change", "a", "A", "B")
	})
}

func TestAPressThatPutsThePageBackIsShown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch()
		w.change("a", "A")
		time.Sleep(calm - 10*time.Millisecond)
		w.becomes("B") // Just before the sharp picture, which is the first to show it.
		time.Sleep(20 * time.Millisecond)
		w.touch()
		w.change("a", "A")
		time.Sleep(time.Second)
		w.mu.Lock()
		defer w.mu.Unlock()
		if got := w.shown[len(w.shown)-1]; got != "A" {
			t.Errorf("it is left showing %q: %q", got, w.shown)
		}
	})
}

func TestAPressIsSeenEvenIfTheBrowserStreamsNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch()
		w.change("a", "A")
		time.Sleep(time.Second)
		w.forget()
		w.touch()
		w.becomes("B")
		time.Sleep(time.Second)
		w.expect(t, "an unreported press", "B")
	})
}

func TestTheEchoOfASharpPictureIsNotShown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch()
		w.touch() // Even just after the pointer was used, as when a scroll ends.
		w.change("a", "A")
		time.Sleep(calm + 20*time.Millisecond) // The sharp picture is being taken.
		w.stream([]byte("a, drawn differently"), 0)
		time.Sleep(50 * time.Millisecond)
		w.stream([]byte("a"), 0)
		time.Sleep(time.Minute)
		w.expect(t, "an echo", "a", "A")
		w.expectTaken(t, 2)
	})
}

func TestARealChangeDuringTheEchoIsFoundSoon(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch()
		w.change("a", "A")
		time.Sleep(calm + 60*time.Millisecond) // The sharp picture has just been taken.
		w.change("b", "B")
		time.Sleep(400 * time.Millisecond)
		w.expect(t, "a change in the echo", "a", "A", "B")
	})
}

func TestAPressDuringTheEchoIsShownAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watch()
		w.change("a", "A")
		time.Sleep(calm + 60*time.Millisecond)
		w.touch()
		w.change("b", "B")
		w.expect(t, "a press in the echo", "a", "A", "b")
		time.Sleep(2 * time.Second)
		w.expect(t, "and once still", "B")
	})
}
