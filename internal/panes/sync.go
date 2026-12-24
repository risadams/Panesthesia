package panes

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/risadams/panesthesia/internal/chromium"
)

// Note is what a pane has to say about following another.
type Note struct {
	Pane int `json:"pane"`
	// Why it didn't do what was done in the other pane: "missing" if the element isn't there,
	// "hidden" or "covered" if it is and can't be used, "crowded" if it is too near something else
	// for a finger, "frame" if it is in a frame of another
	// site, which can't be looked into, and "busy" if the other pane's page was too busy to say
	// what it was. "asking" is for a page that waits for an answer.
	//
	// Some have nothing to do with following: "download", "window" and "picker" for what a pane doesn't
	// do, and "undropped" if a sample was dropped where the page takes none. Empty once the pane follows
	// again.
	Problem string `json:"problem"`
	Name    string `json:"name"` // For "download", what the file would have been called.
}

// action is something done in one pane that the others are to repeat.
type action struct {
	leader *page
	event  Event
	target json.RawMessage // What it was done to, as page.js describes it. Null if it is in another site's frame,
	// and empty if the page never said.
	same bool // Whether that is what the last typing was done to.

	scroller int  // For a scroll, page.js's number for what was scrolled.
	finger   bool // Whether it was done with a finger, which is nowhere once it is lifted.
}

// following is what keeps the panes together (ADR 0004). What is done in one pane, the leader,
// waits here to be repeated in the others, in order, so that the leader never waits for them.
type following struct {
	mu      sync.Mutex
	apart   map[int]bool // The panes that are on their own.
	leader  int
	used    atomic.Int64    // The same, for whoever can't wait for mu.
	anew    bool            // Whether what has focus has to be described again.
	focused json.RawMessage // What had focus when it last was.
	waiting []action
	busy    bool
	notes   map[int]Note

	pointer *action     // The leader's pointer, when no button is held.
	again   *time.Timer // Finds the pointer's place again after a scroll.
}

// lead says that a pane is being used, and returns whether others follow it.
func (f *following) lead(id int) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.leader != id {
		f.leader, f.anew = id, true
		f.used.Store(int64(id))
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

// synced says whether a pane does what the others do.
func (f *following) synced(id int) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return !f.apart[id]
}

// leave forgets a pane that was removed.
func (f *following) leave(page *page) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.waiting = slices.DeleteFunc(f.waiting, func(next action) bool { return next.leader == page })
	if f.pointer != nil && f.pointer.leader == page {
		f.pointer = nil
	}
	if f.leader == page.id {
		f.leader, f.anew = 0, true
		f.used.Store(0)
	}
	delete(f.notes, page.id)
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
	all := s.ids()
	s.sync.mu.Lock()
	apart := map[int]bool{}
	for _, id := range all {
		if !slices.Contains(ids, id) {
			apart[id] = true
		}
	}
	s.sync.apart, s.sync.anew = apart, true
	s.sync.mu.Unlock()
	for id := range apart {
		s.note(id, "")
	}
}

func (s *Service) note(id int, problem string) { s.takeNote(Note{Pane: id, Problem: problem}) }

func (s *Service) takeNote(note Note) {
	s.sync.mu.Lock()
	changed := s.sync.notes[note.Pane] != note && (note.Problem != "" || s.sync.notes[note.Pane].Problem != "")
	if s.sync.notes == nil {
		s.sync.notes = map[int]Note{}
	}
	s.sync.notes[note.Pane] = note
	s.sync.mu.Unlock()
	if changed {
		s.tell.Followed(note)
	}
}

