package panes

import (
	"context"
	"fmt"
	"math"
	"sync"
	"time"
)

// Keyboard is how much of a pane its keyboard covers.
type Keyboard struct {
	Pane   int  `json:"pane"`
	Height int  `json:"height"` // Zero once it is put away.
	Room   bool `json:"room"`   // Whether the page asked to be made less high for it, and is.
}

// keyboard is what has come up in a pane.
type keyboard struct {
	mu sync.Mutex
	up Keyboard
}

// keyboard returns how high one is on a screen like the pane's. A phone's takes two fifths of it held
// upright, and half of it on its side.
func (p Pane) keyboard() int {
	part := 0.4
	if p.Width > p.Height {
		part = 0.5
	}
	return int(math.Round(float64(p.Height) * part))
}

// insets are what the notch and the strip for swiping take from each edge, in the browser's terms. On its
// side a phone keeps as much free on both sides, so that the page is in the middle.
func (p Pane) insets() map[string]any {
	top, side, bottom := p.Notch, 0, p.Strip
	if p.Width > p.Height {
		top, side, bottom = 0, p.Notch, p.Strip*3/5
	}
	return map[string]any{
		"top": top, "topMax": top, "bottom": bottom, "bottomMax": bottom,
		"left": side, "leftMax": side, "right": side, "rightMax": side,
	}
}

// seen has a page be told what it sees of itself with that much covered. The browser can't be told, so what
// the page asks is answered in its place. With nothing covered the browser answers again.
func seen(covered int) string {
	return fmt.Sprintf(`(() => {
		const covered = %d
		if (covered) {
			const { get } = Object.getOwnPropertyDescriptor(VisualViewport.prototype, 'height')
			Object.defineProperty(visualViewport, 'height', { configurable: true, get: () => get.call(visualViewport) - covered / visualViewport.scale })
		} else if (!delete visualViewport.height) return
		visualViewport.dispatchEvent(new Event('resize'))
	})()`, covered)
}

// typing has the keyboard come up when a field was pressed, and go when it was left.
func (s *Service) typing(p *page, on bool) {
	ctx, cancel := context.WithTimeout(context.Background(), describing)
	defer cancel()
	p.mu.Lock()
	defer p.mu.Unlock()
	on = on && p.pane.Keys && !p.gone.Load()
	p.keyboard.mu.Lock()
	before := p.keyboard.up
	p.keyboard.mu.Unlock()
	if on == (before.Height > 0) {
		return
	}
	now := Keyboard{Pane: p.id}
	if on {
		now.Height = p.pane.keyboard()
	}
	if p.inWorld(ctx, "cover", &now.Room, now.Height) != nil {
		return
	}
	if !on {
		now.Room = false
	}
	if now.Room || before.Room {
		if p.sizeAbove(ctx, p.pane, now.Height) != nil {
			return
		}
		if p.streaming {
			p.settler.again()
		}
	}
	// The page can find out how much is covered only from here, so it is told what a phone would say.
	covers := now.Height
	if now.Room {
		covers = 0
	}
	_ = p.Call(ctx, "Runtime.evaluate", map[string]any{"expression": seen(covers)}, nil)
	if now.Height > 0 {
		time.Sleep(settling)
		var moved bool
		_ = p.inWorld(ctx, "uncover", &moved, covers)
	}
	s.raise(p, now)
}

// settling is how long a page has to make room before its field is brought back into sight.
const settling = 50 * time.Millisecond

func (s *Service) raise(p *page, now Keyboard) {
	p.keyboard.mu.Lock()
	p.keyboard.up = now
	p.keyboard.mu.Unlock()
	s.say(func() { s.tell.Raised(now) })
}

// lower puts the keyboard of a page that has gone away. The page that came was never told of it.
func (s *Service) lower(p *page) {
	p.keyboard.mu.Lock()
	up := p.keyboard.up
	p.keyboard.mu.Unlock()
	if up.Height == 0 {
		return
	}
	s.raise(p, Keyboard{Pane: p.id})
	if up.Room {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), describing)
			defer cancel()
			p.mu.Lock()
			defer p.mu.Unlock()
			_ = p.size(ctx, p.pane)
			if p.streaming {
				p.settler.again()
			}
		}()
	}
}

// leave leaves the field that is typed in, if a keyboard is up for it. The keyboard goes once the page says so.
func (p *page) leave(ctx context.Context) {
	p.keyboard.mu.Lock()
	up := p.keyboard.up.Height > 0
	p.keyboard.mu.Unlock()
	if up {
		var left bool
		_ = p.inWorld(ctx, "leave", &left)
	}
}

// PutAway puts a pane's keyboard away, as its own key for that does. The field is left.
func (s *Service) PutAway(ctx context.Context, id int) error {
	p, err := s.page(id)
	if err != nil {
		return err
	}
	var left bool
	return p.inWorld(ctx, "leave", &left)
}
