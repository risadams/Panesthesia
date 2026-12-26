package panes

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/risadams/panesthesia/internal/chromium"
)

// Header is something more that a site is sent with every request, by every pane. Its value may be a
// secret: it isn't logged, and Headers doesn't say it.
type Header struct {
	Site string `json:"site"` // Its scheme, host and port.
	Name string `json:"name"`
	Keep bool   `json:"keep"` // Whether it is there again at the next launch, and so written down.
}

type sentHeader struct {
	Header
	Value string `json:"value"`
}

// headers holds them, and the file with those that are kept.
type headers struct {
	path string
	mu   sync.Mutex
	all  []sentHeader
}

const (
	mostHeaders = 50
	longHeader  = 8000
)

var aHeader = regexp.MustCompile("^[A-Za-z0-9!#$%&'*+.^_`|~-]{1,100}$")

// ruled are the headers that the browser needs for itself.
var ruled = []string{"host", "content-length", "connection", "transfer-encoding", "cookie", "upgrade", "te", "trailer"}

func (h *sentHeader) check() error {
	full, err := address(h.Site)
	if err != nil {
		return err
	}
	h.Site, h.Name = Site(full), strings.TrimSpace(h.Name)
	h.Value = strings.TrimSpace(h.Value)
	switch {
	case !aHeader.MatchString(h.Name):
		return errors.New("a header's name can have letters, digits and dashes")
	case slices.Contains(ruled, strings.ToLower(h.Name)) || strings.HasPrefix(strings.ToLower(h.Name), "sec-"):
		return fmt.Errorf("the browser sets %s itself", h.Name)
	case h.Value == "":
		return errors.New("a header needs a value")
	case len(h.Value) > longHeader:
		return fmt.Errorf("a header can have %d letters at most", longHeader)
	case strings.ContainsFunc(h.Value, func(letter rune) bool { return letter > unicode.MaxASCII || unicode.IsControl(letter) }):
		return errors.New("a header's value can only have plain letters, digits and signs")
	}
	return nil
}

func (h *headers) read() {
	written, err := os.ReadFile(h.path)
	if err != nil {
		return
	}
	var were []sentHeader
	if json.Unmarshal(written, &were) != nil {
		return
	}
	for _, one := range were {
		if one.check() == nil && len(h.all) < mostHeaders {
			one.Keep = true
			h.all = append(h.all, one)
		}
	}
}

