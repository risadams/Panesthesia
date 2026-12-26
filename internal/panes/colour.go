package panes

import (
	"bytes"
	"context"
	"fmt"
	"image/color"
	"image/png"
	"math"
)

// ColourAt returns the colour that a pane shows at a point, in the pane's pixels, as #rrggbb. It is
// read from the page as it is drawn at its own size, and not from the window's smaller picture of it.
func (s *Service) ColourAt(ctx context.Context, id int, x, y float64) (string, error) {
	page, err := s.page(id)
	if err != nil {
		return "", err
	}
	if page.where.crashed.Load() {
		return "", errCrashed
	}
	if page.stopped.Load() {
		return "", errStopped
	}
	ctx, cancel := context.WithTimeout(ctx, describing)
	defer cancel()
	drawn, err := page.captureAs(ctx, map[string]any{"format": "png"}, func(seen view) map[string]any {
		return map[string]any{"x": seen.X + math.Floor(x)/seen.Scale, "y": seen.Y + math.Floor(y)/seen.Scale, "width": 1 / seen.Scale, "height": 1 / seen.Scale, "scale": seen.Scale}
	})
	if err != nil {
		return "", err
	}
	picture, err := png.Decode(bytes.NewReader(drawn))
	if err != nil {
		return "", fmt.Errorf("reading a picture: %w", err)
	}
	of := color.NRGBAModel.Convert(picture.At(picture.Bounds().Min.X, picture.Bounds().Min.Y)).(color.NRGBA)
	return fmt.Sprintf("#%02x%02x%02x", of.R, of.G, of.B), nil
}
