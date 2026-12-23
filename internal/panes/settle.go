package panes

import (
	"bytes"
	"context"
	"sync"
	"time"
)

const (
	// calm is how long a pane has to go without changing before it is drawn sharp.
	calm = 150 * time.Millisecond
	// attention is how long after the pointer was used a change is shown the moment it comes.
	attention = time.Second
)

// settler decides what is shown of one pane. While the pane changes, that is the browser's
// stream, which is quick and a little soft. Once it is still, it is one sharp picture, drawn for
// the screen's own pixels.
//
// Two things would spoil the sharp picture if they were let through:
//
//   - Taking it can make the browser send the stream's last picture again. One with the same
//     bytes as the last is no change, and is ignored.
//   - A caret or a clock changes a little now and then, and showing each change from the stream
//     would make the text flicker between soft and sharp. So a single change to a sharp pane
//     waits for its own sharp picture. A second one soon after means that the pane is moving,
//     and is shown. So is any change that follows the pointer, which has to feel immediate.
type settler struct {
	show func(picture []byte)
	// still takes the sharp picture. It returns nothing if there is none to take.
	still func(ctx context.Context) ([]byte, error)

	mu       sync.Mutex
	timer    *time.Timer
	round    int // Goes up with every change, so that a sharp picture of an older one is dropped.
	streamed []byte
	sharp    []byte // The sharp picture being shown, if one is.
	held     bool   // Whether a change is waiting for its sharp picture.
	touched  time.Time
}

// stream takes the next picture of the browser's stream.
func (s *settler) stream(picture []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if bytes.Equal(picture, s.streamed) {
		return
	}
	s.streamed = picture
	if s.sharp != nil && !s.held && time.Since(s.touched) > attention {
		s.held = true
	} else {
		s.sharp, s.held = nil, false
		s.show(picture)
	}
	s.wait()
}

// touch says that the pointer has been used.
func (s *settler) touch() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.touched = time.Now()
}

// again asks for a new sharp picture, when the size it is shown at has changed.
func (s *settler) again() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sharp, s.held, s.streamed = nil, false, nil
	s.wait()
}

// stop ends it, until the next picture arrives.
func (s *settler) stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.round++
	if s.timer != nil {
		s.timer.Stop()
	}
}

// wait starts the wait for calm again. s.mu is held.
func (s *settler) wait() {
	s.round++
	round := s.round
	if s.timer != nil {
		s.timer.Stop()
	}
	s.timer = time.AfterFunc(calm, func() { s.settle(round) })
}

func (s *settler) settle(round int) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	picture, err := s.still(ctx)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.round != round {
		return // It changed meanwhile, and will settle again.
	}
	s.held = false
	if err != nil || picture == nil {
		// The change that was waiting is better shown soft than not at all.
		if s.sharp != nil {
			s.sharp = nil
			s.show(s.streamed)
		}
		return
	}
	if !bytes.Equal(picture, s.sharp) {
		s.sharp = picture
		s.show(picture)
	}
}