// unnote drops what is said about the pane that is used. What it says of itself stays until
// something else is begun in it.
func (s *Service) unnote(id int, begun bool) {
	s.sync.mu.Lock()
	now := s.sync.notes[id].Problem
	s.sync.mu.Unlock()
	if !slices.Contains([]string{"window", "download", "picker", "undropped"}, now) || begun {
		s.note(id, "")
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

// slip is how far a finger can move and still be tapping, in CSS pixels.
const slip = 15

// finger has the others do what a finger did, once it is known what that was. A finger that
// scrolls begins with a press, like one that taps, and would press something in every pane.
func (s *Service) finger(ctx context.Context, next action) {
	page := next.leader
	if !finger(next.event) {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, describing)
	defer cancel()
	switch next.event.Kind {
	case "press":
		var meant json.RawMessage
		if page.inWorld(ctx, "meantByTouch", &meant) == nil && string(meant) != "null" {
			next.target = meant
		}
		page.gesture = []action{next}
		return
	case "move":
		if len(page.gesture) > 0 {
			page.gesture = append(page.gesture[:1], next) // Where it went on the way doesn't matter.
		}
		return
	}
	gesture := page.gesture
	page.gesture = nil
	if len(gesture) == 0 {
		return
	}
	press := gesture[0]
	if math.Hypot(next.event.X-press.event.X, next.event.Y-press.event.Y) <= slip {
		next.target = press.target
		gesture = gesture[:1]
	} else {
		scrolled := true
		if next.leader.inWorld(ctx, "scrolledByTouch", &scrolled) != nil || scrolled {
			return // What it scrolled is followed instead.
		}
	}
	for _, each := range append(gesture, next) {
		each.finger = true
		s.follow(each)
	}
}

// point keeps track of where the leader's pointer is. f.mu is held.
func (f *following) point(next action) {
	switch next.event.Kind {
	case "press":
		f.pointer = nil
	case "move", "release":
		f.pointer = nil
		if next.event.Held == 0 && !next.finger {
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
		if f.pointer != nil && f.pointer.leader == leader && f.leader == leader.id && !f.apart[f.leader] {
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

		pages := s.awake()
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
				s.unnote(id, false)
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
	if page.where.crashed.Load() {
		return
	}
	switch event.Kind {
	case "move", "press", "release":
		if event.Kind == "release" && !page.pressed || apart && event.Kind != "release" {
			return
		}
		touch := page.told.touch.Load()
		if touch && !finger(event) || touch && event.Kind == "move" && !page.drags {
			return // Dragging a finger would scroll, unless what it is on is there to be dragged.
		}
		if event.Kind == "release" && page.held != nil {
			s.tap(ctx, page, next, apart)
			return
		}
		got := page.find(ctx, next)
		x, y, problem := got.X, got.Y, got.Problem
		if event.Kind == "press" {
			s.note(page.id, problem)
			if problem != "" {
				return
			}
			page.pressed, page.drags = true, got.Drags
			if touch && !got.Drags {
				page.held = &next
				return
			}
		}
		if event.Kind == "release" && touch && problem != "" {
			event.Kind, page.pressed = "cancel", false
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
		s.note(page.id, problem)
		if problem != "" {
			return
		}
		if event.Kind == "keydown" {
			page.keysDown[event.Code] = true
		}
	case "choose":
		if !apart {
			page.settler.touch()
			s.note(page.id, page.look(ctx, true, next.target, "choose", next.target, event.Text, false).Problem)
		}
		return
	case "keyup":
		if !page.keysDown[event.Code] {
			return
		}
		delete(page.keysDown, event.Code)
	case "scroll":
		if !apart {
			page.settler.touch()
			got := page.look(ctx, false, next.target, "scrollToPlace", next.target)
			s.note(page.id, got.Problem)
			if got.Sight != nil {
				page.moveSight(ctx, got.Sight)
			}
		}
		return
	default:
		return
	}
	if event.Kind == "move" && !page.pressed {
		// Someone may have begun to use this pane meanwhile, and then the pointer is theirs.
		page.pointing.Lock()
		defer page.pointing.Unlock()
		if s.sync.leads(page.id) {
			return
		}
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

// tap has a finger do a press and its release in one go. A finger taps where it was put down,
// and can't be moved from there without scrolling. If the page moved in between, it would tap
// whatever is there by then.
func (s *Service) tap(ctx context.Context, page *page, release action, apart bool) {
	press := *page.held
	page.held, page.pressed = nil, false
	if apart || !page.told.touch.Load() {
		return
	}
	same := page.find(ctx, release).Same
	at := page.find(ctx, press)
	s.note(page.id, at.Problem)
	if at.Problem != "" {
		return
	}
	page.settler.touch()
	press.event.X, press.event.Y = at.X, at.Y
	release.event.X, release.event.Y = at.X, at.Y
	if !same {
		release.event.Kind = "cancel" // It was let go of somewhere else, which presses nothing.
	}
	_ = s.do(ctx, page, press.event)
	_ = s.do(ctx, page, release.event)
}

type answer struct {
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	Problem string  `json:"problem"`
	Loading bool    `json:"loading"`

	// The part of the page that should be in sight, if the page couldn't see to that itself.
	Sight map[string]float64 `json:"sight"`

	Same  bool `json:"same"`  // Whether it is what was pressed last.
	Drags bool `json:"drags"` // Whether it is there to be dragged, as a slider is.
}

// moveSight moves what is in sight over a page that is larger than a phone's screen.
func (p *page) moveSight(ctx context.Context, sight map[string]float64) {
	p.worldMu.Lock()
	place := p.world
	p.worldMu.Unlock()
	var root struct {
		Result struct {
			ID string `json:"objectId"`
		} `json:"result"`
	}
	err := p.Call(ctx, "Runtime.evaluate", map[string]any{"expression": "document.documentElement", "uniqueContextId": place}, &root)
	if err != nil {
		return // The page has gone, and the next one will be scrolled in its turn.
	}
	_ = p.Call(ctx, "DOM.scrollIntoViewIfNeeded", map[string]any{"objectId": root.Result.ID, "rect": sight}, nil)
	_ = p.Send("Runtime.releaseObject", map[string]any{"objectId": root.Result.ID})
	var done bool
	_ = p.inWorld(ctx, "putHere", &done)
}

// find returns the point where the same can be done in this pane, or why it can't.
func (p *page) find(ctx context.Context, next action) answer {
	kind := next.event.Kind
	return p.look(ctx, kind != "move", next.target, "find", next.target, kind)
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
		if errors.Is(err, errStopped) {
			return answer{Problem: "asking"}
		}
		if errors.Is(err, errCrashed) {
			return answer{} // Its Place says so.
		}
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
