package panes

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestWhereAMediaQueryTurns(t *testing.T) {
	for query, want := range map[string][]int{
		"(min-width: 640px)":                               {640},
		"(max-width: 639px)":                               {640},
		"(max-width: 639.98px)":                            {640},
		"(max-width:767px) and (orientation: portrait)":    {768},
		"screen and (min-width: 40em)":                     {640},
		"(min-width: 48REM) and (max-width: 63.99rem)":     {768, 1024},
		"(width >= 640px)":                                 {640},
		"(width > 640px)":                                  {641},
		"(width < 640px)":                                  {640},
		"(width <= 639px)":                                 {640},
		"(400px <= width <= 699px)":                        {700, 400},
		"(700px > width)":                                  {700},
		"(min-device-width: 700px)":                        nil,
		"(device-width >= 700px)":                          nil,
		"(max-height: 500px)":                              nil,
		"(min-width: 0px)":                                 nil,
		"(min-width: 99999px)":                             nil,
		"print":                                            nil,
		"(prefers-color-scheme: dark), (min-width: 900px)": {900},
	} {
		if got := turnsIn(query); !reflect.DeepEqual(got, want) {
			t.Errorf("%s turns at %v, not %v", query, got, want)
		}
	}
}

func TestTheWidthsASiteChangesAt(t *testing.T) {
	ctx, s, _ := running(t)
	// The browser lets no script read this one, because it is on another site.
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/css")
		_, _ = w.Write([]byte(`@media (min-width: 1000px) { p { color: red } } @media (width < 640px) { p { color: blue } }`))
	}))
	defer other.Close()
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><meta name="viewport" content="width=device-width">
			<link rel="stylesheet" href="` + strings.Replace(other.URL, "127.0.0.1", "localhost", 1) + `/css/shop.css?v=2">
			<style>@media (max-width: 639px) { p { margin: 0 } } @media (prefers-reduced-motion) { p { margin: 1px } }</style><p>Bread</p>`))
	}))
	defer site.Close()
	if got, err := s.Turns(ctx, 4); err != nil || got == nil || len(got) != 0 {
		t.Errorf("an empty page changes at %v, %v", got, err)
	}
	if _, err := s.Open(ctx, site.URL); err != nil {
		t.Fatal(err)
	}
	at(ctx, t, s, 4, "/")
	got, err := s.Turns(ctx, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) == 2 {
		if files := got[0].Files; len(files) == 2 && files[0] > files[1] {
			files[0], files[1] = files[1], files[0]
		}
	}
	if want := []Turn{{640, []string{"shop.css", "the page"}}, {1000, []string{"shop.css"}}}; !reflect.DeepEqual(got, want) {
		t.Errorf("it changes at %v, not %v", got, want)
	}
}

func TestAPageThatScrollsSidewaysIsReported(t *testing.T) {
	ctx, s, _ := running(t)
	var mu sync.Mutex
	told := map[int]Fits{}
	s.tell.Fitted = func(fits Fits) {
		mu.Lock()
		defer mu.Unlock()
		told[fits.Pane] = fits
	}
	wide := func(id int) Fits {
		mu.Lock()
		defer mu.Unlock()
		return told[id]
	}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><meta name="viewport" content="width=device-width"><style>body { margin: 0; overflow-x: ` + r.URL.Query().Get("x") + ` } p { width: 700px; margin: 0 }</style><p>Bread</p>`))
	}))
	defer site.Close()
	if err := s.Show(ctx, 1, 195, 422, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open(ctx, site.URL); err != nil {
		t.Fatal(err)
	}
	// One that is in sight and one that isn't.
	for _, id := range []int{1, 2} {
		eventually(ctx, t, "it says how wide it is", func() bool { return wide(id) == Fits{Pane: id, Room: reference[id-1].Width, Wide: 700} })
	}
	if got := wide(4); got.Wide != 0 {
		t.Errorf("one that has the room is %v", got)
	}
	if got := s.Fitting(); len(got) != 2 {
		t.Errorf("it knows of %v", got)
	}
	// The page changes by itself.
	ask(ctx, t, s, 1, "document.querySelector('p').style.width = 'auto'")
	eventually(ctx, t, "it fits again", func() bool { return wide(1).Wide == 0 })
	if _, err := s.Open(ctx, site.URL+"/?x=hidden"); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "nobody can scroll what is hidden", func() bool { return wide(2).Wide == 0 })
	time.Sleep(300 * time.Millisecond)
	if got := wide(1); got.Wide != 0 {
		t.Errorf("it is %v", got)
	}
}
