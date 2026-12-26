package panes

import (
	"fmt"
	"image"
	"strings"
	"testing"
)

// A page asks for the pictures that its screen has the pixels for. What the window is sent of it stays
// as large as it was.
func TestAPaneHasTheDensityOfItsDevice(t *testing.T) {
	ctx, s, site := running(t)
	if _, err := s.Open(ctx, site+"/text"); err != nil {
		t.Fatal(err)
	}
	pane := reference[0]
	for _, density := range []float64{0, 1.5, 3} {
		pane.Density = density
		if err := s.Change(ctx, pane); err != nil {
			t.Fatal(err)
		}
		want := fmt.Sprintf(`"%v,390,true"`, max(1, density))
		eventually(ctx, t, "the page is told "+want, func() bool {
			return ask(ctx, t, s, 1, "[devicePixelRatio, innerWidth, matchMedia(`(resolution: ${devicePixelRatio}dppx)`).matches].join()") == want
		})
		ready(ctx, t, s, 1, "/text")
		number := uint32(0)
		for _, scale := range []float64{0.5, 2} {
			if err := s.Show(ctx, 1, int(390*scale), int(844*scale), 1); err != nil {
				t.Fatal(err)
			}
			var picture image.Image
			eventually(ctx, t, "a sharp picture of the size it is shown at", func() bool {
				picture, number = sharpOf(ctx, t, s, 1, number)
				return picture.Bounds().Dx() == int(390*scale)
			})
			if got := picture.Bounds().Dy(); got != int(844*scale) {
				t.Errorf("at density %v and %v its picture is %d high", density, scale, got)
			}
		}
		page, _ := s.page(1)
		data, _, err := page.whole(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if whole, _, err := image.DecodeConfig(strings.NewReader(string(data))); err != nil || whole.Width != 390 {
			t.Errorf("at density %v all of the page is %d wide (%v)", density, whole.Width, err)
		}
	}
	for density, file := range map[float64]string{1: "/one.png", 3: "/three.png"} {
		pane.Density = density
		if err := s.Change(ctx, pane); err != nil {
			t.Fatal(err)
		}
		eventually(ctx, t, "the page asks for "+file, func() bool {
			ready(ctx, t, s, 1, "/text")
			ask(ctx, t, s, 1, `window.sharp ??= Object.assign(document.createElement('img'), { srcset: '/one.png 1x, /two.png 2x, /three.png 3x' }); 0`)
			return strings.HasSuffix(ask(ctx, t, s, 1, "sharp.currentSrc"), file+`"`)
		})
	}
	for _, density := range []float64{0.5, 5, -1} {
		pane.Density = density
		if err := s.Change(ctx, pane); err == nil {
			t.Errorf("a density of %v was accepted", density)
		}
	}
}
