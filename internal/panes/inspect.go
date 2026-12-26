package panes

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"sync"
	"sync/atomic"
	"time"
)

// Element is something in a page, and what it is in every pane that is awake.
type Element struct {
	Name   string   `json:"name"`   // Its tag, with its id or its classes.
	Path   []string `json:"path"`   // What it is in, from the outside.
	Shapes []Shape  `json:"shapes"` // In the order of the panes.
}

// Shape is what an element is in one pane.
type Shape struct {
	Pane int `json:"pane"`
	// Why the pane has nothing to show, if it hasn't: "missing", "hidden", "frame", "busy",
	// "crashed" or "asking".
	Problem string     `json:"problem"`
	Box     Box        `json:"box"`    // Where it is, in the pane's pixels.
	Margin  [4]float64 `json:"margin"` // Top, right, bottom and left, in the page's, as are the next two.
	Border  [4]float64 `json:"border"`
	Padding [4]float64 `json:"padding"`
	Scale   float64    `json:"scale"`  // How many of the pane's pixels make one of the page's.
	Styles  []Style    `json:"styles"` // What its CSS comes to.
}

// Box is a part of a pane.
type Box struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// Style is a CSS property and its value.
type Style struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// picked is the element that is being inspected.
type picked struct {
	mu     sync.Mutex
	wanted json.RawMessage // How a pane finds it. Nil if nothing is picked.
	turn   int             // Counts up with each one, so that what is late for the last is known for it.
}

// shaping is what a pane last said of it.
type shaping struct {
	due  atomic.Bool
	mu   sync.Mutex
	turn int
	last Shape
}

// lively is how often the window is told that what is picked has moved.
const lively = 60 * time.Millisecond

func (s *Service) picking() (json.RawMessage, int) {
	s.picked.mu.Lock()
	defer s.picked.mu.Unlock()
	return s.picked.wanted, s.picked.turn
}

// Point returns what is at a point of a pane, in the pane's pixels, and the same element in the
// others. If it is picked, the window goes on being told where it is and what it looks like, and
// the panes where it is out of sight scroll to it.
func (s *Service) Point(ctx context.Context, id int, x, y float64, pick bool) (Element, error) {
	leader, err := s.page(id)
	if err != nil {
		return Element{}, err
	}
	shrunk := leader.told.shrunk()
	return s.point(ctx, leader, pick, "pointAt", x/shrunk, y/shrunk, pick)
}

// point has a function of page.js say what is meant in one pane, and finds it in the others.
func (s *Service) point(ctx context.Context, leader *page, pick bool, function string, given ...any) (Element, error) {
	id := leader.id
	ctx, cancel := context.WithTimeout(ctx, describing)
	defer cancel()
	var hit struct {
		Element
		Problem string          `json:"problem"`
		Wanted  json.RawMessage `json:"wanted"`
		Shape   Shape           `json:"shape"`
	}
	if err := leader.inWorld(ctx, function, &hit, given...); err != nil {
		hit.Problem = trouble(err)
	}
	found := hit.Element
	if hit.Problem != "" {
		found.Shapes = []Shape{{Pane: id, Problem: hit.Problem}}
		return found, nil
	}
	turn := 0
	if pick {
		s.letGo()
		s.picked.mu.Lock()
		s.picked.turn++
		s.picked.wanted, turn = hit.Wanted, s.picked.turn
		s.picked.mu.Unlock()
	}
	hit.Shape.Pane = id
	shapes := map[int]Shape{id: hit.Shape}
	var all sync.WaitGroup
	var mu sync.Mutex
	for other, page := range s.awake() {
		if other == id {
			continue
		}
		all.Go(func() {
			shape := page.shape(ctx, hit.Wanted, pick, pick)
			mu.Lock()
			shapes[other] = shape
			mu.Unlock()
		})
	}
	all.Wait()
	for _, other := range s.ids() {
		if shape, there := shapes[other]; there {
			found.Shapes = append(found.Shapes, shape)
			if page, err := s.page(other); pick && err == nil {
				page.shaping.is(turn, shape)
			}
		}
	}
	return found, nil
}

// Unpick ends it.
func (s *Service) Unpick() {
	s.letGo()
	s.picked.mu.Lock()
	defer s.picked.mu.Unlock()
	s.picked.wanted = nil
	s.picked.turn++
}

// shape finds the element described in a pane, and says what it is there.
func (p *page) shape(ctx context.Context, wanted json.RawMessage, pick, anew bool) Shape {
	var shape Shape
	if err := p.inWorld(ctx, "shapeOf", &shape, wanted, pick, anew); err != nil {
		shape = Shape{Problem: trouble(err)}
	}
	shape.Pane = p.id
	return shape
}

// trouble says in a word why a page didn't answer.
func trouble(err error) string {
	switch {
	case errors.Is(err, errCrashed):
		return "crashed"
	case errors.Is(err, errStopped):
		return "asking"
	case errors.Is(err, errNoWorld):
		return "missing"
	}
	return "busy"
}

// is notes what a pane says, and reports whether that is news.
func (h *shaping) is(turn int, shape Shape) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if turn < h.turn || turn == h.turn && reflect.DeepEqual(shape, h.last) {
		return false
	}
	h.turn, h.last = turn, shape
	return true
}

// reshape looks at what is picked again, because the pane looks different. It returns at once.
func (s *Service) reshape(p *page) {
	if wanted, _ := s.picking(); wanted == nil || p.shaping.due.Swap(true) {
		return
	}
	time.AfterFunc(lively, func() {
		p.shaping.due.Store(false)
		wanted, turn := s.picking()
		if wanted == nil || p.gone.Load() || p.asleep.Load() {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), describing)
		defer cancel()
		shape := p.shape(ctx, wanted, true, false)
		if shape.Problem == "busy" {
			return // It says so soon enough.
		}
		if _, now := s.picking(); now == turn && p.shaping.is(turn, shape) {
			s.say(func() { s.tell.Shaped(shape) })
		}
	})
}
