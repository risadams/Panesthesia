package panes

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math"
	"net/url"
	"slices"
	"sync"
	"time"
)

// Reading is what a pane's page says about itself. All of it but Pane and Problem is the page's
// words, or anyone's that it shows.
type Reading struct {
	Pane    Pane
	Address string
	Problem string // Why it couldn't be read, if it couldn't.

	Title  string   `json:"title"`
	Lines  []string `json:"lines"` // Its parts from top to bottom, indented by a space for each one they are in.
	Left   int      `json:"left"`  // How many there was no room for.
	Found  int      `json:"found"` // How many the selector finds, if one was given.
	Width  int      `json:"width"` // The room it has, and
	Wide   int      `json:"wide"`  // how wide it is. More than its room scrolls sideways.
	Tall   int      `json:"tall"`
	Down   int      `json:"down"` // How far it is scrolled.
	Refuse string   `json:"problem"`
}

var (
	errSelector = errors.New("that isn't a CSS selector")
	errEarly    = errors.New("the page has nothing in it yet. Try again in a moment")
	errMissing  = errors.New("nothing that shows has that selector")
)

// Address returns a typed address in full, or an error if it is none.
func Address(typed string) (string, error) { return address(typed) }

// Site returns the site that an address is on: its scheme, host and port.
func Site(address string) string {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Host == "" {
		return ""
	}
	return parsed.Scheme + "://" + parsed.Host
}

// Each returns the panes as they are shown now, and where each one is.
//
//wails:ignore
func (s *Service) Each() ([]Pane, map[int]Place) {
	s.mu.Lock()
	pages := s.pages
	s.mu.Unlock()
	for _, page := range pages {
		page.where.located() // What an agent may do depends on it.
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	places := map[int]Place{}
	for id, page := range s.pages {
		page.where.mu.Lock()
		places[id] = page.where.last
		page.where.mu.Unlock()
	}
	all := slices.Clone(s.panes)
	for i := range all {
		all[i] = s.focus.stretched(all[i])
	}
	return all, places
}

// Settle waits until no pane that is awake is loading, or until ctx is done.
//
//wails:ignore
func (s *Service) Settle(ctx context.Context) {
	for {
		busy := false
		for _, page := range s.awake() {
			busy = busy || page.where.loading.Load() || !page.where.known()
		}
		if !busy {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(30 * time.Millisecond):
		}
	}
}

// known reports whether the last Place is up to date.
func (w *whereabouts) known() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return !w.busy
}

// Read reads a pane's page, or what a selector finds in it, in at most room characters.
//
//wails:ignore
func (s *Service) Read(ctx context.Context, id int, selector string, room int) (Reading, error) {
	page, err := s.page(id)
	if err != nil {
		return Reading{}, err
	}
	var reading Reading
	for until := time.Now().Add(describing); ; {
		if err := page.inWorld(ctx, "read", &reading, selector, room); err != nil {
			return Reading{}, err
		}
		if reading.Refuse != "early" {
			break
		}
		if time.Now().After(until) {
			return Reading{}, errEarly
		}
		time.Sleep(30 * time.Millisecond)
	}
	if reading.Refuse != "" {
		return Reading{}, errSelector
	}
	panes, places := s.Each()
	at := slices.IndexFunc(panes, func(pane Pane) bool { return pane.ID == id })
	if at < 0 {
		return Reading{}, fmt.Errorf("there is no pane %d", id) // It was removed meanwhile.
	}
	reading.Pane = panes[at]
	reading.Address = places[id].Address
	return reading, nil
}

// Picture returns what a pane shows as a JPEG, with a pixel for each of the page's. If a selector
// is given, the first thing it finds is scrolled into sight first.
//
//wails:ignore
func (s *Service) Picture(ctx context.Context, id int, selector string) ([]byte, error) {
	page, err := s.page(id)
	if err != nil {
		return nil, err
	}
	var brought struct {
		Problem string `json:"problem"`
	}
	// This is also what finds a page that has crashed or waits for an answer, which would never
	// give its picture.
	if selector == "" {
		var origin string
		err = page.inWorld(ctx, "site", &origin)
	} else {
		err = page.inWorld(ctx, "bring", &brought, selector)
	}
	switch {
	case err != nil:
		return nil, err
	case brought.Problem == "selector":
		return nil, errSelector
	case brought.Problem != "":
		return nil, errMissing
	}
	page.mu.Lock()
	pane := page.pane
	page.mu.Unlock()
	return page.capture(ctx, pane, 1, map[string]any{"format": "jpeg", "quality": 80})
}

// drawing is what goes on while a pane is captured.
type drawing struct {
	one sync.Mutex // Held while a picture is taken. The browser scales the page for it, so two would mix.

	mu     sync.Mutex
	cancel context.CancelFunc // Gives up the picture being taken, if one is.
	size   setting            // What the page was last told of its size,
	late   bool               // and whether that was while a picture was being taken.
	wrong  int                // How many pictures in a row were of another size.
}

// fits says whether the stream is of a page at the size that it is to have, given the size that the
// browser says it drew. DevTools are given another when they open, behind everyone's back, and their
// page never knows. Then the browser is told again. This only sends, because it is called for what the
// browser says.
func (p *page) fits(width, height float64) bool {
	p.drawing.mu.Lock()
	defer p.drawing.mu.Unlock()
	size := p.drawing.size
	if size.params["width"] == int(math.Round(width)) && size.params["height"] == int(math.Round(height)) {
		p.drawing.wrong = 0
		return true
	}
	if p.drawing.cancel != nil {
		return false // The sharp picture that is being taken has a size of its own, and takes its place.
	}
	const enough = 50 // Whatever it is, saying it more often doesn't help.
	if p.drawing.wrong++; p.drawing.wrong > enough {
		return true
	}
	_ = p.Send(size.method, size.params)
	return false
}

