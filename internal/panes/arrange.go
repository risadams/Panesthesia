package panes

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"time"
)

// focus is the one pane that is shown, if only one is. The others sleep.
type focus struct {
	id            int // Zero if every pane is shown.
	width, height int // What it is stretched to. Zero if it keeps its own size.

	// Where it was, and where it was sent, when it was focused on. Anywhere else is somewhere that
	// the others have to go once they wake.
	before, from string
	reloaded     bool // Whether it was loaded again since.
}

// missed is what a pane has to do once it wakes, because the others did it meanwhile.
type missed struct {
	address string // Where to go, if anywhere.
	reload  bool
}

// stretched returns a pane at the size it is shown at now.
func (f focus) stretched(pane Pane) Pane {
	if f.id == pane.ID && f.width > 0 {
		pane.Width, pane.Height = f.width, f.height
	}
	return pane
}

// patient is how long the browser is given to add, remove, change or focus on a pane. Whoever wants
// to do the next one waits.
const patient = 10 * time.Second

var errNotRunning = errors.New("the browser isn't running")

// Add opens another pane where the others are, and returns it with its number. Its ID is ignored.
// While there is focus on one pane, the new one takes it.
func (s *Service) Add(ctx context.Context, pane Pane) (Pane, error) {
	return s.put(ctx, pane, math.MaxInt, "")
}

// Restore opens a pane again that was removed, with a number of its own, where it was among the others:
// `at` is how many come before it. It goes to the address given, or to where the others are if that is
// empty.
func (s *Service) Restore(ctx context.Context, pane Pane, at int, where string) (Pane, error) {
	if where != "" {
		full, err := address(where)
		if err != nil {
			return Pane{}, err
		}
		where = full
	}
	return s.put(ctx, pane, at, where)
}

// put does what Add and Restore say.
func (s *Service) put(ctx context.Context, pane Pane, at int, address string) (Pane, error) {
	if err := pane.check(); err != nil {
		return Pane{}, err
	}
	s.arranging.Lock()
	defer s.arranging.Unlock()
	ctx, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	s.mu.Lock()
	browser := s.browser
	s.last++ // A number is never used twice, so what is late for one pane can't reach another.
	pane.ID = s.last
	focused := s.focus
	s.mu.Unlock()
	if browser == nil {
		return Pane{}, errNotRunning
	}
	opened, err := s.open(ctx, browser, pane)
	if err != nil {
		return Pane{}, fmt.Errorf("opening a pane: %w", err)
	}
	if address == "" {
		address = pane.where(s.common())
	}
	s.styles.share(pane.ID, s.ids(), Site(address))
	s.mu.Lock()
	if s.browser != browser {
		s.mu.Unlock()
		return Pane{}, errNotRunning
	}
	// Whoever goes through the pages keeps the map they were given, so it is never changed.
	pages := maps.Clone(s.pages)
	pages[pane.ID] = opened
	s.pages = pages
	s.panes = slices.Insert(slices.Clone(s.panes), min(max(at, 0), len(s.panes)), pane)
	s.mu.Unlock()
	s.keep()
	if address != "" {
		if err := opened.Send("Page.navigate", map[string]any{"url": address}); err != nil {
			return Pane{}, err
		}
	}
	if focused.id != 0 {
		return pane, s.focusOn(ctx, pane.ID, focused.width, focused.height)
	}
	return pane, nil
}

// Remove closes a pane. If there was focus on it, the others wake.
func (s *Service) Remove(ctx context.Context, id int) error {
	s.arranging.Lock()
	defer s.arranging.Unlock()
	ctx, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	page, err := s.page(id)
	if err != nil {
		return nil // It is gone, as was asked.
	}
	s.mu.Lock()
	focused := s.focus.id == id
	s.mu.Unlock()
	if focused {
		if err := s.focusOn(ctx, 0, 0, 0); err != nil {
			return err
		}
	}
	page.gone.Store(true)
	if _, of := s.tools.now(); of == id {
		if err := s.CloseTools(ctx); err != nil {
			return err
		}
	}
	s.mu.Lock()
	pages := maps.Clone(s.pages)
	delete(pages, id)
	s.pages = pages
	s.panes = slices.DeleteFunc(slices.Clone(s.panes), func(pane Pane) bool { return pane.ID == id })
	s.mu.Unlock()
	s.keep()

	page.settler.stop()
	s.frames.drop(id)
	s.console.forget(id)
	s.logged()
	s.network.forget(id)
	s.fetching()
	s.sync.leave(page)
	s.withdraw(page, "alert", "confirm", "prompt", "leave", "sign-in", "files", "certificate")
	s.certificates.undoubted(page)
	return page.Close(ctx)
}

// Focus shows one pane and has the others sleep: they draw nothing, and their pages stop. It is
// stretched to the size given, in CSS pixels, or keeps its own if that is zero. With no pane at
// all, which is zero, the others wake, and go where the one went that they follow.
func (s *Service) Focus(ctx context.Context, id, width, height int) error {
	s.arranging.Lock()
	defer s.arranging.Unlock()
	ctx, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	return s.focusOn(ctx, id, width, height)
}

