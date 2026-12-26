package panes

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTheColourAtAPoint(t *testing.T) {
	ctx, s, _ := running(t)
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		viewport := `<meta name="viewport" content="width=device-width">`
		if r.URL.Path == "/old" {
			viewport = "" // It is shown smaller on a phone.
		}
		_, _ = w.Write([]byte(`<!doctype html>` + viewport + `<style>body { margin: 0; height: 3000px; background: #12a45f }
div { position: absolute; inset: 0 50% auto 0; height: 50vh; background: rgb(200 16 64) } p { position: absolute; top: 1500px; margin: 0; width: 100%; height: 600px; background: #00f }</style><div></div><p></p>`))
	}))
	defer site.Close()
	for _, path := range []string{"/", "/old"} { // On a desktop the scrollbar takes some of the width.
		if _, err := s.Open(ctx, site.URL+path); err != nil {
			t.Fatal(err)
		}
		s.Settle(ctx)
		for _, id := range []int{1, 5} {
			size := s.pages[id].pane
			for _, one := range []struct {
				x, y float64
				want string
			}{{3.4, 3.7, "#c81040"}, {float64(size.Width) - 20, 3, "#12a45f"}, {float64(size.Width)/2 - 12, 20, "#c81040"}} {
				if got, err := s.ColourAt(ctx, id, one.x, one.y); err != nil || got != one.want {
					t.Errorf("%s: pane %d has %s at %v, %v, not %s: %v", path, id, got, one.x, one.y, one.want, err)
				}
			}
		}
	}
	ask(ctx, t, s, 5, "scrollTo({ top: 1500, behavior: 'instant' })")
	if got, err := s.ColourAt(ctx, 5, 10, 10); err != nil || got != "#0000ff" {
		t.Errorf("scrolled, it has %s: %v", got, err)
	}
}
