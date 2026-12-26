package panes

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNamesOfPictures(t *testing.T) {
	pane := Pane{Width: 390, Height: 844}
	for address, want := range map[string]string{
		"https://bakery.example/":                  "bakery.example 390x844.png",
		"http://localhost:5173/menu/rye?x=1#a":     "localhost-menu-rye 390x844.png",
		"https://bakery.example/%2e%2e%5c..%2fetc": "bakery.example-..-..-etc 390x844.png",
		"": "page 390x844.png",
	} {
		if got := pictureName(address, pane); got != want {
			t.Errorf("%s: %q", address, got)
		}
	}
}

func TestAReportGoesWhereItIsWanted(t *testing.T) {
	to := filepath.Join(t.TempDir(), "mine.md")
	var name string
	s := &Service{tell: Tell{Save: func(wanted string) (string, error) {
		name = wanted
		return to, nil
	}}}
	saved, err := s.SaveReport("https://bakery.example/menu/rye?token=1", "# Found")
	if text, _ := os.ReadFile(to); !saved || err != nil || string(text) != "# Found" || name != "bakery.example-menu-rye.md" { //nolint:gosec // The test wrote it.
		t.Errorf("%v, %v: %q as %s", saved, err, text, name)
	}
	to = ""
	if saved, err := s.SaveReport("", "# Found"); saved || err != nil || name != "page.md" {
		t.Errorf("with nowhere to go: %v, %v, as %s", saved, err, name)
	}
}

func TestPicturesOfWholePages(t *testing.T) {
	ctx, s, _ := running(t)
	var dot bytes.Buffer
	if err := png.Encode(&dot, image.NewGray(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/dot" {
			_, _ = w.Write(dot.Bytes())
			return
		}
		w.Header().Set("Content-Type", "text/html")
		// Blue at the top as tall as the pane, then white, then a black picture that waits until it is
		// near, and green at the end.
		_, _ = fmt.Fprintf(w, `<!doctype html><meta name="viewport" content="width=device-width"><style>
			html { scrollbar-width: none } body { margin: 0 } div, img { display: block; width: 100%% } nav { position: fixed; top: 0; width: 100%%; height: 40px; background: #f00 }</style>
			<nav></nav><div style="height: 100vh; background: #00f"></div><div style="height: %spx"></div>
			<img loading="lazy" src="/dot" style="height: 100px"><div style="height: 100px; background: #0f0"></div>
			<script>heard = []; for (const kind of ['scroll', 'resize']) addEventListener(kind, () => heard.push(kind + scrollY + ' ' + innerHeight))</script>`, r.URL.Query().Get("tall"))
	}))
	defer server.Close()
	open := func(tall int) {
		t.Helper()
		if _, err := s.Open(ctx, fmt.Sprintf("%s/?tall=%d", server.URL, tall)); err != nil {
			t.Fatal(err)
		}
		s.Settle(ctx)
	}
	folder := t.TempDir()
	var name string
	s.tell.Save = func(wanted string) (string, error) {
		name = wanted
		if wanted == "" {
			return folder, nil
		}
		return filepath.Join(folder, "one.png"), nil
	}
	look := func(file string, pane Pane, tall int) {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(folder, file)) //nolint:gosec // The test wrote it.
		if err != nil {
			t.Fatal(err)
		}
		drawn, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		all := pane.Height + tall + 200
		if size := drawn.Bounds().Size(); size != image.Pt(pane.Width, all) {
			t.Errorf("%s is %v, not %d by %d", file, size, pane.Width, all)
			return
		}
		for y, want := range map[int]string{
			20: "ff 0 0", 60: "0 0 ff", pane.Height - 2: "0 0 ff", pane.Height + 60: "ff ff ff", pane.Height + tall - 2: "ff ff ff",
			pane.Height + tall + 50: "0 0 0", all - 2: "0 ff 0",
		} {
			r, g, b, _ := drawn.At(pane.Width/2, y).RGBA()
			if got := fmt.Sprintf("%x %x %x", r>>8, g>>8, b>>8); got != want {
				t.Errorf("%s is %s at %d, not %s", file, got, y, want)
			}
		}
	}

	open(20000)
	for _, id := range []int{1, 5} {
		ask(ctx, t, s, id, "scrollTo(0, 5000)")
		eventually(ctx, t, "the page has scrolled", func() bool { return ask(ctx, t, s, id, "heard.length > 0 && scrollY") == "5000" })
		time.Sleep(200 * time.Millisecond) // The page hears of it on its own time.
		ask(ctx, t, s, id, "heard.length = 0")
		saved, err := s.SavePages(ctx, id)
		if err != nil || saved != (Saved{Files: 1}) {
			t.Fatalf("saved %+v, %v", saved, err)
		}
		look("one.png", reference[id-1], 20000)
		if got := ask(ctx, t, s, id, "scrollY + ' ' + heard + ' ' + document.images[0].loading"); got != `"5000  lazy"` {
			t.Errorf("pane %d is left at %s", id, got)
		}
	}
	if want := fmt.Sprintf("127.0.0.1 %dx%d.png", reference[4].Width, reference[4].Height); name != want {
		t.Errorf("it is called %q, not %q", name, want)
	}

	// Of every pane, and nothing that is there is written over.
	open(1000)
	for range 2 {
		if saved, err := s.SavePages(ctx, 0); err != nil || saved != (Saved{Files: 6}) {
			t.Fatalf("saved %+v, %v", saved, err)
		}
	}
	for _, pane := range reference {
		look(pictureName(server.URL, pane), pane, 1000)
	}
	if files, _ := filepath.Glob(filepath.Join(folder, "* (2).png")); len(files) != 6 {
		t.Errorf("the second time there are %v", files)
	}

	s.tell.Save = func(string) (string, error) { return "", nil }
	if saved, err := s.SavePages(ctx, 1); err != nil || saved.Files != 0 {
		t.Errorf("with nowhere to go: %+v, %v", saved, err)
	}
}
