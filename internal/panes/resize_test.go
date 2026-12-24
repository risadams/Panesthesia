package panes

import (
	"bytes"
	"image"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The window asks for other sizes in quick succession while it is being laid out, and an address
// may be opened in the middle of that.
func TestAPaneIsDrawnWholeWhateverWasGoingOn(t *testing.T) {
	ctx, s, _ := running(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><meta name="viewport" content="width=device-width"><style>html { background: #008000 }</style>`))
	}))
	defer server.Close()
	whole := func(id int, width int) (string, bool) {
		s.frames.mu.Lock()
		data := s.frames.newest[id].data
		s.frames.mu.Unlock()
		picture, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return "no picture", false
		}
		size := picture.Bounds()
		for _, x := range []int{2, size.Dx() / 2, size.Dx() - 3} {
			for _, y := range []int{2, size.Dy() / 2, size.Dy() - 3} {
				if r, g, b, _ := picture.At(x, y).RGBA(); r>>8 > 20 || g>>8 < 100 || b>>8 > 20 {
					return size.String() + " isn't green all over", false
				}
			}
		}
		return size.String(), size.Dx() == width
	}
	// Each address is on another site than the last, so that the browser starts another process for
	// it, and a sharp picture is being taken about when it does.
	sites := []string{server.URL, strings.Replace(server.URL, "127.0.0.1", "localhost", 1)}
	for round := range 10 {
		zoom := 0.2 + 0.1*float64(round%3)
		for _, pane := range reference {
			if err := s.Show(ctx, pane.ID, int(float64(pane.Width)*zoom), int(float64(pane.Height)*zoom), 1); err != nil {
				t.Fatal(err)
			}
		}
		time.Sleep(time.Duration(130+12*round) * time.Millisecond)
		if _, err := s.Open(ctx, sites[round%2]); err != nil {
			t.Fatal(err)
		}
		time.Sleep(1200 * time.Millisecond)
		for _, pane := range reference {
			if got, ok := whole(pane.ID, int(float64(pane.Width)*zoom)); !ok {
				t.Errorf("round %d, pane %d at %.2f: %s", round, pane.ID, zoom, got)
			}
		}
	}
}

// A sharp picture has the browser scale the page, and put back what it was. A pane that is made
// another size meanwhile has to be that size afterwards.
func TestAPaneHasItsNewSizeWhateverWasBeingDrawn(t *testing.T) {
	ctx, s, at := running(t)
	if _, err := s.Open(ctx, at+"/pictures"); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	if err := s.Show(ctx, 6, 960, 540, 1); err != nil {
		t.Fatal(err)
	}
	page := s.pages[6]
	for round := range 24 {
		done := make(chan error)
		page.mu.Lock()
		pane := page.pane
		page.mu.Unlock()
		go func() {
			_, err := page.capture(ctx, pane, 0.5, map[string]any{"format": "png"})
			done <- err
		}()
		time.Sleep(time.Duration(3*round) * time.Millisecond)
		width := 1200 + 10*round
		if err := s.Change(ctx, Pane{ID: 6, Width: width, Height: 900}); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if got, want := ask(ctx, t, s, 6, "innerWidth"), strconv.Itoa(width); got != want {
			t.Errorf("round %d: the page is %s wide, not %s", round, got, want)
		}
	}
}
