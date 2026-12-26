package panes

import (
	"cmp"
	"context"
	"errors"
	"net/url"
)

// own returns the address that a pane keeps to, or nothing if it goes where the others go.
func (p Pane) own() *url.URL {
	if p.Own == "" {
		return nil
	}
	full, err := address(p.Own)
	if err != nil {
		return nil
	}
	return web(full)
}

func checkOwn(typed string) error {
	if typed == "" {
		return nil
	}
	own := Pane{Own: typed}.own()
	if own == nil {
		return errAddress
	}
	if own.User != nil {
		return errors.New("a pane's own address is written down, so leave the name and the password out")
	}
	return nil
}

// where returns where a pane goes when the others go to an address: there, to the same page of its own site,
// or to the one address that it stays at.
func (p Pane) where(others string) string {
	own := p.own()
	at := web(others)
	switch {
	case own == nil:
		return others
	case p.Stays || at == nil:
		return own.String()
	}
	at.Scheme, at.Host, at.User = own.Scheme, own.Host, nil
	return at.String()
}

// after returns where a pane goes when it catches up with another that has gone to an address, or nothing if
// it stays where it is. Each keeps to its own site.
func (p Pane) after(leader Pane, address, now string) string {
	switch {
	case p.Stays && p.Own != "" || leader.Stays && leader.Own != "":
		return ""
	case p.Own != "" || leader.Own == "":
		return p.where(address)
	}
	return Pane{Own: Site(now)}.where(address)
}

// keepsOwn returns the panes that have an address of their own.
func (s *Service) keepsOwn() map[int]Pane {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := map[int]Pane{}
	for _, pane := range s.panes {
		if pane.Own != "" {
			all[pane.ID] = pane
		}
	}
	return all
}

// openOwn opens what the panes with an address of their own keep to, when there is nothing else to open.
func (s *Service) openOwn(ctx context.Context) error {
	var failed error
	for id, pane := range s.keepsOwn() {
		if page, err := s.page(id); err == nil {
			failed = cmp.Or(failed, s.navigate(ctx, page, pane.where("")))
		}
	}
	return failed
}
