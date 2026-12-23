package panes

import (
	"context"
	"encoding/json"
)

// Ask is something that a browser would open outside the page, where no picture of a pane shows
// it. The window opens its own, and sends what was chosen as an Event of the kind "choose".
type Ask struct {
	Pane int `json:"pane"`
	// "select" for a drop-down, "suggestions" for those of a text field, or the type of a field that
	// has a picker, as in HTML: "date", "time", "datetime-local", "month", "week" or "color".
	// Empty when there is nothing to show any more.
	Kind string `json:"kind"`

	X      float64 `json:"x"` // Where the field is, in the pane's CSS pixels.
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`

	Value string `json:"value"` // What is in the field, and the limits it has.
	Min   string `json:"min"`
	Max   string `json:"max"`
	Step  string `json:"step"`

	Options  []Option `json:"options"`
	Selected int      `json:"selected"` // The option that is chosen, or -1.
}

// Option is one thing to choose. Its words are the page's.
type Option struct {
	Label    string `json:"label"`
	Group    string `json:"group"` // What it is listed under, or for a suggestion, what it means.
	Disabled bool   `json:"disabled"`
	Hidden   bool   `json:"hidden"`
}

// Tip is a tooltip.
type Tip struct {
	Pane int    `json:"pane"`
	Text string `json:"text"` // Empty if there is none.
}

// asked passes on what a pane asks for. Panes that follow open the same things, and only the one
// that is used matters.
func (s *Service) asked(p *page, ask Ask) {
	if !s.sync.leads(p.id) {
		return
	}
	ask.Pane = p.id
	s.say(func() { s.tell.Asked(ask) })
}

// say tells the window something, after what it was told before. It doesn't wait, because nothing
// is heard from the browser until the one who heard this returns.
func (s *Service) say(what func()) {
	s.sayMu.Lock()
	defer s.sayMu.Unlock()
	s.toSay = append(s.toSay, what)
	if len(s.toSay) > 1 {
		return
	}
	go func() {
		for {
			s.sayMu.Lock()
			next := s.toSay[0]
			s.sayMu.Unlock()
			next()
			s.sayMu.Lock()
			s.toSay = s.toSay[1:]
			done := len(s.toSay) == 0
			s.sayMu.Unlock()
			if done {
				return
			}
		}
	}()
}

// choose puts what was chosen in the field that a page asked about, and returns what that was.
func (s *Service) choose(ctx context.Context, page *page, text string) json.RawMessage {
	ctx, cancel := context.WithTimeout(ctx, describing)
	defer cancel()
	var target json.RawMessage
	if page.inWorld(ctx, "describeAsked", &target, text) != nil {
		return nil
	}
	var got answer
	_ = page.inWorld(ctx, "choose", &got, target, text, true) // If the field is gone, so is the page's need of it.
	return target
}
