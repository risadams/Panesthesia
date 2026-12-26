package panes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/risadams/panesthesia/internal/chromium"
)

// What a page can be tried with: words a third longer, words run together, the spacing of WCAG 1.4.12,
// letters twice as large, and no scripts, stylesheets or pictures.
var strains = []string{"longer", "long", "spacing", "letters", "scripts", "styles", "pictures"}

// Strain tries every page with some of these, or with none. The pages are loaded again if they have to
// be, and keep nothing of it once it ends.
func (s *Service) Strain(ctx context.Context, kinds []string) error {
	for _, kind := range kinds {
		if !slices.Contains(strains, kind) {
			return fmt.Errorf("there is nothing called %q to try a page with", kind)
		}
	}
	s.arranging.Lock()
	defer s.arranging.Unlock()
	ctx, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	wanted := slices.Clone(kinds)
	s.strained.Store(&wanted)
	s.mu.Lock()
	all := make([]*page, 0, len(s.pages))
	for _, page := range s.pages {
		all = append(all, page)
	}
	s.mu.Unlock()
	failed := make([]error, len(all))
	var each sync.WaitGroup
	for i, page := range all {
		each.Go(func() {
			again, err := page.strain(ctx, kinds)
			if err == nil && again {
				if page.asleep.Load() {
					page.missed.reload = true
				} else {
					err = page.reload(ctx, false)
				}
			}
			failed[i] = err
		})
	}
	each.Wait()
	return errors.Join(failed...)
}

// Strained returns what the pages are tried with.
func (s *Service) Strained() []string {
	if kinds := s.strained.Load(); kinds != nil {
		return *kinds
	}
	return []string{}
}

// strain has the pane's pages be tried with these from now on, and says whether the one that is open has
// to be loaded again for it. Only for whoever holds Service.arranging, once it is open.
func (p *page) strain(ctx context.Context, kinds []string) (again bool, err error) {
	before := p.strained
	differs := func(kind string) bool { return slices.Contains(before, kind) != slices.Contains(kinds, kind) }
	if !slices.ContainsFunc(strains, differs) {
		return false, nil
	}
	if p.straining != "" {
		if err := p.Call(ctx, "Page.removeScriptToEvaluateOnNewDocument", map[string]any{"identifier": p.straining}, nil); err != nil {
			return false, err
		}
		p.straining = ""
	}
	has := func(kind string) bool { return slices.Contains(kinds, kind) }
	if len(kinds) > 0 {
		quoted, err := json.Marshal(kinds)
		if err != nil {
			return false, err
		}
		var made struct {
			ID string `json:"identifier"`
		}
		if err := p.Call(ctx, "Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": fmt.Sprintf("panesthesia.strain(%s)", quoted), "worldName": world}, &made); err != nil {
			return false, err
		}
		p.straining = made.ID
	}
	p.strained = slices.Clone(kinds)

	settings := []setting{}
	if differs("letters") {
		sizes := map[string]any{"standard": 16, "fixed": 13} // What a browser comes with.
		if has("letters") {
			sizes = map[string]any{"standard": 32, "fixed": 26}
		}
		settings = append(settings, setting{"Page.setFontSizes", map[string]any{"fontSizes": sizes}})
	}
	if differs("scripts") {
		settings = append(settings, setting{"Emulation.setScriptExecutionDisabled", map[string]any{"value": has("scripts")}})
	}
	if differs("pictures") {
		// Those that the browser still has are asked for by nobody.
		settings = append(settings, setting{"Network.setCacheDisabled", map[string]any{"cacheDisabled": has("pictures")}})
	}
	p.told.mu.Lock()
	p.told.strained = nil
	if has("letters") {
		p.told.strained = append(p.told.strained, setting{"Page.setFontSizes", map[string]any{"fontSizes": map[string]any{"standard": 32, "fixed": 26}}})
	}
	if has("scripts") {
		p.told.strained = append(p.told.strained, setting{"Emulation.setScriptExecutionDisabled", map[string]any{"value": true}})
	}
	if has("pictures") {
		p.told.strained = append(p.told.strained, setting{"Fetch.enable", map[string]any{"patterns": []map[string]any{pictures}}})
	}
	frames := make([]*chromium.Page, 0, len(p.told.frames))
	for _, frame := range p.told.frames {
		frames = append(frames, frame)
	}
	p.told.mu.Unlock()
	for _, setting := range settings {
		if err := p.Call(ctx, setting.method, setting.params, nil); err != nil {
			return false, err
		}
		if setting.method == "Page.setFontSizes" { // The rest is told to the frames of the page that comes.
			for _, frame := range frames {
				_ = frame.Send(setting.method, setting.params)
			}
		}
	}
	if differs("pictures") {
		p.signing.mu.Lock()
		p.signing.blind = has("pictures")
		p.hold()
		p.signing.mu.Unlock()
	}
	if differs("spacing") {
		var done bool
		_ = p.inWorld(ctx, "strain", &done, kinds) // It may have no page, or one that is about to be loaded again.
	}
	return slices.ContainsFunc([]string{"longer", "long", "scripts", "styles", "pictures"}, differs), nil
}

// pictures are the requests that are held, and turned away, while a page is tried without them.
var pictures = map[string]any{"urlPattern": "*", "resourceType": "Image"}

// hold has the browser hold the requests that something is to be done about: those for pages while someone
// signs in, and those for pictures while there are to be none. Only for whoever holds signing.mu.
func (p *page) hold() {
	held := []map[string]any{}
	asks := p.signing.state == "asking"
	if asks {
		held = append(held, map[string]any{"urlPattern": "*", "resourceType": "Document"})
	}
	if p.signing.blind {
		held = append(held, pictures)
	}
	if len(held) == 0 {
		_ = p.Send("Fetch.disable", nil)
		return
	}
	_ = p.Send("Fetch.enable", map[string]any{"handleAuthRequests": asks, "patterns": held})
}

// passing lets every request that is held go on, but for those of pictures.
func passing(of *chromium.Page) {
	of.On("Fetch.requestPaused", func(params json.RawMessage) {
		var paused struct {
			Kind string `json:"resourceType"`
		}
		_ = json.Unmarshal(params, &paused)
		if paused.Kind == "Image" {
			_ = of.Send("Fetch.failRequest", map[string]any{"requestId": request(params), "errorReason": "BlockedByClient"})
			return
		}
		_ = of.Send("Fetch.continueRequest", map[string]any{"requestId": request(params)})
	})
}
