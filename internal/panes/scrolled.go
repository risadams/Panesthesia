package panes

// Scrolled is how far down its page a pane is, so that what the window lays over it can go along.
type Scrolled struct {
	Pane  int     `json:"pane"`
	X     float64 `json:"x"` // In the page's pixels.
	Y     float64 `json:"y"`
	Scale float64 `json:"scale"` // How many of the pane's pixels make one of the page's.
}

// FollowScrolling has the window be told how far each pane is scrolled, now and whenever that changes.
// Nothing is asked of the pages for it: every picture comes with it.
func (s *Service) FollowScrolling(on bool) {
	s.scrolling.Store(on)
	if !on {
		return
	}
	for _, page := range s.awake() {
		if last := page.told.scrolled.Load(); last != nil {
			s.say(func() { s.tell.Scrolled(*last) })
		}
	}
}

// scrolled notes how far down the page a picture is from.
func (s *Service) scrolled(p *page, now Scrolled) {
	if last := p.told.scrolled.Swap(&now); (last == nil || *last != now) && s.scrolling.Load() && !p.gone.Load() {
		s.say(func() { s.tell.Scrolled(now) })
	}
}