// write keeps those that are to be kept. h.mu is held.
func (h *headers) write() error {
	kept := []sentHeader{}
	for _, one := range h.all {
		if one.Keep {
			kept = append(kept, one)
		}
	}
	if len(kept) > 0 {
		return writeWhole(h.path, kept)
	}
	if err := os.Remove(h.path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

func (h *headers) list() []Header {
	h.mu.Lock()
	defer h.mu.Unlock()
	all := []Header{}
	for _, one := range h.all {
		all = append(all, one.Header)
	}
	return all
}

// of returns what a site is sent, by name.
func (h *headers) of(site string) map[string]string {
	h.mu.Lock()
	defer h.mu.Unlock()
	found := map[string]string{}
	for _, one := range h.all {
		if one.Site == site {
			found[one.Name] = one.Value
		}
	}
	return found
}

// patterns are the requests that have to be held, for a header to be put in them.
func (h *headers) patterns() []map[string]any {
	h.mu.Lock()
	defer h.mu.Unlock()
	sites := []string{}
	for _, one := range h.all {
		if !slices.Contains(sites, one.Site) {
			sites = append(sites, one.Site)
		}
	}
	all := []map[string]any{}
	for _, site := range sites {
		all = append(all, map[string]any{"urlPattern": site + "/*"})
	}
	return all
}

// Headers returns the headers that sites are sent, without their values.
func (s *Service) Headers() []Header { return s.headers.list() }

// SendHeader has every pane send a header to a site, from its next request on, and returns them all. It takes the place of
// one with the same name.
func (s *Service) SendHeader(header Header, value string) ([]Header, error) {
	made := sentHeader{header, value}
	if err := made.check(); err != nil {
		return nil, err
	}
	return s.changeHeaders(func(all []sentHeader) ([]sentHeader, error) {
		all = slices.DeleteFunc(all, made.same)
		if len(all) >= mostHeaders {
			return nil, fmt.Errorf("there can be %d headers at most. Remove one first", mostHeaders)
		}
		return append(all, made), nil
	})
}

// StopHeader no longer sends a header to a site, and returns those that are left.
func (s *Service) StopHeader(header Header) ([]Header, error) {
	gone := sentHeader{Header: header}
	return s.changeHeaders(func(all []sentHeader) ([]sentHeader, error) { return slices.DeleteFunc(all, gone.same), nil })
}

func (h sentHeader) same(other sentHeader) bool {
	return h.Site == other.Site && strings.EqualFold(h.Name, other.Name)
}

func (s *Service) changeHeaders(how func([]sentHeader) ([]sentHeader, error)) ([]Header, error) {
	s.headers.mu.Lock()
	before := s.headers.all
	all, err := how(slices.Clone(before))
	if err == nil {
		s.headers.all = all
		if err = s.headers.write(); err != nil {
			s.headers.all = before
		}
	}
	s.headers.mu.Unlock()
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	pages := s.pages
	s.mu.Unlock()
	for _, page := range pages {
		s.hold(page)
	}
	return s.headers.list(), nil
}

// held returns the requests of a page that something has to be done with: those to a site that is sent headers, and those
// for pictures while the page is tried without them. It says whether someone signs in, too.
func (s *Service) held(p *page) (patterns []map[string]any, asking bool) {
	patterns = s.headers.patterns()
	p.signing.mu.Lock()
	defer p.signing.mu.Unlock()
	if p.signing.blind {
		patterns = append(patterns, pictures)
	}
	return patterns, p.signing.state == "asking"
}

// hold has the browser hold those requests, and those for pages while someone signs in. Every reason to hold any is here,
// because the browser only knows the last list that it was given.
func (s *Service) hold(p *page) {
	held, asking := s.held(p)
	p.told.mu.Lock()
	defer p.told.mu.Unlock()
	for _, frame := range p.told.frames {
		holdIn(frame, held, false)
	}
	holdIn(p.Page, held, asking)
}

func holdIn(page *chromium.Page, patterns []map[string]any, asking bool) {
	if asking {
		patterns = append(slices.Clone(patterns), map[string]any{"urlPattern": "*", "resourceType": "Document"})
	}
	if len(patterns) == 0 {
		_ = page.Send("Fetch.disable", nil)
		return
	}
	_ = page.Send("Fetch.enable", map[string]any{"handleAuthRequests": asking, "patterns": patterns})
}

// head lets the requests that are held go on, with the headers for their site. A site that sends the browser on to another
// has the next request held anew, so no header goes along. Pictures are turned away while the page is tried without them.
func (s *Service) head(p *page, page *chromium.Page) {
	page.On("Fetch.requestPaused", func(params json.RawMessage) {
		var held struct {
			ID      string `json:"requestId"`
			Kind    string `json:"resourceType"`
			Request struct {
				URL     string            `json:"url"`
				Headers map[string]string `json:"headers"`
			} `json:"request"`
		}
		if json.Unmarshal(params, &held) != nil {
			return
		}
		p.signing.mu.Lock()
		blind := p.signing.blind
		p.signing.mu.Unlock()
		if blind && held.Kind == "Image" {
			_ = page.Send("Fetch.failRequest", map[string]any{"requestId": held.ID, "errorReason": "BlockedByClient"})
			return
		}
		going := map[string]any{"requestId": held.ID}
		if more := s.headers.of(Site(held.Request.URL)); len(more) > 0 {
			all := []map[string]string{}
			for name, value := range held.Request.Headers {
				ours := false // Whichever way it is written.
				for own := range more {
					ours = ours || strings.EqualFold(own, name)
				}
				if !ours {
					all = append(all, map[string]string{"name": name, "value": value})
				}
			}
			for name, value := range more {
				all = append(all, map[string]string{"name": name, "value": value})
			}
			going["headers"] = all
		}
		_ = page.Send("Fetch.continueRequest", going)
	})
}
