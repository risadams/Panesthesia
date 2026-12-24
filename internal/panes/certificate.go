package panes

import (
	"context"
	"encoding/json"
	"net"
	"net/url"
	"sync"
	"time"

	"github.com/risadams/panesthesia/internal/chromium"
)

// certificates is what someone said about sites whose certificate the browser doesn't trust. Only those
// on this computer or its own network are asked about, because there it is usually one that was made for
// testing. For any other site it can mean that someone is listening in, and the browser refuses it.
type certificates struct {
	mu      sync.Mutex
	fine    map[string]bool            // By the site's name and port. False if it was refused.
	waiting map[*page]map[string][]int // What the browser waits to hear about, by pane and site.
}

const naming = 2 * time.Second // How long a site's address is looked for.

// nearby says whether a site is on this computer or on its own network, whatever its name.
func nearby(ctx context.Context, host string) bool {
	if local(host) {
		return true
	}
	ctx, cancel := context.WithTimeout(ctx, naming)
	defer cancel()
	// The browser has just done the same.
	all, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	for _, one := range all {
		if !one.IP.IsLoopback() && !one.IP.IsPrivate() && !one.IP.IsLinkLocalUnicast() {
			return false
		}
	}
	return err == nil && len(all) > 0
}

// doubt has a page ask before it goes on with a certificate that the browser doesn't trust.
func doubt(ctx context.Context, p *chromium.Page, heard func(event int, name string, at *url.URL)) error {
	p.On("Security.certificateError", func(params json.RawMessage) {
		var wrong struct {
			ID   int    `json:"eventId"`
			Name string `json:"errorType"`
			URL  string `json:"requestURL"`
		}
		_ = json.Unmarshal(params, &wrong)
		at, err := url.Parse(wrong.URL)
		if err != nil {
			at = &url.URL{}
		}
		go heard(wrong.ID, wrong.Name, at)
	})
	if err := p.Call(ctx, "Security.enable", nil, nil); err != nil {
		return err
	}
	return p.Call(ctx, "Security.setOverrideCertificateErrors", map[string]any{"override": true}, nil)
}

func decide(p *chromium.Page, event int, fine bool) {
	action := "cancel"
	if fine {
		action = "continue"
	}
	_ = p.Send("Security.handleCertificateError", map[string]any{"eventId": event, "action": action})
}

// doubted asks whether a pane may go on, unless that is known. Whatever else of its page waits for the
// same site has the same answer.
func (s *Service) doubted(p *page, event int, name string, at *url.URL) {
	if !nearby(context.Background(), at.Hostname()) {
		decide(p.Page, event, false)
		return
	}
	site, c := at.Host, &s.certificates
	c.mu.Lock()
	if fine, known := c.fine[site]; known {
		c.mu.Unlock()
		decide(p.Page, event, fine)
		return
	}
	if c.waiting == nil {
		c.waiting = map[*page]map[string][]int{}
	}
	if c.waiting[p] == nil {
		c.waiting[p] = map[string][]int{}
	}
	asked := len(c.waiting[p][site]) > 0
	c.waiting[p][site] = append(c.waiting[p][site], event)
	c.mu.Unlock()
	if asked {
		return
	}
	s.question(p, Question{Kind: "certificate", Site: site, Message: name}, func(answer Answer) {
		c.mu.Lock()
		if c.fine == nil {
			c.fine = map[string]bool{}
		}
		c.fine[site] = answer.OK
		events := c.waiting[p][site]
		delete(c.waiting[p], site)
		c.mu.Unlock()
		for _, event := range events {
			decide(p.Page, event, answer.OK)
		}
	})
}

// undoubted forgets what a pane waited for, because its page has gone.
func (c *certificates) undoubted(p *page) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.waiting, p)
}

// askAgain has the sites that were refused be asked about again, because someone wants to see them.
func (c *certificates) askAgain() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for site, fine := range c.fine {
		if !fine {
			delete(c.fine, site)
		}
	}
}

func (c *certificates) refused(address string) bool {
	at, err := url.Parse(address)
	if err != nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	fine, known := c.fine[at.Host]
	return known && !fine
}

func (c *certificates) trusted(site string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.fine[site]
}
