package panes

import (
	"context"
	"errors"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// styles is the CSS that is being tried. It is on top of the pages' own, and nothing is written
// anywhere: it lasts until it is taken away, or the app quits.
type styles struct {
	mu   sync.Mutex
	last int
	all  []style // Oldest first.
}

type style struct {
	id    int
	css   string
	sites map[int]string // Where it goes: a site for each pane that has it.
}

// Dressed is what some CSS does in a pane.
type Dressed struct {
	Pane    int
	Rules   []Rule
	Problem string // Why it isn't there yet, if it isn't.
}

// Rule is one of its rules.
type Rule struct {
	Selector string `json:"selector"`
	Count    int    `json:"count"`   // How many elements it finds.
	Applies  bool   `json:"applies"` // Whether the pane is one that its media queries mean.
}

const mostCSS = 100_000

var (
	errNoRules = errors.New("there are no rules in that CSS that the browser understands")
	errFetches = errors.New("that CSS would load something, and only data: addresses may be used in it")
	errTooLong = errors.New("that is too much CSS")
	errNoStyle = errors.New("there is no such change, or it was undone")
	errNoPage  = errors.New("open an address first")

	escaped = regexp.MustCompile(`\\([0-9a-fA-F]{1,6})\s?|\\([^\n0-9a-fA-F])`)
	loading = regexp.MustCompile(`url\(\s*["']?\s*(data:|#)?|image-set\(|src\(|image\(|@import`)
)

// fetches reports whether CSS would have the browser load something. An address can carry what
// was read in a page to anyone, so whoever gives CSS mustn't be able to have one loaded.
func fetches(css string) bool {
	// "\75rl(" is "url(" as well.
	plain := escaped.ReplaceAllStringFunc(css, func(found string) string {
		parts := escaped.FindStringSubmatch(found)
		if parts[1] == "" {
			return parts[2]
		}
		code, err := strconv.ParseInt(parts[1], 16, 32)
		if err != nil {
			return "?"
		}
		return string(rune(code))
	})
	for _, found := range loading.FindAllStringSubmatch(strings.ToLower(plain), -1) {
		if found[1] == "" {
			return true
		}
	}
	return false
}

// Restyle tries CSS in the panes given, and returns its number and what it does in each. It stays
// for as long as they are on the site they are on now, however often a page is loaded.
//
//wails:ignore
func (s *Service) Restyle(ctx context.Context, css string, ids []int) (int, []Dressed, error) {
	switch {
	case len(css) > mostCSS:
		return 0, nil, errTooLong
	case fetches(css):
		return 0, nil, errFetches
	}
	sites := map[int]string{}
	for _, id := range ids {
		page, err := s.page(id)
		if err != nil {
			return 0, nil, err
		}
		if s.Sleeps(id) {
			if site := Site(page.where.address()); site != "" {
				sites[id] = site
			}
			continue
		}
		var site string
		if err := page.inWorld(ctx, "site", &site); err == nil && strings.HasPrefix(site, "http") {
			sites[id] = site
		}
	}
	if len(sites) == 0 {
		return 0, nil, errNoPage
	}
	s.styles.mu.Lock()
	s.styles.last++
	made := style{id: s.styles.last, css: css, sites: sites}
	s.styles.all = append(s.styles.all, made)
	s.styles.mu.Unlock()

	var all []Dressed
	understood, tried := false, false
	for _, id := range ids {
		dressed := Dressed{Pane: id}
		if _, there := sites[id]; !there {
			dressed.Problem = errNoPage.Error()
		} else if s.Sleeps(id) {
			dressed.Problem = "it sleeps, and has it once it wakes"
		} else if page, err := s.page(id); err != nil {
			return 0, nil, err
		} else if dressed.Rules, err = s.dress(ctx, page, made.id); err != nil {
			// It is given it when it opens a page again.
			dressed.Problem = err.Error()
			understood = true // As far as anyone knows.
		} else {
			tried = true
		}
		understood = understood || len(dressed.Rules) > 0
		all = append(all, dressed)
	}
	if tried && !understood {
		return 0, nil, errors.Join(errNoRules, s.Undress(ctx, made.id))
	}
	return made.id, all, nil
}

// Undress takes away what Restyle gave a number.
//
//wails:ignore
func (s *Service) Undress(ctx context.Context, style int) error {
	s.styles.mu.Lock()
	at := s.styles.find(style)
	if at < 0 {
		s.styles.mu.Unlock()
		return errNoStyle
	}
	sites := s.styles.all[at].sites
	s.styles.all = slices.Delete(s.styles.all, at, at+1)
	s.styles.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, describing)
	defer cancel()
	var all sync.WaitGroup
	for id := range sites {
		if page, err := s.page(id); err == nil && !s.Sleeps(id) { // Those are seen to when they wake.
			// One that is too busy to answer deals with it when it can.
			all.Go(func() { _, _ = s.dress(ctx, page, 0) })
		}
	}
	all.Wait()
	return nil
}

func (s *styles) find(id int) int {
	return slices.IndexFunc(s.all, func(style style) bool { return style.id == id })
}

// has reports whether a pane has any.
func (s *styles) has(pane int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.ContainsFunc(s.all, func(style style) bool { return style.sites[pane] != "" })
}

// any reports whether there ever was any.
func (s *styles) any() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.last > 0
}

// share gives a new pane what all the others have.
func (s *styles) share(id int, others []int, site string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if site == "" {
		return
	}
	for i := range s.all {
		sites := s.all[i].sites
		if slices.ContainsFunc(others, func(other int) bool { return sites[other] != site }) || len(others) == 0 {
			continue
		}
		sites = maps.Clone(sites) // Whoever has it may be going through it.
		sites[id] = site
		s.all[i].sites = sites
	}
}

// dress gives a pane's page all the CSS that it should have, and returns the rules of the one
// asked for.
func (s *Service) dress(ctx context.Context, p *page, asked int) ([]Rule, error) {
	p.dressing.Lock() // So that what was right a moment ago never comes last.
	defer p.dressing.Unlock()
	type item struct {
		ID   int    `json:"id"`
		CSS  string `json:"css"`
		Site string `json:"site"`
	}
	wanted := []item{}
	s.styles.mu.Lock()
	for _, style := range s.styles.all {
		if site := style.sites[p.id]; site != "" {
			wanted = append(wanted, item{style.id, style.css, site})
		}
	}
	s.styles.mu.Unlock()
	var got []struct {
		ID    int    `json:"id"`
		Rules []Rule `json:"rules"`
	}
	if err := p.inWorld(ctx, "dress", &got, wanted); err != nil {
		return nil, err
	}
	for _, one := range got {
		if one.ID == asked {
			return one.Rules, nil
		}
	}
	return nil, nil
}
