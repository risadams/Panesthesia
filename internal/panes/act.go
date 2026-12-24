package panes

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"time"
)

// Handled is what was pressed or typed in. All of it is the page's words.
type Handled struct {
	Name  string `json:"name"`  // Its tag and id, or its first class.
	Words string `json:"words"` // What it says.
	// "secret" for a password, "chosen" for a field that takes one of several things, and
	// "text" for any other that is typed in.
	Kind string `json:"kind"`

	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	Problem string  `json:"problem"`
	Option  string  `json:"option"` // What to choose, as an Event has it.
}

var unhandled = map[string]error{
	"selector":  errSelector,
	"missing":   errMissing,
	"elsewhere": errors.New("the page has gone to another site meanwhile"),
	"disabled":  errors.New("it is turned off, so it can't be used"),
	"covered":   errors.New("something else covers it"),
	"away":      errors.New("it can't be brought into sight"),
	"crowded":   errors.New("something else is so near that a finger would press that"),
	"choose":    errors.New("that is a drop-down or a picker. Say what to choose in it with \"type\""),
	"files":     errors.New("only the user can choose files"),
	"typing":    errors.New("nothing can be typed in it"),
	"option":    errors.New("it has no such option"),
	"value":     errors.New("it doesn't take that. A date is written 2026-12-24, a time 18:30 and a colour #cc0066"),
}

// mostTyped is how many letters can be typed at once.
const mostTyped = 10_000

// handle finds what a selector does in a pane that is on the site given, and gets it ready.
func (s *Service) handle(ctx context.Context, id int, site, selector, how, text string) (*page, Handled, error) {
	page, err := s.page(id)
	if err != nil {
		return nil, Handled{}, err
	}
	if page.where.crashed.Load() {
		return nil, Handled{}, errors.New("the page has crashed")
	}
	s.sync.lead(id) // Before it scrolls to what is meant, or the others wouldn't go along.
	var got Handled
	if err := page.inWorld(ctx, "handle", &got, site, selector, how, text); err != nil {
		return nil, Handled{}, err
	}
	if got.Problem != "" {
		if why := unhandled[got.Problem]; why != nil {
			return nil, got, why
		}
		return nil, got, errors.New("it can't be used")
	}
	return page, got, nil
}

// Press presses the first thing that a selector finds, as someone with a mouse or a finger does. The
// panes that follow do the same. The page has to be on the site given still.
//
//wails:ignore
func (s *Service) Press(ctx context.Context, id int, site, selector string) (Handled, error) {
	page, got, err := s.handle(ctx, id, site, selector, "press", "")
	if err != nil {
		return got, err
	}
	shrunk := page.told.shrunk()
	press := Event{Kind: "press", X: got.X * shrunk, Y: got.Y * shrunk, Button: "left", Held: 1, Clicks: 1}
	arrive, release := press, press
	arrive.Kind, arrive.Button, arrive.Held, arrive.Clicks = "move", "", 0, 0
	release.Kind, release.Held = "release", 0
	return got, s.Input(ctx, id, []Event{arrive, press, release})
}

// Type puts text in the first field that a selector finds, in place of what is in it, and presses Enter
// after it if that is wanted. In a drop-down or a picker it chooses. Panes that follow do the same.
//
//wails:ignore
func (s *Service) Type(ctx context.Context, id int, site, selector, text string, enter bool) (Handled, error) {
	if len([]rune(text)) > mostTyped {
		return Handled{}, fmt.Errorf("that is more than %d letters", mostTyped)
	}
	_, got, err := s.handle(ctx, id, site, selector, "type", text)
	if err != nil {
		return got, err
	}
	key := func(name, code string, number, keys int, types string) []Event {
		down := Event{Kind: "keydown", Key: name, Code: code, KeyCode: number, Keys: keys, Text: types}
		up := down
		up.Kind, up.Text = "keyup", ""
		return []Event{down, up}
	}
	var events []Event
	if got.Kind == "chosen" {
		events = []Event{{Kind: "choose", Text: got.Option}}
	} else {
		// Everything in it first, which the panes that follow do in theirs.
		command := control
		if runtime.GOOS == "darwin" {
			command = meta
		}
		events = append(events, key("a", "KeyA", 'A', command, "")...)
		if text == "" {
			events = append(events, key("Delete", "Delete", 46, 0, "")...)
		} else {
			events = append(events, Event{Kind: "text", Text: text})
		}
	}
	if enter {
		events = append(events, key("Enter", "Enter", 13, 0, "\r")...)
	}
	return got, s.Input(ctx, id, events)
}

// Scroll brings the first thing that a selector finds into sight, or scrolls the page "down" or "up" by
// what fits in the pane, or to its "top" or "bottom". The panes that follow go with it.
//
//wails:ignore
func (s *Service) Scroll(ctx context.Context, id int, selector, where string) error {
	page, err := s.page(id)
	if err != nil {
		return err
	}
	s.sync.lead(id)
	var got struct {
		Problem string `json:"problem"`
	}
	if selector != "" {
		err = page.inWorld(ctx, "bring", &got, selector)
	} else {
		err = page.inWorld(ctx, "wind", &got, where)
	}
	if err != nil {
		return err
	}
	if got.Problem != "" {
		return unhandled[got.Problem]
	}
	var told bool
	return page.inWorld(ctx, "tellPlace", &told)
}

// With returns the panes that do what is done in one, and that one itself. Those that sleep do nothing.
//
//wails:ignore
func (s *Service) With(id int) []int {
	var all []int
	for other := range s.awake() {
		if other == id || s.sync.synced(id) && s.sync.synced(other) {
			all = append(all, other)
		}
	}
	slices.Sort(all)
	return all
}

// Quiet waits until the panes have repeated what was done in one of them, and have dealt with it, or
// until ctx is done. It returns those that couldn't do the same, and why, as a Note has it.
//
//wails:ignore
func (s *Service) Quiet(ctx context.Context) map[int]string {
	const reacting = 200 * time.Millisecond // What a page is given to begin to load another.
	for {
		s.sync.mu.Lock()
		busy := s.sync.busy
		s.sync.mu.Unlock()
		if !busy || ctx.Err() != nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	select {
	case <-ctx.Done():
	case <-time.After(reacting):
	}
	if !s.Asking() { // Until it is answered, the page doesn't load.
		s.Settle(ctx)
	}
	s.sync.mu.Lock()
	defer s.sync.mu.Unlock()
	apart := map[int]string{}
	for id, note := range s.sync.notes {
		if note.Problem != "" {
			apart[id] = note.Problem
		}
	}
	return apart
}

// Asking says whether a page waits for the user to answer something.
//
//wails:ignore
func (s *Service) Asking() bool {
	s.questions.mu.Lock()
	defer s.questions.mu.Unlock()
	return len(s.questions.open) > 0
}

// Rearranged tells the window which panes there are, when it wasn't the window that changed them.
//
//wails:ignore
func (s *Service) Rearranged() {
	s.mu.Lock()
	now := slices.Clone(s.panes)
	s.mu.Unlock()
	s.say(func() { s.tell.Arranged(now) })
}
