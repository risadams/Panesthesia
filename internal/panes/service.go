package panes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/risadams/panesthesia/internal/chromium"
)

// Pane is one page, and what it is told about where it is.
type Pane struct {
	ID     int `json:"id"`
	Width  int `json:"width"` // In CSS pixels, as is Height.
	Height int `json:"height"`
	// Whether it has a touch screen, and so no pointer that hovers. A page not made for phones is
	// laid out wider and shrunk to fit, as a phone does.
	Touch  bool   `json:"touch"`
	Scheme string `json:"scheme"` // "light" or "dark". Empty is whatever the system says.
	Motion string `json:"motion"` // "reduce" or "no-preference". Empty is whatever the system says.
	// The browser it says it is: "iphone", "safari", "android", or empty for the one it is. It is
	// drawn by Chromium whatever it says.
	Agent string `json:"agent"`
}

// reference is the panes to begin with. Their sizes are those the performance targets are set for
// (docs/PLAN.md).
var reference = []Pane{
	{ID: 1, Width: 390, Height: 844, Touch: true, Agent: "iphone"},
	{ID: 2, Width: 430, Height: 932, Touch: true, Agent: "iphone"},
	{ID: 3, Width: 768, Height: 1024, Touch: true, Agent: "safari"},
	{ID: 4, Width: 1024, Height: 768},
	{ID: 5, Width: 1280, Height: 800},
	{ID: 6, Width: 1920, Height: 1080},
}

// Service is the panes, as the window uses them. It starts the browser when the panes are first
// asked for.
type Service struct {
	find    func() (chromium.Installed, error)
	profile string
	tell    Tell
	frames  *frames
	sync    following

	questions questions

	known atomic.Value // What the browser's clipboard holds, as far as the app knows.
	sayMu sync.Mutex
	toSay []func() // What the window is still to be told, in order.

	mu        sync.Mutex // Held while the browser starts or stops.
	panes     []Pane
	browser   *chromium.Browser
	pages     map[int]*page
	clipboard *clipboard
}

// page is a pane's page in the browser.
type page struct {
	*chromium.Page
	id      int
	settler *settler
	told    told

	mu            sync.Mutex // Held while the pane or its capture changes, so that two changes never mix.
	pane          Pane
	width, height int     // The size it is shown at, in the screen's pixels. Zero out of sight.
	density       float64 // How many of the screen's pixels make one of the window's.

	// What it was given while following another pane. Only the one that repeats uses these.
	pressed  bool
	drags    bool    // Whether that was on something that is there to be dragged.
	held     *action // A press that a finger will make once it is let go of.
	keysDown map[string]bool

	gesture []action // What a finger is doing in it. Only Input uses this.

	where   whereabouts
	stopped atomic.Bool // Whether its page waits for an answer, and does nothing until then.
	signing signing

	worldMu sync.Mutex
	world   string // The browser's name for where page.js runs in the page that is open.
}

// Tell is what the panes have to say that nobody asked for.
type Tell struct {
	// Copied is called with text that was copied in a pane. The browser's clipboard is its own, so
	// the system's has to be given it.
	Copied func(text string)
	// Asked is called when a pane needs something shown that the browser would open outside the page.
	Asked func(Ask)
	// Questioned is called with what the window should ask, or with no kind once there is nothing.
	Questioned func(Question)
	// ChooseFiles asks for files, and returns none if nothing was chosen. It may take as long as
	// it takes.
	ChooseFiles func(Files) ([]string, error)
	// Went is called when a pane has gone somewhere, or begins or ends loading.
	Went func(Place)
	// Stopped is called when the browser has gone and nobody closed it. Panes starts it again.
	Stopped func()
	// Tipped is called when what the pointer is on has other words to say for itself, or none.
	Tipped func(Tip)
	// Followed is called when what a pane has to say about following another changes.
	Followed func(Note)
}

// NewService returns the panes. They are drawn by the browser that find returns, with its
// profile in the folder named.
func NewService(find func() (chromium.Installed, error), profile string, tell Tell) *Service {
	return &Service{find: find, profile: profile, tell: tell, frames: newFrames(), panes: slices.Clone(reference)}
}

