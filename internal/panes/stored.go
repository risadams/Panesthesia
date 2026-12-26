package panes

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
)

// Stored is what a site keeps in the browser. The panes share all of it but for what a page keeps
// for as long as it is open.
type Stored struct {
	Site    string  `json:"site"`
	Session string  `json:"session"` // The one that the pane is in, or nothing if it is in none of its own.
	Items   []Item  `json:"items"`
	Left    int     `json:"left"`  // How many there was no room for.
	Sizes   []Usage `json:"sizes"` // What is kept in other ways, which can't be listed.
}

// Item is one thing of it. All of it is the site's words, and it can hold what signs someone in, so
// it is only for the window.
type Item struct {
	Kind    string   `json:"kind"` // "cookie", "local" or "session".
	Name    string   `json:"name"`
	Value   string   `json:"value"` // As far as there is room for it.
	Size    int      `json:"size"`  // How many characters it has.
	Domain  string   `json:"domain"`
	Path    string   `json:"path"`
	Expires float64  `json:"expires"` // In seconds since 1970. Zero if it goes with the browser.
	Flags   []string `json:"flags"`   // Such as "HttpOnly".
}

// Usage is how much is kept in one way.
type Usage struct {
	Name string `json:"name"`
	Size int    `json:"size"` // In bytes.
}

const (
	mostItems = 500
	mostValue = 2000
)

var (
	errNoSite = errors.New("the pane has no site open that could store anything")
	ways      = map[string]string{"indexeddb": "IndexedDB", "cache_storage": "Cache storage", "service_workers": "Service workers", "file_systems": "Files"}
)

// site returns the origin of a pane's page, if that can store anything.
func (p *page) site(ctx context.Context) (string, error) {
	var site string
	if err := p.inWorld(ctx, "site", &site); err != nil {
		return "", err
	}
	if !strings.HasPrefix(site, "http") {
		return "", errNoSite
	}
	return site, nil
}

// Stored returns what the site has stored that is open in a pane.
func (s *Service) Stored(ctx context.Context, id int) (Stored, error) {
	stored := Stored{Items: []Item{}, Sizes: []Usage{}}
	page, err := s.page(id)
	if err != nil {
		return stored, err
	}
	ctx, cancel := context.WithTimeout(ctx, patient) // Adding up a large database takes the browser a while.
	defer cancel()
	page.mu.Lock()
	stored.Session = page.pane.Session
	page.mu.Unlock()
	if stored.Site, err = page.site(ctx); err != nil {
		return stored, err
	}
	var jar struct {
		Cookies []struct {
			Name     string  `json:"name"`
			Value    string  `json:"value"`
			Domain   string  `json:"domain"`
			Path     string  `json:"path"`
			Expires  float64 `json:"expires"`
			Session  bool    `json:"session"`
			HTTPOnly bool    `json:"httpOnly"`
			Secure   bool    `json:"secure"`
			SameSite string  `json:"sameSite"`
		} `json:"cookies"`
	}
	if err := page.Call(ctx, "Network.getCookies", nil, &jar); err != nil {
		return stored, err
	}
	for _, cookie := range jar.Cookies {
		item := Item{Kind: "cookie", Name: cookie.Name, Value: cookie.Value, Size: len([]rune(cookie.Value)), Domain: cookie.Domain, Path: cookie.Path, Flags: []string{}}
		if !cookie.Session {
			item.Expires = cookie.Expires
		}
		if cookie.HTTPOnly {
			item.Flags = append(item.Flags, "HttpOnly")
		}
		if cookie.Secure {
			item.Flags = append(item.Flags, "Secure")
		}
		if cookie.SameSite != "" {
			item.Flags = append(item.Flags, "SameSite="+cookie.SameSite)
		}
		stored.Items = append(stored.Items, item)
	}
	var kept struct {
		Items []Item `json:"items"`
		Left  int    `json:"left"`
	}
	if err := page.inWorld(ctx, "stored", &kept, mostItems, mostValue); err != nil {
		return stored, err
	}
	stored.Items, stored.Left = append(stored.Items, kept.Items...), kept.Left
	var usage struct {
		Ways []struct {
			Kind string  `json:"storageType"`
			Size float64 `json:"usage"`
		} `json:"usageBreakdown"`
	}
	if err := page.Call(ctx, "Storage.getUsageAndQuota", map[string]any{"origin": stored.Site}, &usage); err != nil {
		return stored, err
	}
	for _, way := range usage.Ways {
		if name := ways[way.Kind]; name != "" && way.Size > 0 {
			stored.Sizes = append(stored.Sizes, Usage{name, int(way.Size)})
		}
	}
	slices.SortFunc(stored.Sizes, func(a, b Usage) int { return strings.Compare(a.Name, b.Name) })
	return stored, nil
}

// Unstore removes one thing that the site in a pane has stored.
func (s *Service) Unstore(ctx context.Context, id int, item Item) error {
	page, err := s.page(id)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, describing)
	defer cancel()
	if item.Kind == "cookie" {
		return page.Call(ctx, "Network.deleteCookies", map[string]any{"name": item.Name, "domain": item.Domain, "path": item.Path}, nil)
	}
	var done bool
	return page.inWorld(ctx, "unstore", &done, item.Kind, item.Name)
}

// ClearSite removes all that the site in a pane has stored, in every pane that is on it in the same session.
func (s *Service) ClearSite(ctx context.Context, id int) error {
	page, err := s.page(id)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	stored, err := s.Stored(ctx, id)
	if err != nil {
		return err
	}
	for _, item := range stored.Items { // Some of these are kept for the whole of a domain.
		if item.Kind == "cookie" {
			if err := s.Unstore(ctx, id, item); err != nil {
				return err
			}
		}
	}
	if err := page.Call(ctx, "Storage.clearDataForOrigin", map[string]any{"origin": stored.Site, "storageTypes": "all"}, nil); err != nil {
		return err
	}
	var all sync.WaitGroup
	for _, other := range s.awake() {
		all.Go(func() {
			if other.session != page.session {
				return
			}
			if at, err := other.site(ctx); err == nil && at == stored.Site {
				var done bool
				_ = other.inWorld(ctx, "unstore", &done, "session", nil)
			}
		})
	}
	all.Wait()
	return nil
}