// interrupted says that another page has come. If a picture was being taken of the one before, the
// browser may have lost it, and left the new page scaled as it was for the picture.
func (p *page) interrupted() {
	p.drawing.mu.Lock()
	defer p.drawing.mu.Unlock()
	if p.drawing.cancel == nil {
		return
	}
	p.drawing.cancel()
	p.drawing.cancel = nil
	_ = p.Send(p.drawing.size.method, p.drawing.size.params)
}

// capture draws what a pane shows, at scale times its size. The page can't tell.
func (p *page) capture(ctx context.Context, pane Pane, scale float64, as map[string]any) ([]byte, error) {
	return p.captureAs(ctx, as, func(seen view) map[string]any {
		return map[string]any{
			"x": seen.X, "y": seen.Y, "width": float64(pane.Width) / seen.Scale, "height": float64(pane.Height) / seen.Scale,
			"scale": scale * seen.Scale,
		}
	})
}

// view is what a pane shows of its page: from where, in the page's CSS pixels, and how much smaller.
type view struct {
	X     float64 `json:"pageX"`
	Y     float64 `json:"pageY"`
	Scale float64 `json:"scale"`
}

// captureAs draws the part of a page that clip chooses.
func (p *page) captureAs(ctx context.Context, as map[string]any, clip func(seen view) map[string]any) ([]byte, error) {
	p.drawing.one.Lock()
	defer p.drawing.one.Unlock()
	for {
		once, cancel := context.WithCancel(ctx)
		p.drawing.mu.Lock()
		p.drawing.cancel = cancel
		p.drawing.mu.Unlock()
		data, err := p.captureOnce(once, as, clip)
		again := once.Err() != nil && ctx.Err() == nil
		p.drawing.mu.Lock()
		p.drawing.cancel = nil
		if p.drawing.late {
			// The browser has put back the size that it had when the picture was begun.
			_ = p.Send(p.drawing.size.method, p.drawing.size.params)
			p.drawing.late = false
		}
		p.drawing.mu.Unlock()
		cancel()
		if !again {
			return data, err
		}
	}
}

func (p *page) captureOnce(ctx context.Context, as map[string]any, clip func(seen view) map[string]any) ([]byte, error) {
	var metrics struct {
		View view `json:"cssVisualViewport"`
	}
	if err := p.Call(ctx, "Page.getLayoutMetrics", nil, &metrics); err != nil {
		return nil, err
	}
	if metrics.View.Scale <= 0 || math.IsNaN(metrics.View.Scale) {
		metrics.View.Scale = 1
	}
	area := clip(metrics.View)
	// The browser draws as many pixels as the page is told that its screen has.
	area["scale"] = area["scale"].(float64) / p.told.density()
	as["clip"] = area
	var picture struct {
		Data string `json:"data"`
	}
	if err := p.Call(ctx, "Page.captureScreenshot", as, &picture); err != nil {
		return nil, err
	}
	data, err := base64.StdEncoding.DecodeString(picture.Data)
	if err != nil {
		return nil, fmt.Errorf("reading a picture: %w", err)
	}
	return data, nil
}

// Pane returns a pane as it is set, whatever size it is shown at.
//
//wails:ignore
func (s *Service) Pane(id int) (Pane, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	at := slices.IndexFunc(s.panes, func(pane Pane) bool { return pane.ID == id })
	if at < 0 {
		return Pane{}, false
	}
	return s.panes[at], true
}

// again is how often a page is asked whether what is waited for is there.
const again = 100 * time.Millisecond

// Wait returns once something shows in a pane, or no longer does: what a selector finds, some words, or
// those words in it. Until then the page may go elsewhere, or load again.
//
//wails:ignore
func (s *Service) Wait(ctx context.Context, id int, selector, text string, gone bool) error {
	for {
		page, err := s.page(id)
		if err != nil {
			return err
		}
		var got struct {
			Problem string `json:"problem"`
			Shows   bool   `json:"shows"`
		}
		err = page.inWorld(ctx, "shows", &got, selector, text)
		switch {
		case ctx.Err() != nil:
			return ctx.Err()
		case errors.Is(err, errCrashed), errors.Is(err, errStopped):
			return err
		case err == nil && got.Problem != "":
			return errSelector
		case err == nil && got.Shows != gone && !page.where.loading.Load():
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(again):
		}
	}
}

const (
	partTall  = 1600 // How high each part of a whole page is, in the picture's pixels.
	mostWhole = 8
)

// PictureWhole returns a pane's page from top to bottom as JPEGs, each a part of it, and says whether the
// page goes on after them. The page is left as it was.
//
//wails:ignore
func (s *Service) PictureWhole(ctx context.Context, id int) (parts [][]byte, cut bool, err error) {
	page, err := s.page(id)
	if err != nil {
		return nil, false, err
	}
	data, cut, err := page.whole(ctx)
	if err != nil {
		return nil, false, err
	}
	all, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, false, fmt.Errorf("reading a picture: %w", err)
	}
	size := all.Bounds()
	for top := size.Min.Y; top < size.Max.Y; top += partTall {
		if len(parts) == mostWhole {
			return parts, true, nil
		}
		part := image.NewRGBA(image.Rect(0, 0, size.Dx(), min(partTall, size.Max.Y-top)))
		draw.Draw(part, part.Bounds(), all, image.Pt(size.Min.X, top), draw.Src)
		var file bytes.Buffer
		if err := jpeg.Encode(&file, part, &jpeg.Options{Quality: 80}); err != nil {
			return nil, false, err
		}
		parts = append(parts, file.Bytes())
	}
	return parts, cut, nil
}
