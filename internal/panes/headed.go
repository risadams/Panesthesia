package panes

import (
	"cmp"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"

	"github.com/risadams/panesthesia/internal/chromium"
)

// HeaderLine is a line that a request or its answer began with. It can hold what signs someone in, so
// it is only for the window, and is told apart from the requests.
type HeaderLine struct {
	Name    string `json:"name"`
	Value   string `json:"value"` // Empty if it is covered.
	Covered bool   `json:"covered"`
}

// HeaderLines is what a request and its answer began with in one pane.
type HeaderLines struct {
	Sent []HeaderLine `json:"sent"`
	Got  []HeaderLine `json:"got"`
}

const mostHeader = 10_000 // Characters of one that are kept.

var errNoRequest = errors.New("the page has loaded again, and that request has gone")

// Anything may be a key that a site or its maker made up a name for. So what a page sends is
// covered unless it is known to be harmless, and what it gets if its name says that it may not be.
var (
	harmlessHeader = regexp.MustCompile(`(?i)^(:\w+|accept(-encoding|-language|-charset)?|access-control-request-[a-z-]+|cache-control|connection|content-(type|length|encoding|language)|dnt|expect|host|if-(match|none-match|modified-since|unmodified-since|range)|keep-alive|origin|pragma|priority|purpose|range|referer|save-data|sec-(ch|fetch)-[a-z-]+|sec-(gpc|purpose|websocket-(version|extensions))|te|trailer|transfer-encoding|upgrade|upgrade-insecure-requests|user-agent)$`)
	secretHeader   = regexp.MustCompile(`(?i)cookie|auth|token|secret|session|key|csrf|xsrf|passw|signature|credential|jwt`)
	openHeader     = regexp.MustCompile(`(?i)^(access-control-|(www|proxy)-authenticate$)`)
)

func secretive(name string, sent bool) bool {
	if sent {
		return !harmlessHeader.MatchString(name)
	}
	return secretHeader.MatchString(name) && !openHeader.MatchString(name)
}

// headed is a set of headers as the browser tells of them. One that came several times has a line
// for each.
type headed map[string]string

func (h headed) list(sent bool) []HeaderLine {
	all := []HeaderLine{}
	for name, value := range h {
		if secretive(name, sent) {
			all = append(all, HeaderLine{Name: name, Covered: true})
			continue
		}
		all = append(all, HeaderLine{Name: name, Value: shortened(value)})
	}
	slices.SortFunc(all, func(a, b HeaderLine) int { return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return all
}

func shortened(value string) string {
	if text := []rune(value); len(text) > mostHeader {
		return string(text[:mostHeader]) + "…"
	}
	return value
}

// hops is the requests that went under one number, which are several if it was sent on. The browser
// tells of the headers as they were on the wire apart from the rest, in the same order, and before it
// or after it.
type hops struct {
	made      []*fetch
	sent, got []headed
}

func (h *hops) pair() {
	for i, one := range h.made {
		if i < len(h.sent) {
			one.sent = h.sent[i]
		}
		if i < len(h.got) {
			one.got = h.got[i]
		}
	}
}

// hop changes what is known of a number. n is held.
func (n *network) hop(id goingID, change func(*hops)) {
	id.of = nil // The page can be told of the one and a frame of the other.
	one := n.hops[id]
	if one == nil {
		if len(n.hops) > 2*mostRequests { // Those of a page that never stops asking.
			clear(n.hops)
		}
		one = &hops{}
		n.hops[id] = one
	}
	change(one)
	one.pair()
}

// apart hears of the headers of a page, or a frame or a worker in it.
func (s *Service) apart(p *page, of *chromium.Page) {
	for method, put := range map[string]func(*hops, headed){
		"Network.requestWillBeSentExtraInfo": func(h *hops, all headed) { h.sent = append(h.sent, all) },
		"Network.responseReceivedExtraInfo":  func(h *hops, all headed) { h.got = append(h.got, all) },
	} {
		of.On(method, func(params json.RawMessage) {
			var told struct {
				Headers headed `json:"headers"`
			}
			if json.Unmarshal(params, &told) != nil {
				return
			}
			s.network.mu.Lock()
			defer s.network.mu.Unlock()
			s.network.hop(goingID{page: p.Page, id: request(params)}, func(h *hops) { put(h, told.Headers) })
		})
	}
}

// HeadersOf returns those of a request in one pane. What may be a secret is only named.
func (s *Service) HeadersOf(id, pane int) (HeaderLines, error) {
	s.network.mu.Lock()
	defer s.network.mu.Unlock()
	one := s.network.find(id, pane)
	if one == nil {
		return HeaderLines{Sent: []HeaderLine{}, Got: []HeaderLine{}}, errNoRequest
	}
	return HeaderLines{one.sent.list(true), one.got.list(false)}, nil
}

// Uncover returns the value of a header that was covered.
func (s *Service) Uncover(id, pane int, sent bool, name string) (string, error) {
	s.network.mu.Lock()
	defer s.network.mu.Unlock()
	one := s.network.find(id, pane)
	if one == nil {
		return "", errNoRequest
	}
	if sent {
		return shortened(one.sent[name]), nil
	}
	return shortened(one.got[name]), nil
}

// find is called with n held.
func (n *network) find(id, pane int) *fetch {
	for _, one := range n.all {
		if one.ID != id {
			continue
		}
		for _, by := range one.by {
			if by.Pane == pane {
				return by
			}
		}
	}
	return nil
}
