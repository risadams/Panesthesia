package panes

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

// Marks is what is marked in a pane, where it is in sight.
type Marks struct {
	Pane  int    `json:"pane"`
	Boxes []Box  `json:"boxes"` // Of every element, if they are wanted.
	Marks []Mark `json:"marks"`
}

// Mark is one thing that is marked.
type Mark struct {
	Kind  string `json:"kind"`  // As Mark was told it.
	Label string `json:"label"` // How faint, how large, which heading, or which in turn.
	Bad   bool   `json:"bad"`
	Box   Box    `json:"box"` // In the pane's pixels.
}

// What can be marked: every element, text that is too faint, what is small for a finger, the order
// of Tab, headings, and what lies over the rest.
var markable = []string{"boxes", "faint", "small", "order", "headings", "stacked"}

// marked is what is to be marked in every pane.
type marked struct {
	mu    sync.Mutex
	kinds []string
	turn  int // Counts up, so that what is late is known for it.
}

// marking is what a pane last said of it.
type marking struct {
	due  atomic.Bool // Whether it is about to be looked at.
	anew atomic.Bool // Whether it has to be found again, and not only looked at.

	mu     sync.Mutex
	found  time.Time // When it was last found.
	turn   int
	last   Marks
	timing *time.Timer
}

// refound is how often what is marked is found again at most, in a page that never holds still.
const refound = 1500 * time.Millisecond

func (s *Service) marks() ([]string, int) {
	s.marked.mu.Lock()
	defer s.marked.mu.Unlock()
	return s.marked.kinds, s.marked.turn
}

// Mark has the window be told where some kinds of things are in every pane, and again whenever they
// move. Nothing is put into the pages for it. With no kinds it ends.
func (s *Service) Mark(kinds []string) error {
	for _, kind := range kinds {
		if !slices.Contains(markable, kind) {
			return fmt.Errorf("there is nothing called %q to mark", kind)
		}
	}
	s.marked.mu.Lock()
	s.marked.kinds = slices.Clone(kinds)
	s.marked.turn++
	s.marked.mu.Unlock()
	for _, page := range s.awake() {
		s.remark(page, false) // Other kinds are found by themselves.
	}
	return nil
}

// remark looks at what is marked again, because the pane looks different, or its page is another. It
// returns at once.
func (s *Service) remark(p *page, anew bool) {
	if kinds, _ := s.marks(); len(kinds) == 0 {
		return
	}
	m := &p.marking
	if anew {
		m.mu.Lock()
		defer m.mu.Unlock()
		wait := refound - time.Since(m.found)
		if wait > 0 {
			if m.timing == nil {
				m.timing = time.AfterFunc(wait, func() {
					m.mu.Lock()
					m.timing = nil
					m.mu.Unlock()
					s.remark(p, true)
				})
			}
			return
		}
		m.found = time.Now()
		m.anew.Store(true)
	}
	if m.due.Swap(true) {
		return
	}
	time.AfterFunc(lively, func() {
		m.due.Store(false)
		kinds, turn := s.marks()
		if len(kinds) == 0 || p.gone.Load() || p.asleep.Load() {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), patient)
		defer cancel()
		p.mu.Lock()
		touch := p.pane.Touch
		p.mu.Unlock()
		got := Marks{Boxes: []Box{}, Marks: []Mark{}}
		if err := p.inWorld(ctx, "marks", &got, kinds, touch, s.strict.Load(), m.anew.Swap(false)); err != nil && trouble(err) == "busy" {
			return // Its next picture has it be looked at again.
		}
		got.Pane = p.id
		if _, now := s.marks(); now == turn && m.is(turn, got) {
			s.say(func() { s.tell.Marked(got) })
		}
	})
}

// is notes what a pane says, and reports whether that is news.
func (m *marking) is(turn int, marks Marks) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if turn < m.turn || turn == m.turn && reflect.DeepEqual(marks, m.last) {
		return false
	}
	m.turn, m.last = turn, marks
	return true
}
