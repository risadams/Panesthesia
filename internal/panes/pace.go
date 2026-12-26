package panes

import (
	"sync"
	"time"
)

// How long a pane rests between two pictures while its page moves. The browser would send a hundred a
// second of each, and with six panes making and showing them takes most of what the app uses.
const (
	paceUsed     = 16 * time.Millisecond  // Of the pane that is used,
	paceFollowed = 33 * time.Millisecond  // of one that follows it just now,
	paceIdle     = 100 * time.Millisecond // and of any other, or of them all while another window is used.
)

// pacer holds back the word that a picture has arrived. The browser sends two without it, and then waits.
type pacer struct {
	mu      sync.Mutex
	last    time.Time
	rest    time.Duration
	timer   *time.Timer
	waiting []func()
}

// after calls got once the pane has rested since the last time, and says whether that isn't yet.
func (p *pacer) after(rest time.Duration, got func()) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.rest = rest
	left := rest - time.Since(p.last)
	if len(p.waiting) == 0 && left <= 0 {
		p.last = time.Now()
		got()
		return false
	}
	p.waiting = append(p.waiting, got)
	if p.timer == nil {
		p.timer = time.AfterFunc(left, p.next)
	}
	return true
}

func (p *pacer) next() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.timer = nil
	if len(p.waiting) == 0 {
		return
	}
	got := p.waiting[0]
	p.waiting = p.waiting[1:]
	p.last = time.Now()
	got()
	if len(p.waiting) > 0 {
		p.timer = time.AfterFunc(p.rest, p.next)
	}
}

// rouse ends the rest, because something is done in the pane, and what comes of it should show at once.
func (p *pacer) rouse() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.timer != nil {
		p.timer.Stop()
		p.timer = nil
	}
	for _, got := range p.waiting {
		got()
	}
	p.waiting = nil
	p.last = time.Time{}
}

// pace says how long a pane rests. It is called for every picture, so it waits for nothing.
func (s *Service) pace(p *page) time.Duration {
	used := int(s.sync.used.Load())
	switch {
	case p.tool != nil:
		return 0
	case p.watcher.Load() != nil: // What flashes is only seen in enough pictures.
		return paceUsed
	case p.recorded.Load() != nil && p.id != used:
		return paceFollowed
	case s.behind.Load() && p.recorded.Load() == nil:
		return paceIdle
	case p.id == used:
		return paceUsed
	case p.settler.touchedLately():
		return paceFollowed
	case used == 0: // Nobody has used one yet, and someone may be looking at them all.
		return paceFollowed
	}
	return paceIdle
}

// InFront says whether the app's window is the one that is used. While it isn't, the panes take less.
func (s *Service) InFront(is bool) {
	s.behind.Store(!is)
}
