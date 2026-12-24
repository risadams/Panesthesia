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
	// echo is how long after a sharp picture the stream may still be sending what taking it
	// caused.
	echo = 100 * time.Millisecond
	// recheck is how long after a sharp picture another is taken, to see whether it still holds.
	recheck = time.Second
	// attention is how long after the pointer was used a change is shown the moment it comes.
	attention = time.Second
)

// settler decides what is shown of one pane. While the pane changes, that is the browser's
// stream, which is quick and a little soft. Once it is still, it is one sharp picture, drawn for
// the screen's own pixels.
//
// Taking the sharp picture disturbs the stream, in two ways that have to be put right:
//
//   - It echoes. The stream sends a picture or two that show nothing new: often one drawn a
//     little differently, and then the one from before. Shown, they would flicker, and each would
//     bring another sharp picture. So what arrives while one is taken, or just after, is kept
//     back, and only counts if the last of it differs from what came before.
//   - It hides. A change that happens meanwhile may never be streamed. So a sharp picture always
//     follows the pointer, and each new one is checked a little later for what the page did by
//     itself. (Starting the stream afresh would tell sooner, but it holds up every other pane.)
//
// A caret or a clock changes a little now and then, and showing each change from the stream
// would make the text flicker between soft and sharp. So a single change to a sharp pane waits
// for its own sharp picture. A second one soon after means that the pane is moving, and is
// shown. So is any change that follows the pointer, which has to feel immediate.
type settler struct {
	show func(picture []byte)
	// still takes the sharp picture. It returns nothing if there is none to take.
	still func(ctx context.Context) ([]byte, error)
	// rested is called each time the pane has come to rest. It may take a while.
	rested func()
	// roused is called each time that the pointer has been used.
	roused func()

	taking sync.Mutex // Held while a sharp picture is taken, so there is one at a time.

	mu       sync.Mutex
	timer    *time.Timer
	round    int // Goes up with every change, so that a sharp picture of an older one is dropped.
	streamed []byte
	sharp    []byte // The sharp picture being shown, if one is.
	held     bool   // Whether a change is waiting for its sharp picture.
	touched  time.Time

	taken   time.Time // When the last sharp picture was begun.
	echoing bool      // Whether what the stream sends may be caused by it.
	kept    []byte    // The last picture that came meanwhile.
}

// stream takes the next picture of the browser's stream. The one after it comes no sooner than rest.
func (s *settler) stream(picture []byte, rest time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	untouched := s.touched.Before(s.taken)
	if s.echoing && untouched {
		s.kept = picture
		return
	}
	// The same bytes again are no change. But if the pointer has been used since the sharp
	// picture, the page may have changed, unseen, and changed back.
	if bytes.Equal(picture, s.streamed) && (s.sharp == nil || untouched) {
		return
	}
	s.streamed = picture
	if s.sharp != nil && !s.held && time.Since(s.touched) > attention {
		s.held = true
	} else {
		s.sharp, s.held = nil, false
		s.show(picture)
	}
	s.settleIn(calm + rest)
}

func (s *settler) touchedLately() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return time.Since(s.touched) < attention
}

// touch says that the pointer has been used. A sharp picture always follows, whether or not the
// stream reports a change.
func (s *settler) touch() {
	if s.roused != nil {
		s.roused()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.touched = time.Now()
	if s.streamed != nil {
		s.settleIn(calm)
	}
}

// again asks for a new sharp picture, when the size it is shown at has changed.
func (s *settler) again() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sharp, s.held = nil, false
	s.settleIn(calm)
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

// settleIn waits before the next sharp picture, in place of any wait before. s.mu is held.
func (s *settler) settleIn(wait time.Duration) {
	s.round++
	round := s.round
	if s.timer != nil {
		s.timer.Stop()
	}
	s.timer = time.AfterFunc(wait, func() { s.settle(round) })
}

func (s *settler) settle(round int) {
	s.taking.Lock()
	defer s.taking.Unlock()
	if !s.begin(round) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	picture, err := s.still(ctx)
	fresh := s.finish(round, picture, err)
	if fresh && s.rested != nil {
		s.rested()
	}
	time.Sleep(echo)
	s.listen(round, fresh)
}

func (s *settler) begin(round int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.round != round {
		return false
	}
	s.taken, s.echoing, s.kept = time.Now(), true, nil
	return true
}

// finish shows the sharp picture, and says whether it is a new one.
func (s *settler) finish(round int, picture []byte, err error) bool {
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
		return false
	}
	if bytes.Equal(picture, s.sharp) {
		return false
	}
	s.sharp = picture
	s.show(picture)
	return true
}

// listen ends the echo, and looks again if there was more to it, or if the picture was new.
func (s *settler) listen(round int, fresh bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.echoing = false
	changed := s.kept != nil && !bytes.Equal(s.kept, s.streamed)
	if changed {
		s.streamed = s.kept
	}
	switch {
	case s.round != round: // It is going to settle again anyway.
	case changed:
		s.settleIn(calm)
	case fresh:
		s.settleIn(recheck)
	}
}
