package panes

import (
	"cmp"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Head is what a page says about itself to whoever shows a link to it. All of it is the page's words.
type Head struct {
	Address   string `json:"address"`
	Title     string `json:"title"`
	Lang      string `json:"lang"`
	Canonical string `json:"canonical"` // As it is written, so it can be relative.
	Metas     []Meta `json:"metas"`     // Those that matter for a link. The first of each name counts.
	// The address of its picture, made whole, or empty if there is none that could be fetched.
	Picture string `json:"picture"`
	// Rest is another once the page's structured data or the address of its manifest is.
	Rest string `json:"rest"`
}

// Meta is one <meta> tag.
type Meta struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

// Found is what is behind the addresses that a page's head names.
type Found struct {
	Picture Linked `json:"picture"`
	Robots  string `json:"robots"` // "open", "closed", "none" or "unknown", for whether the page may be found.
}

// Linked is the picture for a link to a page. The window shows its own copy, from /frames?card= and
// the number.
type Linked struct {
	Number  uint64 `json:"number"`  // Zero if there is none.
	Problem string `json:"problem"` // "missing", "status", "large" or "unreadable".
	Status  int    `json:"status"`  // What the server answered.
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	Size    int    `json:"size"` // In bytes, as it was fetched.
}

// card is the newest picture of a kind that the window asks for by its number.
type card struct {
	kind string // Its media type, or empty for a JPEG.

	mu     sync.Mutex
	number uint64
	data   []byte
}

func (c *card) put(data []byte) uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.number++
	c.data = data
	return c.number
}

