package panes

import (
	"bytes"
	"context"
	"errors"
	"image/png"
	"math"
	"os"
)

// Shot is a picture of a pane, to be copied or drawn on. The window gets it from /frames?shot= and the
// number.
type Shot struct {
	Number uint64 `json:"number"`
	Width  int    `json:"width"` // In the page's pixels.
	Height int    `json:"height"`
}

var (
	errNoneSeen   = errors.New("nothing is picked that shows in this pane")
	errNotPicture = errors.New("that isn't a picture")
)

// Shoot takes a picture of what a pane shows, or of all of the element that is picked. It is as sharp as
// the screen that the window is on, which has density pixels for each of the page's.
func (s *Service) Shoot(ctx context.Context, id int, element bool, density float64) (Shot, error) {
	page, err := s.page(id)
	if err != nil {
		return Shot{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, picturing)
	defer cancel()
	// This is also what finds a page that would never give its picture.
	var picked struct {
		Box Box `json:"box"`
	}
	if err := page.inWorld(ctx, "framed", &picked); err != nil {
		return Shot{}, err
	}
	box := picked.Box
	if element && (box.Width < 1 || box.Height < 1) {
		return Shot{}, errNoneSeen
	}
	page.mu.Lock()
	pane := page.pane
	page.mu.Unlock()
	if !element {
		box = Box{Width: float64(pane.Width), Height: float64(pane.Height)}
	}
	density = min(max(density, 1), 3)
	if math.IsNaN(density) {
		density = 1
	}
	box.Width, box.Height = math.Min(box.Width, atOnce/density), math.Min(box.Height, atOnce/density)
	beyond := box.X < 0 || box.Y < 0 || box.X+box.Width > float64(pane.Width) || box.Y+box.Height > float64(pane.Height)
	data, err := page.captureAs(ctx, map[string]any{"format": "png", "captureBeyondViewport": beyond}, func(seen view) map[string]any {
		return map[string]any{
			"x": seen.X + box.X/seen.Scale, "y": seen.Y + box.Y/seen.Scale, "width": box.Width / seen.Scale, "height": box.Height / seen.Scale,
			"scale": density * seen.Scale,
		}
	})
	if err != nil {
		return Shot{}, err
	}
	return Shot{Number: s.shot.put(data), Width: int(math.Round(box.Width)), Height: int(math.Round(box.Height))}, nil
}

// SaveShot saves a picture that the window has drawn on, wherever the user wants it. It returns false if
// there is no wish to.
func (s *Service) SaveShot(id int, data []byte) (bool, error) {
	size, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return false, errNotPicture
	}
	_, places := s.Each()
	to, err := s.tell.Save(pictureName(places[id].Address, Pane{Width: size.Width, Height: size.Height}))
	if err != nil || to == "" {
		return false, err
	}
	return true, os.WriteFile(to, data, 0o644) //nolint:gosec // It is the user's own file, like any other.
}
