// Package windowplace remembers where the window was, and how large.
package windowplace

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Rect is a part of the desktop, in the window's own pixels.
type Rect struct{ X, Y, Width, Height int }

// Place is where a window is when it isn't maximised, and whether it is.
type Place struct {
	Rect
	Maximised bool
}

const (
	least = 200                    // A window smaller than this is no use to anyone.
	most  = 20_000                 // Nor is one larger than any desktop.
	grip  = 100                    // How much of it has to be on a screen, for it to be taken hold of.
	soon  = 300 * time.Millisecond // Dragging a window moves it many times a second.
)

// Read returns the place that was kept, or false if there is none that makes sense.
func Read(path string) (Place, bool) {
	written, err := os.ReadFile(path)
	if err != nil {
		return Place{}, false
	}
	var was Place
	if json.Unmarshal(written, &was) != nil {
		return Place{}, false
	}
	far := func(at int) bool { return at < -100_000 || at > 100_000 }
	if min(was.Width, was.Height) < least || max(was.Width, was.Height) > most || far(was.X) || far(was.Y) {
		return Place{}, false
	}
	return was, true
}

// Reachable returns whether the top of a window is on one of the screens, where it can be dragged.
// One that was there last time may have been unplugged since.
func Reachable(window Rect, screens []Rect) bool {
	for _, screen := range screens {
		across := min(window.X+window.Width, screen.X+screen.Width) - max(window.X, screen.X)
		// A window that is maximised or put against the top can begin a little above its screen.
		if across >= grip && window.Y >= screen.Y-20 && window.Y <= screen.Y+screen.Height-grip/2 {
			return true
		}
	}
	return false
}

// Middle returns a part of the size given in the middle of a screen, or all of the screen if that is
// smaller.
func Middle(screen Rect, width, height int) Rect {
	width, height = min(width, screen.Width), min(height, screen.Height)
	return Rect{screen.X + (screen.Width-width)/2, screen.Y + (screen.Height-height)/2, width, height}
}

// Keeper writes the place of a window down whenever it has come to rest.
type Keeper struct {
	path string
	look func() (now Place, ok bool)

	mu    sync.Mutex
	last  Place
	timer *time.Timer
}

// NewKeeper returns one that begins with a place, and asks look for the next. It returns false if
// the window has none to speak of, such as while it is minimised. The Rect of a window that is
// maximised isn't used.
func NewKeeper(path string, last Place, look func() (Place, bool)) *Keeper {
	return &Keeper{path: path, last: last, look: look}
}

// Moved is to be called whenever the window has moved, or is another size. It returns at once.
func (k *Keeper) Moved() {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.timer != nil {
		k.timer.Stop()
	}
	k.timer = time.AfterFunc(soon, k.keep)
}

func (k *Keeper) keep() {
	now, ok := k.look()
	if !ok {
		return
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if now.Maximised {
		now.Rect = k.last.Rect // Where it goes when it no longer is.
	}
	if now == k.last {
		return
	}
	k.last = now
	text, err := json.Marshal(now)
	if err == nil {
		err = os.MkdirAll(filepath.Dir(k.path), 0o700)
	}
	if err == nil {
		err = os.WriteFile(k.path+".new", text, 0o600)
	}
	if err == nil {
		err = os.Rename(k.path+".new", k.path)
	}
	if err != nil {
		log.Printf("keeping the window's place for the next launch: %v", err)
	}
}
