package panes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/risadams/panesthesia/internal/chromium"
)

// Pane is one page, at one size.
type Pane struct {
	ID     int `json:"id"`
	Width  int `json:"width"` // In CSS pixels, as is Height.
	Height int `json:"height"`
}

// reference is the six sizes the performance targets are set for (docs/PLAN.md).
var reference = []Pane{{1, 390, 844}, {2, 430, 932}, {3, 768, 1024}, {4, 1024, 768}, {5, 1280, 800}, {6, 1920, 1080}}

// Service is the panes, as the window uses them. It starts the browser when the panes are first
// asked for.
type Service struct {
	find    func() (chromium.Installed, error)
	profile string
	frames  *frames

	mu      sync.Mutex // Held while the browser starts or stops.
	browser *chromium.Browser
	pages   map[int]*page
}

// page is a pane's page in the browser.
type page struct {
	*chromium.Page
	pane    Pane
	settler *settler

	mu            sync.Mutex // Held while the capture changes, so that two changes never mix.
	width, height int        // The size it is shown at, in the screen's pixels. Zero out of sight.
	density       float64    // How many of the screen's pixels make one of the window's.
}

// NewService returns the panes. They are drawn by the browser that find returns, with its
// profile in the folder named.
func NewService(find func() (chromium.Installed, error), profile string) *Service {
	return &Service{find: find, profile: profile, frames: newFrames()}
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
			return reference, nil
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
	for _, pane := range reference {
		opened, err := s.open(ctx, browser, pane)
		if err != nil {
			browser.Close()
			return nil, fmt.Errorf("opening a pane: %w", err)
		}
		pages[pane.ID] = opened
	}
	s.browser, s.pages = browser, pages
	return reference, nil
}

func (s *Service) open(ctx context.Context, browser *chromium.Browser, pane Pane) (*page, error) {
	opened, err := browser.NewPage(ctx)
	if err != nil {
		return nil, err
	}
	made := &page{Page: opened, pane: pane}
	made.settler = &settler{
		show:  func(picture []byte) { s.frames.put(pane.ID, picture) },
		still: made.still,
	}
	opened.On("Page.screencastFrame", func(params json.RawMessage) {
		var picture struct {
			Data []byte `json:"data"` // Written as base64, which is how Go reads bytes.
			ID   int    `json:"sessionId"`
		}
		if json.Unmarshal(params, &picture) != nil {
			return
		}
		// The browser sends no more than a couple of pictures ahead of these.
		_ = opened.Send("Page.screencastFrameAck", map[string]any{"sessionId": picture.ID})
		made.settler.stream(picture.Data)
	})
	if err := opened.Call(ctx, "Page.enable", nil, nil); err != nil {
		return nil, err
	}
	err = opened.Call(ctx, "Emulation.setDeviceMetricsOverride",
		map[string]any{"width": pane.Width, "height": pane.Height, "deviceScaleFactor": 1, "mobile": false}, nil)
	if err != nil {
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
			if err == nil && answer.Problem != "" && answer.Problem != "net::ERR_ABORTED" {
				err = fmt.Errorf("the page didn't open (%s)", answer.Problem)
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
	width := p.width
	p.mu.Unlock()
	if width == 0 {
		return nil, nil
	}
	var metrics struct {
		View struct {
			X float64 `json:"pageX"`
			Y float64 `json:"pageY"`
		} `json:"cssVisualViewport"`
	}
	if err := p.Call(ctx, "Page.getLayoutMetrics", nil, &metrics); err != nil {
		return nil, err
	}
	var picture struct {
		Data []byte `json:"data"`
	}
	err := p.Call(ctx, "Page.captureScreenshot", map[string]any{
		"format":           "png",
		"optimizeForSpeed": true, // A little larger, and half the time.
		"clip": map[string]any{
			"x": metrics.View.X, "y": metrics.View.Y, "width": p.pane.Width, "height": p.pane.Height,
			"scale": float64(width) / float64(p.pane.Width),
		},
	}, &picture)
	return picture.Data, err
}

// Event is something the pointer did in a pane. X and Y are in the pane's CSS pixels.
type Event struct {
	Kind   string  `json:"kind"` // "move", "press", "release" or "wheel".
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Button string  `json:"button,omitempty"` // "left", "middle" or "right".
	Held   int     `json:"held,omitempty"`   // The buttons held down, as a DOM event's buttons.
	Clicks int     `json:"clicks,omitempty"` // 2 for the second press of a double click.
	Keys   int     `json:"keys,omitempty"`   // Alt 1, Control 2, Meta 4, Shift 8.
	DeltaX float64 `json:"deltaX,omitempty"`
	DeltaY float64 `json:"deltaY,omitempty"`
}

var kinds = map[string]string{"move": "mouseMoved", "press": "mousePressed", "release": "mouseReleased", "wheel": "mouseWheel"}

// Point passes on what the pointer did in a pane, in order. The window sends one batch at a time:
// two calls at once could swap a press and its release.
func (s *Service) Point(id int, events []Event) error {
	page, err := s.page(id)
	if err != nil {
		return err
	}
	page.settler.touch()
	for _, event := range events {
		kind := kinds[event.Kind]
		if kind == "" {
			return fmt.Errorf("a pointer can't %q", event.Kind)
		}
		params := map[string]any{"type": kind, "x": event.X, "y": event.Y, "buttons": event.Held, "modifiers": event.Keys}
		if event.Button != "" {
			params["button"], params["clickCount"] = event.Button, event.Clicks
		}
		if event.Kind == "wheel" {
			params["deltaX"], params["deltaY"] = event.DeltaX, event.DeltaY
		}
		if err := page.Send("Input.dispatchMouseEvent", params); err != nil {
			return err
		}
	}
	return nil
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
