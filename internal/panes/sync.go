package panes

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/risadams/panesthesia/internal/chromium"
)

// Note is what a pane has to say about following another.
type Note struct {
	Pane int `json:"pane"`
	// Why it didn't do what was done in the other pane: "missing" if the element isn't there,
	// "hidden" or "covered" if it is and can't be used, "frame" if it is in a frame of another
	// site, which can't be looked into, and "busy" if the other pane's page was too busy to say
	// what it was. Empty once the pane follows again.
	Problem string `json:"problem"`
}

// action is something done in one pane that the others are to repeat.
type action struct {
	leader *page
	event  Event
	target json.RawMessage // What it was done to, as page.js describes it. Null if it is in another site's frame,
	// and empty if the page never said.
	same bool // Whether that is what the last typing was done to.

	scroller int // For a scroll, page.js's number for what was scrolled.
}

// following is what keeps the panes together (ADR 0004). What is done in one pane, the leader,
// waits here to be repeated in the others, in order, so that the leader never waits for them.
type following struct {
	mu      sync.Mutex
	apart   map[int]bool // The panes that are on their own.
	leader  int
	anew    bool            // Whether what has focus has to be described again.
	focused json.RawMessage // What had focus when it last was.
	waiting []action
	busy    bool
	notes   map[int]string

	pointer *action     // The leader's pointer, when no button is held.
	again   *time.Timer // Finds the pointer's place again after a scroll.
}

// lead says that a pane is being used, and returns whether others follow it.
func (f *following) lead(id int) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.leader != id {
		f.leader, f.anew = id, true
	}
	return !f.apart[id]
}

func (f *following) leads(id int) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.leader == id
}

// follows says whether the others do what happens in this pane.
func (f *following) follows(id int) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.leader == id && !f.apart[id]
}

func scroller(place json.RawMessage) int {
	var of struct {
		Number int `json:"number"`
	}
	_ = json.Unmarshal(place, &of)
	return of.Number
}

// replaces says whether there is no need for an earlier action once this one is known. Only
// where the pointer is now matters, and only how far something is scrolled now.
func (a action) replaces(earlier action) bool {
	return a.event.Kind == earlier.event.Kind && a.leader == earlier.leader && a.scroller == earlier.scroller
}

// Together says which panes do what is done in any one of them. The others are on their own.
func (s *Service) Together(ids []int) {
	s.sync.mu.Lock()
	apart := map[int]bool{}
	for _, pane := range reference {
		if !slices.Contains(ids, pane.ID) {
			apart[pane.ID] = true
		}
	}
	s.sync.apart, s.sync.anew = apart, true
	s.sync.mu.Unlock()
	for id := range apart {
		s.note(id, "")
	}
}

func (s *Service) note(id int, problem string) {
	s.sync.mu.Lock()
	changed := s.sync.notes[id] != problem
	if s.sync.notes == nil {
		s.sync.notes = map[int]string{}
	}
	s.sync.notes[id] = problem
	s.sync.mu.Unlock()
	if changed {
		s.tell.Followed(Note{id, problem})
	}
}

const (
	// describing is how long a page is given to say what an event is for. The event waits, which
	// costs little: a page too busy to answer is too busy to deal with the event as well.
	describing = 2 * time.Second
	// resting is how long after a scroll the pointer finds its place again.
	resting = 100 * time.Millisecond
	// repeating is how long one pane may take over one event. The others wait.
	repeating = 5 * time.Second
	// appearing is how long an element is given to turn up in a page that has loaded. Menus and
	// the like take a moment.
	appearing = 300 * time.Millisecond
)

// target describes what an event is about to be done to, and says whether it is what the last
// typing was done to.
func (s *Service) target(ctx context.Context, page *page, event Event) (target json.RawMessage, same bool) {
	ctx, cancel := context.WithTimeout(ctx, describing)
	defer cancel()
	var err error
	switch event.Kind {
	case "press", "release":
		s.sync.mu.Lock()
		s.sync.anew = true
		s.sync.mu.Unlock()
		err = page.inWorld(ctx, "describe", &target, event.X, event.Y)
	case "keydown", "text", "compose", "paste":
		s.sync.mu.Lock()
		anew := s.sync.anew
		s.sync.anew = false
		s.sync.mu.Unlock()
		err = page.inWorld(ctx, "describeFocus", &target, anew)
		if err != nil {
			target = nil
		}
		s.sync.mu.Lock()
		defer s.sync.mu.Unlock()
		if string(target) == `"same"` {
			return s.sync.focused, true
		}
		s.sync.focused = target
		if err != nil {
			s.sync.anew = true // The page may have remembered it all the same.
		}
	}
	if err != nil {
		return nil, false
	}
	return target, false
}

// follow has the other panes repeat something, once they have done what came before.
func (s *Service) follow(next action) {
	f := &s.sync
	f.mu.Lock()
	defer f.mu.Unlock()
	f.point(next)
	s.queue(next)
}

// queue puts an action in line, and sees that it is dealt with. s.sync.mu is held.
func (s *Service) queue(next action) {
	s.sync.add(next)
	if !s.sync.busy {
		s.sync.busy = true
		go s.repeatAll()
	}
}

// point keeps track of where the leader's pointer is. f.mu is held.
func (f *following) point(next action) {
	switch next.event.Kind {
	case "press":
		f.pointer = nil
	case "move", "release":
		f.pointer = nil
		if next.event.Held == 0 {
			f.pointer = &action{leader: next.leader, event: Event{Kind: "move", X: next.event.X, Y: next.event.Y, Keys: next.event.Keys}}
		}
	}
}