// focusOn does what Focus says. s.arranging is held.
func (s *Service) focusOn(ctx context.Context, id, width, height int) error {
	s.mu.Lock()
	pages, was := s.pages, s.focus
	s.mu.Unlock()
	next := pages[id]
	if id != 0 && next == nil {
		return fmt.Errorf("there is no pane %d", id)
	}
	if width <= 0 || height <= 0 || id == 0 {
		width, height = 0, 0
	} else {
		width, height = min(max(width, least), most), min(max(height, least), most)
	}

	now := was
	if id != was.id {
		s.leaveBehind(pages, was)
		now = focus{id: id}
		if next != nil {
			now.before = next.where.address()
			now.from = now.before
			if next.missed.address != "" {
				now.from = next.missed.address
			}
		}
	}
	now.width, now.height = width, height
	s.mu.Lock()
	now.reloaded = s.focus.reloaded && id == was.id
	s.focus = now
	panes := slices.Clone(s.panes)
	s.mu.Unlock()

	failures := make(chan error, len(panes))
	count := 0
	for _, pane := range panes {
		page := pages[pane.ID]
		if page == nil {
			continue
		}
		count++
		go func() {
			err := page.measure(ctx, now.stretched(pane)) // One that was stretched gets its own size back.
			if id == 0 || pane.ID == id {
				failures <- errors.Join(err, s.wake(ctx, page))
			} else {
				failures <- errors.Join(err, page.sleep(ctx))
			}
		}()
	}
	var failed error
	for range count {
		failed = errors.Join(failed, <-failures)
	}
	return failed
}

// leaveBehind notes for the panes that sleep what the one with focus did, if they follow it.
// s.arranging is held.
func (s *Service) leaveBehind(pages map[int]*page, was focus) {
	leader := pages[was.id]
	if leader == nil || !s.sync.synced(was.id) {
		return
	}
	now := leader.where.address()
	moved := now != "" && now != was.from && now != was.before
	s.mu.Lock()
	reloaded := s.focus.reloaded
	panes := map[int]Pane{}
	for _, pane := range s.panes {
		panes[pane.ID] = pane
	}
	s.mu.Unlock()
	for id, page := range pages {
		if !page.asleep.Load() || !s.sync.synced(id) {
			continue
		}
		if moved {
			page.missed.address = cmp.Or(panes[id].after(panes[was.id], now, page.where.address()), page.missed.address)
		}
		page.missed.reload = page.missed.reload || reloaded
	}
}

// sleep has a pane draw nothing, and stops its page: timers, animations and all.
func (p *page) sleep(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.asleep.Swap(true) {
		return nil
	}
	if err := p.halt(ctx); err != nil {
		return err
	}
	// One that is told it has focus is never frozen.
	if err := p.attend(ctx, false); err != nil {
		return err
	}
	return p.Call(ctx, "Page.setWebLifecycleState", map[string]any{"state": "frozen"}, nil)
}

// wake has a pane go on, and do what it missed. s.arranging is held.
func (s *Service) wake(ctx context.Context, p *page) error {
	if !p.asleep.Load() {
		return nil
	}
	if err := p.rouse(ctx); err != nil {
		return err
	}
	late := p.missed
	p.missed = missed{}
	switch {
	case late.address != "" && late.address != p.where.address():
		return p.Send("Page.navigate", map[string]any{"url": late.address})
	case late.reload:
		return p.reload(ctx, false)
	case s.styles.any():
		if _, err := s.dress(ctx, p, 0); ctx.Err() != nil {
			return err // Anything else is a page that will be given it when it can be.
		}
	}
	s.reedit(ctx, p)
	return nil
}

// attend tells a pane's page whether it has focus.
func (p *page) attend(ctx context.Context, focus bool) error {
	params := map[string]any{"enabled": focus}
	if p.stopped.Load() || p.where.crashed.Load() {
		return p.Send("Emulation.setFocusEmulationEnabled", params) // It would answer once it goes on.
	}
	return p.Call(ctx, "Emulation.setFocusEmulationEnabled", params, nil)
}

func (p *page) rouse(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.Call(ctx, "Page.setWebLifecycleState", map[string]any{"state": "active"}, nil); err != nil {
		return err
	}
	if err := p.attend(ctx, true); err != nil {
		return err
	}
	p.asleep.Store(false)
	return p.start(ctx)
}

// measure has a pane be the size given, for as long as it is shown at that.
func (p *page) measure(ctx context.Context, pane Pane) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.pane.Width == pane.Width && p.pane.Height == pane.Height {
		return nil
	}
	p.leave(ctx)
	if err := p.size(ctx, pane); err != nil {
		return err
	}
	p.pane.Width, p.pane.Height = pane.Width, pane.Height
	if p.streaming {
		p.settler.again()
	}
	return nil
}

// common returns the address that a new pane goes to: that of the pane used last, or else of the
// first that has one.
// One with a site of its own is asked last.
func (s *Service) common() string {
	s.sync.mu.Lock()
	leader := s.sync.leader
	s.sync.mu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.focus.id != 0 {
		leader = s.focus.id
	}
	found, own := "", ""
	for _, pane := range s.panes {
		page := s.pages[pane.ID]
		if page == nil {
			continue
		}
		at := page.where.address()
		switch {
		case at == "":
		case pane.Own != "":
			own = cmp.Or(own, at)
		case pane.ID == leader:
			return at
		default:
			found = cmp.Or(found, at)
		}
	}
	return cmp.Or(found, own)
}

func (s *Service) ids() []int {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := []int{}
	for _, pane := range s.panes {
		all = append(all, pane.ID)
	}
	return all
}

// awake returns the pages that don't sleep.
func (s *Service) awake() map[int]*page {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.focus.id == 0 {
		return s.pages
	}
	only := map[int]*page{}
	if page := s.pages[s.focus.id]; page != nil {
		only[s.focus.id] = page
	}
	return only
}

// Sleeps reports whether a pane sleeps, because there is focus on another.
//
//wails:ignore
func (s *Service) Sleeps(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.focus.id != 0 && s.focus.id != id
}

// loadAgain remembers that the pane with focus loads its page again, for those that sleep.
func (s *Service) loadAgain() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.focus.reloaded = s.focus.id != 0
}
