package panes

import (
	"context"
	"errors"
	"fmt"
)

// sights are the ways to see a page, and what the browser calls them. Its names for what isn't
// colour are not what they do: the one for contrast washes everything out, as the sun does.
var sights = map[string]string{
	"": "none", "red": "protanopia", "green": "deuteranopia", "blue": "tritanopia", "grey": "achromatopsia",
	"blur": "blurredVision", "sun": "reducedContrast",
}

// See has every pane show its page as someone else would see it: without red, green, blue or any
// colour, out of focus, or in bright sun. The pages aren't changed and don't know. Empty is as
// they are.
func (s *Service) See(ctx context.Context, sight string) error {
	name, known := sights[sight]
	if !known {
		return fmt.Errorf("there is no sight called %q", sight)
	}
	s.arranging.Lock()
	defer s.arranging.Unlock()
	ctx, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	seen := setting{"Emulation.setEmulatedVisionDeficiency", map[string]any{"type": name}}
	s.sight.Store(&seen)
	s.mu.Lock()
	all := make([]*page, 0, len(s.pages))
	for _, page := range s.pages {
		all = append(all, page)
	}
	s.mu.Unlock()
	var failed error
	for _, page := range all {
		failed = errors.Join(failed, page.see(ctx, seen))
	}
	return failed
}

func (p *page) see(ctx context.Context, seen setting) error {
	p.told.mu.Lock()
	p.told.sight = seen
	for _, frame := range p.told.frames {
		_ = frame.Send(seen.method, seen.params) // It may have gone meanwhile.
	}
	p.told.mu.Unlock()
	return p.Call(ctx, seen.method, seen.params, nil)
}