func (c *card) serve(w http.ResponseWriter, number string) {
	c.mu.Lock()
	data, now := c.data, c.number
	c.mu.Unlock()
	if data == nil || number != strconv.FormatUint(now, 10) {
		http.Error(w, "there is a newer one", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", cmp.Or(c.kind, "image/jpeg"))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

const (
	mostPicture = 10 << 20 // No place that shows links takes a larger one.
	mostRobots  = 500 << 10
	fetching    = 15 * time.Second
)

var (
	errTooLarge = errors.New("there is too much of it")
	errNotWeb   = errors.New("only pages have a link to share")
)

// Head returns what a pane's page says about itself. Nothing is fetched for it.
func (s *Service) Head(ctx context.Context, id int) (Head, error) {
	page, err := s.page(id)
	if err != nil {
		return Head{Metas: []Meta{}}, err
	}
	ctx, cancel := context.WithTimeout(ctx, describing)
	defer cancel()
	head := Head{Metas: []Meta{}}
	if err := page.inWorld(ctx, "head", &head); err != nil {
		return head, err
	}
	if web(head.Address) == nil {
		return Head{Metas: []Meta{}}, errNotWeb
	}
	return head, nil
}

// web reads an address that a browser would fetch from a site.
func web(address string) *url.URL {
	at, err := url.Parse(address)
	if err != nil || at.Host == "" || (at.Scheme != "http" && at.Scheme != "https") {
		return nil
	}
	return at
}

// Behind has the browser fetch the picture for a link to a pane's page, and the site's robots.txt. They
// are fetched as a stranger would, without the site's cookies.
func (s *Service) Behind(ctx context.Context, id int) (Found, error) {
	found := Found{Robots: "unknown"}
	head, err := s.Head(ctx, id)
	if err != nil {
		return found, err
	}
	s.mu.Lock()
	stranger := s.clipboard
	s.mu.Unlock()
	if stranger == nil {
		return found, errNotRunning
	}
	ctx, cancel := context.WithTimeout(ctx, fetching)
	defer cancel()
	var both sync.WaitGroup
	both.Go(func() { found.Picture = s.linked(ctx, stranger, head.Picture) })
	both.Go(func() {
		at := web(head.Address)
		robots := url.URL{Scheme: at.Scheme, Host: at.Host, Path: "/robots.txt"}
		data, status, err := s.fetch(ctx, stranger, robots.String(), mostRobots)
		switch {
		case err != nil:
		case status >= 400 && status < 500:
			found.Robots = "none"
		case status == http.StatusOK && allowed(string(data), at):
			found.Robots = "open"
		case status == http.StatusOK:
			found.Robots = "closed"
		}
	})
	both.Wait()
	return found, nil
}

// linked fetches a picture and has the browser make a new one of it. What the site sent never reaches
// the window.
func (s *Service) linked(ctx context.Context, stranger *clipboard, address string) Linked {
	if web(address) == nil {
		return Linked{Problem: "missing"}
	}
	data, status, err := s.fetch(ctx, stranger, address, mostPicture)
	got := Linked{Status: status, Size: len(data)}
	switch {
	case errors.Is(err, errTooLarge):
		got.Problem = "large"
		return got
	case err != nil || status != http.StatusOK:
		got.Problem = "status"
		return got
	}
	drawn, width, height, err := stranger.redraw(ctx, data)
	if err != nil {
		got.Problem = "unreadable"
		return got
	}
	got.Number, got.Width, got.Height = s.card.put(drawn), width, height
	return got
}

// redraw makes a JPEG of a picture, no wider than a link is shown, and says how large it was.
func (c *clipboard) redraw(ctx context.Context, data []byte) (drawn []byte, width, height int, err error) {
	var answer struct {
		Result struct {
			Value struct {
				Data   []byte `json:"data"`
				Width  int    `json:"width"`
				Height int    `json:"height"`
			} `json:"value"`
		} `json:"result"`
		Fault *struct{} `json:"exceptionDetails"`
	}
	err = c.page.Call(ctx, "Runtime.evaluate", map[string]any{
		"awaitPromise": true, "returnByValue": true,
		"expression": fmt.Sprintf(`(async () => {
			const picture = await createImageBitmap(new Blob([Uint8Array.fromBase64('%s')]))
			const { width, height } = picture
			const scale = Math.min(1, 1200 / width, 1200 / height)
			const canvas = new OffscreenCanvas(Math.max(1, Math.round(width * scale)), Math.max(1, Math.round(height * scale)))
			const context = canvas.getContext('2d')
			context.fillStyle = '#fff'
			context.fillRect(0, 0, canvas.width, canvas.height)
			context.drawImage(picture, 0, 0, canvas.width, canvas.height)
			picture.close()
			const made = await canvas.convertToBlob({ type: 'image/jpeg', quality: 0.9 })
			return { width, height, data: new Uint8Array(await made.arrayBuffer()).toBase64() }
		})()`, base64.StdEncoding.EncodeToString(data)),
	}, &answer)
	if err == nil && (answer.Fault != nil || len(answer.Result.Value.Data) == 0) {
		err = errors.New("the browser can't read the picture")
	}
	got := answer.Result.Value
	return got.Data, got.Width, got.Height, err
}

// resource is what a server answered, before any of its body is read.
type resource struct {
	OK     bool   `json:"success"`
	Status int    `json:"httpStatusCode"`
	Error  string `json:"netErrorName"`
	Stream string `json:"stream"`
}

// request has the browser ask for an address. The empty page that asks is of no site, so no site is sent
// its cookies. For a pane's own page they are sent, even if the browser is told not to.
func (c *clipboard) request(ctx context.Context, address string, anew bool) (resource, error) {
	var got struct {
		Resource resource `json:"resource"`
	}
	err := c.page.Call(ctx, "Network.loadNetworkResource", map[string]any{
		"frameId": c.page.Frame(), "url": address,
		"options": map[string]any{"disableCache": anew, "includeCredentials": false},
	}, &got)
	return got.Resource, err
}

// enough says that no more of an answer is wanted.
func (c *clipboard) enough(of resource) {
	if of.Stream != "" {
		_ = c.page.Send("IO.close", map[string]any{"handle": of.Stream})
	}
}

// fetch returns what is at an address, which may be of a folder that is open as a site.
func (s *Service) fetch(ctx context.Context, stranger *clipboard, address string, most int) (data []byte, status int, err error) {
	data, status, own := s.served.ask(ctx, address, most)
	switch {
	case !own || status == 0:
		return stranger.fetch(ctx, address, most)
	case len(data) > most:
		return nil, status, errTooLarge
	}
	return data, status, nil
}

// fetch has the browser fetch an address, and returns what the server answered.
func (c *clipboard) fetch(ctx context.Context, address string, most int) (data []byte, status int, err error) {
	got, err := c.request(ctx, address, false)
	if err != nil {
		return nil, 0, err
	}
	defer c.enough(got)
	status = got.Status
	if !got.OK || got.Stream == "" {
		if status == 0 {
			return nil, 0, errors.New("the server can't be reached")
		}
		return nil, status, nil
	}
	for {
		var part struct {
			Data    string `json:"data"`
			Encoded bool   `json:"base64Encoded"`
			Over    bool   `json:"eof"`
		}
		if err := c.page.Call(ctx, "IO.read", map[string]any{"handle": got.Stream, "size": 1 << 20}, &part); err != nil {
			return nil, status, err
		}
		if part.Encoded {
			more, err := base64.StdEncoding.DecodeString(part.Data)
			if err != nil {
				return nil, status, err
			}
			data = append(data, more...)
		} else {
			data = append(data, part.Data...)
		}
		if len(data) > most {
			return nil, status, errTooLarge
		}
		if part.Over {
			return data, status, nil
		}
	}
}

// allowed reads a robots.txt as RFC 9309 has it, and says whether any crawler may fetch an address.
func allowed(robots string, at *url.URL) bool {
	path := at.EscapedPath()
	if path == "" {
		path = "/"
	}
	if at.RawQuery != "" {
		path += "?" + at.RawQuery
	}
	ours, naming := false, false // Whether these lines are for any crawler, and whether they are still saying for whom.
	longest, open := -1, true
	for line := range strings.Lines(strings.TrimPrefix(robots, "\ufeff")) {
		line, _, _ = strings.Cut(line, "#")
		key, value, is := strings.Cut(line, ":")
		if !is {
			continue
		}
		value = strings.TrimSpace(value)
		switch key = strings.ToLower(strings.TrimSpace(key)); key {
		case "user-agent":
			if !naming {
				ours = false
			}
			naming = true
			ours = ours || value == "*"
		case "allow", "disallow":
			naming = false
			// The longest rule wins, and of two as long the kinder.
			if ours && value != "" && matches(value, path) && (len(value) > longest || len(value) == longest && key == "allow") {
				longest, open = len(value), key == "allow"
			}
		}
	}
	return open
}

// matches says whether a path begins as a rule has it, where * is anything and $ the end.
func matches(rule, path string) bool {
	rule, whole := strings.CutSuffix(rule, "$")
	parts := strings.Split(rule, "*")
	rest, begins := strings.CutPrefix(path, parts[0])
	if !begins {
		return false
	}
	for i, part := range parts[1:] {
		if whole && i == len(parts)-2 {
			return strings.HasSuffix(rest, part)
		}
		_, after, found := strings.Cut(rest, part)
		if !found {
			return false
		}
		rest = after
	}
	return !whole || rest == ""
}
