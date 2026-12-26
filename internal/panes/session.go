package panes

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"
	"unicode"

	"github.com/risadams/panesthesia/internal/chromium"
)

// sessions are the browser's names for those that panes use, by the names they were given. Panes with the
// same one share what they are signed in to. The browser has them in memory only, so they are gone with it.
// Service.arranging is held for them, or the browser is only starting.
type sessions struct {
	of  *chromium.Browser
	ids map[string]string
}

// find returns a session, and makes it if there is none with that name. The empty name is the profile.
func (s *sessions) find(ctx context.Context, browser *chromium.Browser, name string) (string, error) {
	if name == "" {
		return "", nil
	}
	if s.of != browser {
		s.of, s.ids = browser, map[string]string{}
	}
	if id := s.ids[name]; id != "" {
		return id, nil
	}
	id, err := browser.NewSession(ctx)
	if err == nil {
		s.ids[name] = id
	}
	return id, err
}

func checkSession(name string) error {
	switch {
	case len([]rune(name)) > longName:
		return fmt.Errorf("a name can have %d letters at most", longName)
	case strings.TrimSpace(name) != name || strings.ContainsFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }):
		return errors.New("that name begins or ends with a space, or has something in it that doesn't show")
	}
	return nil
}

// endUnused forgets the sessions that no pane uses any more. s.arranging is held.
func (s *Service) endUnused(ctx context.Context) {
	s.mu.Lock()
	browser, used := s.browser, map[string]bool{}
	for _, pane := range s.panes {
		used[pane.Session] = true
	}
	s.mu.Unlock()
	if s.sessions.of != browser || browser == nil {
		return
	}
	for name, id := range s.sessions.ids {
		if !used[name] {
			delete(s.sessions.ids, name)
			_ = browser.EndSession(ctx, id) // If it can't, it goes with the browser.
		}
	}
}

// exchange has a pane be in another session, or be an installed app or no longer be one, and be whatever else it is
// to be now. It gets another page for that, because none can go from one to the other. s.arranging is held.
func (s *Service) exchange(ctx context.Context, browser *chromium.Browser, old *page, pane, shown Pane) error {
	made, err := s.open(ctx, browser, shown)
	if err != nil {
		return fmt.Errorf("opening a pane: %w", err)
	}
	address := old.where.address()
	old.mu.Lock()
	width, height, density := old.width, old.height, old.density
	if pane.Own != old.pane.Own || pane.Stays != old.pane.Stays {
		address = pane.where(s.common())
	}
	old.mu.Unlock()
	old.gone.Store(true)
	if _, of := s.tools.now(); of == old.id {
		err = s.CloseTools(ctx)
	}
	s.mu.Lock()
	pages := maps.Clone(s.pages)
	pages[old.id] = made
	s.pages = pages
	s.mu.Unlock()
	s.forget(old)
	s.became(pane)
	err = errors.Join(err, old.Close(ctx))
	s.endUnused(ctx)
	if old.asleep.Load() {
		made.missed = old.missed
		err = errors.Join(err, made.sleep(ctx))
	}
	err = errors.Join(err, made.show(ctx, width, height, density))
	if address != "" {
		err = errors.Join(err, made.Send("Page.navigate", map[string]any{"url": address}))
	}
	return err
}

// forget takes away what is known of a page that has gone from its pane.
func (s *Service) forget(page *page) {
	page.settler.stop()
	s.frames.drop(page.id)
	s.console.forget(page.id)
	s.logged()
	s.network.forget(page.id)
	s.fetching()
	s.sync.leave(page)
	s.withdraw(page, "alert", "confirm", "prompt", "leave", "sign-in", "files", "certificate")
	s.certificates.undoubted(page)
}