// ServeHTTP serves the panes' pictures.
func (s *Service) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.frames.ServeHTTP(w, r) }

// Panes returns the panes, and starts the browser if it isn't running.
func (s *Service) Panes(ctx context.Context) ([]Pane, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.browser != nil {
		select {
		case <-s.browser.Done():
			s.browser = nil
		default:
			return slices.Clone(s.panes), nil
		}
	}
	installed, err := s.find()
	if err != nil {
		return nil, err
	}
	// The browser is the app's and outlives the call that starts it, so only the wait is ctx's.
	browser, err := chromium.Start(ctx, installed, s.profile)
	if err != nil {
		return nil, err
	}
	pages := map[int]*page{}
	for _, pane := range s.panes {
		opened, err := s.open(ctx, browser, pane)
		if err != nil {
			browser.Close()
			return nil, fmt.Errorf("opening a pane: %w", err)
		}
		pages[pane.ID] = opened
	}
	clipboard, err := newClipboard(ctx, browser, &s.known)
	if err != nil {
		browser.Close()
		return nil, err
	}
	// Six panes would fetch a file six times over.
	err = browser.Call(ctx, "Browser.setDownloadBehavior", map[string]any{"behavior": "deny"}, nil)
	if err == nil {
		err = browser.KeepWindowsShut(ctx)
	}
	if err != nil {
		browser.Close()
		return nil, err
	}
	s.questions.clear()
	s.browser, s.pages, s.clipboard = browser, pages, clipboard
	go func() {
		<-browser.Done()
		s.mu.Lock()
		lost := s.browser == browser
		s.mu.Unlock()
		if lost {
			s.questions.clear()
			s.say(s.tell.Stopped)
		}
	}()
	return slices.Clone(s.panes), nil
}

func (s *Service) open(ctx context.Context, browser *chromium.Browser, pane Pane) (*page, error) {
	opened, err := browser.NewPage(ctx)
	if err != nil {
		return nil, err
	}
	made := &page{Page: opened, id: pane.ID, pane: pane, keysDown: map[string]bool{}}
	made.settler = &settler{
		show:  func(picture []byte) { s.frames.put(pane.ID, picture) },
		still: made.still,
	}
	opened.On("Page.screencastFrame", func(params json.RawMessage) {
		var picture struct {
			Data []byte `json:"data"` // Written as base64, which is how Go reads bytes.
			ID   int    `json:"sessionId"`
			Of   struct {
				Scale float64 `json:"pageScaleFactor"`
			} `json:"metadata"`
		}
		if json.Unmarshal(params, &picture) != nil {
			return
		}
		// The browser sends no more than a couple of pictures ahead of these.
		_ = opened.Send("Page.screencastFrameAck", map[string]any{"sessionId": picture.ID})
		made.told.scale.Store(math.Float64bits(picture.Of.Scale))
		made.settler.stream(picture.Data)
	})
	if err := opened.Call(ctx, "Page.enable", nil, nil); err != nil {
		return nil, err
	}
	if err := made.tellFrames(ctx); err != nil {
		return nil, err
	}
	if err := made.emulate(ctx, pane, browser); err != nil {
		return nil, err
	}
	// Every pane's page is told that it has focus. Without it there is no caret, and a page that
	// asks is told that nobody is there.
	if err := opened.Call(ctx, "Emulation.setFocusEmulationEnabled", map[string]any{"enabled": true}, nil); err != nil {
		return nil, err
	}
	if err := s.prepare(ctx, made); err != nil {
		return nil, err
	}
	if err := s.listen(ctx, made); err != nil {
		return nil, err
	}
	if err := s.watch(ctx, made); err != nil {
		return nil, err
	}
	return made, nil
}

func (s *Service) page(id int) (*page, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if page := s.pages[id]; page != nil {
		return page, nil
	}
	return nil, fmt.Errorf("there is no pane %d", id)
}

