package panes

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

// Described is what a page says about itself to those that read more than its tags. All of it is the
// page's words.
type Described struct {
	Blocks   []Block  `json:"blocks"`
	Manifest Manifest `json:"manifest"`
}

// Block is one piece of structured data, as JSON. Microdata is written as JSON-LD would have it.
type Block struct {
	From string `json:"from"` // "JSON-LD" or "Microdata".
	Text string `json:"text"`
	Cut  bool   `json:"cut"` // Whether there was more of it than is read.
}

// Manifest is what makes a site one that can be installed.
type Manifest struct {
	Address string   `json:"address"` // Empty if the page names none.
	Problem string   `json:"problem"` // "status" if it can't be had, or "unreadable" if it isn't JSON.
	Faults  []string `json:"faults"`  // What the browser says is wrong in it.
	Name    string   `json:"name"`
	Short   string   `json:"short"`
	Start   string   `json:"start"`
	Display string   `json:"display"`
	Theme   string   `json:"theme"`
	Back    string   `json:"back"`
	Icons   []Icon   `json:"icons"`
}

// Icon is one that a manifest names, and what is there.
type Icon struct {
	Address string `json:"address"` // As it is written.
	Sizes   string `json:"sizes"`
	Purpose string `json:"purpose"`
	Problem string `json:"problem"` // "status", "large" or "unreadable".
	Status  int    `json:"status"`
	Width   int    `json:"width"` // Zero for a drawing, which has any size.
	Height  int    `json:"height"`
}

const mostIcons = 20

// Described returns the structured data of a pane's page, and its manifest with the icons that it names.
// The icons are fetched as a stranger would, without the site's cookies.
func (s *Service) Described(ctx context.Context, id int) (Described, error) {
	got := Described{Blocks: []Block{}, Manifest: Manifest{Faults: []string{}, Icons: []Icon{}}}
	page, err := s.page(id)
	if err != nil {
		return got, err
	}
	s.mu.Lock()
	stranger := s.clipboard
	s.mu.Unlock()
	if stranger == nil {
		return got, errNotRunning
	}
	ctx, cancel := context.WithTimeout(ctx, fetching)
	defer cancel()
	if err := page.inWorld(ctx, "structured", &got.Blocks); err != nil {
		return got, err
	}
	got.Manifest, err = page.manifest(ctx)
	if err != nil {
		return got, err
	}
	var all sync.WaitGroup
	for i := range got.Manifest.Icons {
		all.Go(func() { s.fetchIcon(ctx, stranger, got.Manifest.Address, &got.Manifest.Icons[i]) })
	}
	all.Wait()
	return got, nil
}

// manifest has the browser fetch a page's manifest, as it does to install one, and reads it.
func (p *page) manifest(ctx context.Context) (Manifest, error) {
	made := Manifest{Faults: []string{}, Icons: []Icon{}}
	var answer struct {
		Address string `json:"url"`
		Data    string `json:"data"`
		Errors  []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := p.Call(ctx, "Page.getAppManifest", nil, &answer); err != nil {
		return made, err
	}
	made.Address = answer.Address
	if made.Address == "" {
		return made, nil
	}
	for _, fault := range answer.Errors {
		made.Faults = append(made.Faults, fault.Message)
	}
	// Of one that it can't read, the browser gives only the faults.
	if strings.TrimSpace(answer.Data) == "" {
		made.Problem = "status"
		if len(made.Faults) > 0 {
			made.Problem = "unreadable"
		}
		return made, nil
	}
	var parts map[string]json.RawMessage
	if json.Unmarshal([]byte(strings.TrimPrefix(answer.Data, "\ufeff")), &parts) != nil {
		made.Problem = "unreadable"
		return made, nil
	}
	// Each is read by itself, so that one of the wrong kind doesn't take the others with it.
	for name, into := range map[string]*string{
		"name": &made.Name, "short_name": &made.Short, "start_url": &made.Start, "display": &made.Display, "theme_color": &made.Theme, "background_color": &made.Back,
	} {
		_ = json.Unmarshal(parts[name], into)
	}
	var icons []json.RawMessage
	_ = json.Unmarshal(parts["icons"], &icons)
	for _, written := range icons[:min(len(icons), mostIcons)] {
		var icon struct{ Src, Sizes, Purpose string }
		if json.Unmarshal(written, &icon) == nil {
			made.Icons = append(made.Icons, Icon{Address: icon.Src, Sizes: icon.Sizes, Purpose: icon.Purpose})
		}
	}
	return made, nil
}

// fetchIcon finds out how large an icon is. Its address is written as seen from the manifest.
func (s *Service) fetchIcon(ctx context.Context, stranger *clipboard, manifest string, icon *Icon) {
	from, err := url.Parse(manifest)
	if err != nil {
		icon.Problem = "status"
		return
	}
	at, err := from.Parse(icon.Address)
	if err != nil || icon.Address == "" || web(at.String()) == nil {
		icon.Problem = "status"
		return
	}
	data, status, err := s.fetch(ctx, stranger, at.String(), mostPicture)
	icon.Status = status
	switch {
	case errors.Is(err, errTooLarge):
		icon.Problem = "large"
	case err != nil || status != http.StatusOK:
		icon.Problem = "status"
	case strings.HasSuffix(strings.ToLower(at.Path), ".svg"):
	default:
		if _, icon.Width, icon.Height, err = stranger.redraw(ctx, data); err != nil {
			icon.Problem = "unreadable"
		}
	}
}
