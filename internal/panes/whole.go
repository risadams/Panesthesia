package panes

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

// Saved is what came of saving pictures of whole pages.
type Saved struct {
	Files int  `json:"files"`
	Cut   bool `json:"cut"`  // Whether a page went on after the end of its picture.
	Left  int  `json:"left"` // How many panes had no page that could be pictured.
}

const (
	// The browser draws no more than 16384 pixels at once. Below that it starts from the top again,
	// and says nothing.
	atOnce     = 8000
	mostPixels = 80_000_000 // Four bytes each, for as long as a picture is put together.
	picturing  = time.Minute
)

var errMoved = errors.New("another page came while the picture was taken")

// SavePages saves a picture of a pane's whole page, from top to bottom, wherever the user wants it. With
// no pane, which is zero, it saves one of every pane that is awake. The pages are left as they were.
func (s *Service) SavePages(ctx context.Context, id int) (Saved, error) {
	panes, places := s.Each()
	type picture struct {
		name string
		data []byte
	}
	var saved Saved
	var all []picture
	var failed error
	for _, pane := range panes {
		if (id != 0 && pane.ID != id) || (id == 0 && s.Sleeps(pane.ID)) {
			continue
		}
		page, err := s.page(pane.ID)
		if err != nil {
			continue
		}
		data, cut, err := page.whole(ctx)
		if err != nil {
			saved.Left++
			failed = err
			continue
		}
		saved.Cut = saved.Cut || cut
		all = append(all, picture{pictureName(places[pane.ID].Address, pane), data})
	}
	if len(all) == 0 {
		if failed == nil {
			failed = fmt.Errorf("there is no pane %d", id)
		}
		return saved, failed
	}
	if id != 0 {
		to, err := s.tell.Save(all[0].name)
		if err != nil || to == "" {
			return Saved{}, err
		}
		// Whoever chose the name has been asked about a file that has it already.
		if err := os.WriteFile(to, all[0].data, 0o644); err != nil { //nolint:gosec // It is the user's own file, like any other.
			return Saved{}, err
		}
		saved.Files = 1
		return saved, nil
	}
	folder, err := s.tell.Save("")
	if err != nil || folder == "" {
		return Saved{}, err
	}
	for _, one := range all {
		if err := saveNew(folder, one.name, one.data); err != nil {
			return saved, err
		}
		saved.Files++
	}
	return saved, nil
}

// longestReport is far more than a look at any page comes to.
const longestReport = 16 << 20

// SaveReport saves what was found on a page, as text, wherever the user wants it. It reports whether it
// was saved: nobody has to choose a place.
func (s *Service) SaveReport(address, text string) (bool, error) {
	if len(text) > longestReport {
		return false, errors.New("the report is too long to save")
	}
	to, err := s.tell.Save(nameOf(address) + ".md")
	if err != nil || to == "" {
		return false, err
	}
	return true, os.WriteFile(to, []byte(text), 0o644) //nolint:gosec // It is the user's own file, like any other.
}

// saveNew writes a file, under another name if there is one with that name.
func saveNew(folder, name string, data []byte) error {
	base := strings.TrimSuffix(name, ".png")
	for again := 1; ; again++ {
		file, err := os.OpenFile(filepath.Join(folder, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644) //nolint:gosec // As above.
		if errors.Is(err, os.ErrExist) && again < 1000 {
			name = fmt.Sprintf("%s (%d).png", base, again+1)
			continue
		}
		if err != nil {
			return err
		}
		_, err = file.Write(data)
		return errors.Join(err, file.Close())
	}
}

// pictureName names the picture of a page.
func pictureName(address string, pane Pane) string {
	return fmt.Sprintf("%s %dx%d.png", nameOf(address), pane.Width, pane.Height)
}

// nameOf is what a file about a page is called, without what kind it is. No part of an address that a
// system could take for a path is in it.
func nameOf(address string) string {
	name := "page"
	if at := web(address); at != nil {
		name = at.Hostname() + at.Path
	}
	name = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '.' || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, name)
	if runes := []rune(name); len(runes) > 80 {
		name = string(runes[:80])
	}
	name = strings.Trim(name, "-.")
	if name == "" {
		name = "page"
	}
	return name
}

// whole draws all of a pane's page as a PNG, and says whether it had to end before the page does.
func (p *page) whole(ctx context.Context) (data []byte, cut bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, picturing)
	defer cancel()
	var posed bool
	defer func() {
		// Whatever went wrong, the page goes back to where it was.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), describing)
		defer cancel()
		if back := p.inWorld(ctx, "pose", &posed, false); err == nil && (back != nil || !posed) {
			err = errMoved
		}
	}()
	if err := p.inWorld(ctx, "pose", &posed, true); err != nil {
		return nil, false, err
	}
	var metrics struct {
		All struct {
			Width  float64 `json:"width"`
			Height float64 `json:"height"`
		} `json:"cssContentSize"`
		Seen view `json:"cssVisualViewport"`
	}
	if err := p.Call(ctx, "Page.getLayoutMetrics", nil, &metrics); err != nil {
		return nil, false, err
	}
	// A page that wasn't made for phones is shown smaller on one. One that is zoomed into isn't larger.
	scale := metrics.Seen.Scale
	if scale <= 0 || scale > 1 || math.IsNaN(scale) {
		scale = 1
	}
	width, height := math.Min(metrics.All.Width, atOnce/scale), metrics.All.Height
	if width < 1 || height < 1 {
		return nil, false, errMissing
	}
	if most := mostPixels / (width * scale * scale); height > most {
		height, cut = most, true
	}
	cut = cut || width < metrics.All.Width

	slice := math.Floor(atOnce / scale)
	var together *image.NRGBA
	for from := 0.0; from < height; from += slice {
		part, err := p.captureAs(ctx, map[string]any{"format": "png", "captureBeyondViewport": true}, func(view) map[string]any {
			return map[string]any{"x": 0, "y": from, "width": width, "height": math.Min(slice, height-from), "scale": scale}
		})
		if err != nil {
			return nil, false, err
		}
		if height <= slice {
			return part, cut, nil
		}
		drawn, err := png.Decode(bytes.NewReader(part))
		if err != nil {
			return nil, false, fmt.Errorf("reading a picture: %w", err)
		}
		if together == nil {
			together = image.NewNRGBA(image.Rect(0, 0, drawn.Bounds().Dx(), int(math.Ceil(height*scale))))
		}
		at := image.Pt(0, int(math.Round(from*scale)))
		draw.Draw(together, drawn.Bounds().Add(at), drawn, image.Point{}, draw.Src)
	}
	var file bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&file, together); err != nil {
		return nil, false, err
	}
	return file.Bytes(), cut, nil
}