// Open goes to an address in every pane, and returns the address in full. It doesn't wait for
// the pages to load.
func (s *Service) Open(ctx context.Context, typed string) (string, error) {
	full, err := address(typed)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	pages := s.pages
	s.mu.Unlock()
	failures := make(chan error, len(pages))
	for _, page := range pages {
		go func() {
			var answer struct {
				Problem string `json:"errorText"`
			}
			err := page.Call(ctx, "Page.navigate", map[string]any{"url": full}, &answer)
			// A second Open while the first is still going ends the first, and isn't a fault.
			// One that wants a name and a password is about to be asked for them.
			if err == nil && answer.Problem != "" && answer.Problem != "net::ERR_ABORTED" && answer.Problem != "net::ERR_INVALID_AUTH_CREDENTIALS" {
				err = failure(answer.Problem, full)
			}
			failures <- err
		}()
	}
	var failed error
	for range pages {
		if err := <-failures; err != nil {
			failed = err // They all fail for the same reason, so one will do.
		}
	}
	return full, failed
}

// Show says how large a pane is on the screen, in the screen's own pixels, and how many of those
// make one of the window's. Zero stops its pictures, for a pane that is out of sight.
func (s *Service) Show(ctx context.Context, id, width, height int, density float64) error {
	page, err := s.page(id)
	if err != nil {
		return err
	}
	page.mu.Lock()
	defer page.mu.Unlock()
	if width == page.width && height == page.height && density == page.density {
		return nil
	}
	if page.width > 0 {
		if err := page.Call(ctx, "Page.stopScreencast", nil, nil); err != nil {
			return err
		}
		page.settler.stop()
		page.width, page.height = 0, 0
	}
	if width <= 0 || height <= 0 {
		return nil
	}
	page.width, page.height, page.density = width, height, density
	if err := page.stream(ctx); err != nil {
		page.width, page.height = 0, 0
		return err
	}
	page.settler.again()
	return nil
}

// stream starts the browser sending pictures as the page changes. They are at normal density,
// however dense the screen is: at double density they are four times the size, and six panes
// scroll at under half the speed (ADR 0002). What makes a pane sharp is still, once it settles.
func (p *page) stream(ctx context.Context) error {
	normal := func(pixels, most int) int {
		return min(max(1, int(math.Round(float64(pixels)/max(1, p.density)))), most)
	}
	width, height := normal(p.width, p.pane.Width), normal(p.height, p.pane.Height)
	for {
		err := p.Call(ctx, "Page.startScreencast",
			map[string]any{"format": "jpeg", "quality": 85, "maxWidth": width, "maxHeight": height}, nil)
		// For a moment while a page is opening, the browser has nothing to capture and says no.
		var refusal *chromium.Error
		if !errors.As(err, &refusal) {
			return err
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(20 * time.Millisecond):
		}
	}
}

// still draws the pane once at exactly the size it is shown, as sharp as the screen allows. The
// page can't tell: its own size, density and scroll position stay as they were.
func (p *page) still(ctx context.Context) ([]byte, error) {
	p.mu.Lock()
	width, pane := p.width, p.pane
	p.mu.Unlock()
	if width == 0 {
		return nil, nil
	}
	var metrics struct {
		View struct {
			X     float64 `json:"pageX"`
			Y     float64 `json:"pageY"`
			Scale float64 `json:"scale"`
		} `json:"cssVisualViewport"`
	}
	if err := p.Call(ctx, "Page.getLayoutMetrics", nil, &metrics); err != nil {
		return nil, err
	}
	shrunk := metrics.View.Scale
	if shrunk <= 0 {
		shrunk = 1
	}
	var picture struct {
		Data []byte `json:"data"`
	}
	err := p.Call(ctx, "Page.captureScreenshot", map[string]any{
		"format":           "png",
		"optimizeForSpeed": true, // A little larger, and half the time.
		"clip": map[string]any{
			"x": metrics.View.X, "y": metrics.View.Y, "width": float64(pane.Width) / shrunk, "height": float64(pane.Height) / shrunk,
			"scale": float64(width) / float64(pane.Width) * shrunk,
		},
	}, &picture)
	return picture.Data, err
}

// ServiceShutdown stops the browser when the app quits.
func (s *Service) ServiceShutdown() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.browser != nil {
		s.browser.Close()
		s.browser = nil
	}
	return nil
}