// pointAgain has the panes find what the pointer is on, a moment after they were scrolled. The
// page moved under it, in the leader too, and nobody moved it.
func (s *Service) pointAgain(leader *page) {
	f := &s.sync
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.again != nil {
		f.again.Stop()
	}
	f.again = time.AfterFunc(resting, func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		if f.pointer != nil && f.pointer.leader == leader && f.leader == leader.pane.ID && !f.apart[f.leader] {
			s.queue(*f.pointer)
		}
	})
}

// add puts an action in line. f.mu is held.
func (f *following) add(next action) {
	passing := func(a action) bool { return a.event.Kind == "move" || a.event.Kind == "scroll" }
	for i := len(f.waiting) - 1; i >= 0 && passing(next) && passing(f.waiting[i]); i-- {
		if next.replaces(f.waiting[i]) {
			f.waiting = slices.Delete(f.waiting, i, i+1)
			break
		}
	}
	f.waiting = append(f.waiting, next)
}

func (s *Service) repeatAll() {
	f := &s.sync
	for {
		f.mu.Lock()
		if len(f.waiting) == 0 {
			f.busy = false
			f.mu.Unlock()
			return
		}
		next := f.waiting[0]
		f.waiting = f.waiting[1:]
		apart := f.apart
		f.mu.Unlock()

		s.mu.Lock()
		pages := s.pages
		s.mu.Unlock()
		ctx, cancel := context.WithTimeout(context.Background(), repeating)
		if next.event.Kind == "move" {
			// This is described late, so that the pointer is never held up by it.
			if next.leader.inWorld(ctx, "describe", &next.target, next.event.X, next.event.Y) != nil {
				next.target = nil
			}
		}
		var all sync.WaitGroup
		for id, page := range pages {
			if page == next.leader {
				s.note(id, "")
			} else if !apart[id] || page.pressed || len(page.keysDown) > 0 {
				all.Go(func() { s.repeat(ctx, page, next, apart[id]) })
			}
		}
		all.Wait()
		cancel()
		if next.event.Kind == "scroll" {
			s.pointAgain(next.leader)
		}
	}
}

// outside is where the pointer goes when it is on nothing that a pane has.
const outside = -1

// repeat does in one pane what was done in another. A pane that was set apart meanwhile is only
// let go of.
func (s *Service) repeat(ctx context.Context, page *page, next action, apart bool) {
	event := next.event
	switch event.Kind {
	case "move", "press", "release":
		if event.Kind == "release" && !page.pressed || apart && event.Kind != "release" {
			return
		}
		x, y, problem := page.find(ctx, next)
		if event.Kind == "press" {
			s.note(page.pane.ID, problem)
			if problem != "" {
				return
			}
			page.pressed = true
		}
		if problem != "" {
			// It isn't on the same thing any more, so it is on nothing. A button that is let go
			// out here presses nothing.
			x, y = outside, outside
		}
		event.X, event.Y = x, y
		if event.Kind == "release" {
			page.pressed = false
		}
	case "keydown", "text", "compose", "paste":
		if apart {
			return
		}
		problem := page.focus(ctx, next)
		s.note(page.pane.ID, problem)
		if problem != "" {
			return
		}
		if event.Kind == "keydown" {
			page.keysDown[event.Code] = true
		}
	case "keyup":
		if !page.keysDown[event.Code] {
			return
		}
		delete(page.keysDown, event.Code)
	case "scroll":
		if !apart {
			page.settler.touch()
			s.note(page.pane.ID, page.look(ctx, false, next.target, "scrollToPlace", next.target).Problem)
		}
		return
	default:
		return
	}
	page.settler.touch()
	if event.Kind == "press" {
		// A pointer arrives before it presses, and a page may count on that.
		arrive := event
		arrive.Kind, arrive.Button, arrive.Held = "move", "", 0
		_ = s.do(ctx, page, arrive)
	}
	// There is nobody to tell. A pane whose page is gone shows that itself.
	_ = s.do(ctx, page, event)
}

type answer struct {
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	Problem string  `json:"problem"`
	Loading bool    `json:"loading"`
}

// find returns the point where the same can be done in this pane, or why it can't.
func (p *page) find(ctx context.Context, next action) (x, y float64, problem string) {
	// It may have been scrolled out of sight since the press, and a click needs both.
	reach := next.event.Kind == "press" || next.event.Kind == "release"
	got := p.look(ctx, reach, next.target, "find", next.target, reach)
	return got.X, got.Y, got.Problem
}

// focus gives focus to the same element, or says why it can't.
func (p *page) focus(ctx context.Context, next action) string {
	return p.look(ctx, true, next.target, "focus", next.target, next.same).Problem
}

// look asks page.js for an element, and if it matters, again for a while if it isn't there.
func (p *page) look(ctx context.Context, matters bool, target json.RawMessage, function string, arguments ...any) answer {
	switch string(target) {
	case "":
		return answer{Problem: "busy"}
	case "null":
		return answer{Problem: "frame"}
	}
	for start := time.Now(); ; {
		var got answer
		err := p.inWorld(ctx, function, &got, arguments...)
		// The browser refuses for a moment while one page takes the place of another.
		var refusal *chromium.Error
		if errors.Is(err, errNoWorld) || errors.As(err, &refusal) {
			got = answer{Problem: "missing", Loading: true}
		} else if err != nil {
			return answer{Problem: "missing"}
		}
		if got.Problem == "" || !matters || !got.Loading && time.Since(start) > appearing {
			return got
		}
		select {
		case <-ctx.Done():
			return got
		case <-time.After(30 * time.Millisecond):
		}
	}
}
