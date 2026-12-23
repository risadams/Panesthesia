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
// Taking the sharp picture disturbs the stream, in two ways that have to be put right:
//
//   - A change that happens meanwhile may never be streamed. So the stream is started afresh
//     afterwards, which always sends the page as it is now.
//   - The stream's last picture often comes again. One with the same bytes is no change, and is
//     ignored, unless the pointer has been used since: then the page may have changed, unseen,
//     and changed back.
//
// A caret or a clock changes a little now and then, and showing each change from the stream
// would make the text flicker between soft and sharp. So a single change to a sharp pane waits
// for its own sharp picture. A second one soon after means that the pane is moving, and is
// shown. So is any change that follows the pointer, which has to feel immediate.
type settler struct {
	show func(picture []byte)
	// still takes the sharp picture. It returns nothing if there is none to take.
	still func(ctx context.Context) ([]byte, error)
	// refresh starts the stream afresh.
	refresh func(ctx context.Context)

	mu       sync.Mutex
	timer    *time.Timer
	round    int // Goes up with every change, so that a sharp picture of an older one is dropped.
	streamed []byte
	sharp    []byte // The sharp picture being shown, if one is.
	held     bool   // Whether a change is waiting for its sharp picture.
	touched  time.Time
	taken    time.Time // When the sharp picture was last begun.
}

// stream takes the next picture of the browser's stream.
func (s *settler) stream(picture []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if bytes.Equal(picture, s.streamed) && (s.sharp == nil || s.touched.Before(s.taken)) {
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

// touch says that the pointer has been used. A sharp picture always follows, whether or not the
// stream reports a change, because the browser doesn't stream every change there is.
func (s *settler) touch() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.touched = time.Now()
	if s.streamed != nil {
		s.wait()
	}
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
	s.mu.Lock()
	s.taken = time.Now()
	s.mu.Unlock()
	picture, err := s.still(ctx)
	if s.settled(round, picture, err) {
		s.refresh(ctx)
	}
}

// settled shows the sharp picture, and says whether it was still wanted.
func (s *settler) settled(round int, picture []byte, err error) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.round != round {
		return false // It changed meanwhile, and will settle again.
	}
	s.held = false
	if err != nil || picture == nil {
		// The change that was waiting is better shown soft than not at all.
		if s.sharp != nil {
			s.sharp = nil
			s.show(s.streamed)
		}
		return true
	}
	if !bytes.Equal(picture, s.sharp) {
		s.sharp = picture
		s.show(picture)
	}
	return true
}
