package panes

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestWhatAPageSaysOfItself(t *testing.T) {
	ctx, s, _ := running(t)
	var icon bytes.Buffer
	if err := png.Encode(&icon, image.NewRGBA(image.Rect(0, 0, 192, 192))); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			_, _ = fmt.Fprint(w, `<!doctype html><link rel="manifest" href="/app/site.webmanifest"><link rel="apple-touch-icon" sizes="120x120" href="/less.png"><link rel="apple-touch-icon" sizes="180x180" href="/app/small.png">
				<script type="application/ld+json">{"@type": "Bakery", "name": "Corner"}</script>
				<script type="application/ld+json">{"@type": "Bakery",}</script>
				<div itemscope itemtype="https://schema.org/Product" itemref="more"><b itemprop="name">Rye</b>
					<p itemprop="offers" itemscope itemtype="https://schema.org/Offer"><meta itemprop="price" content="4"><span>inside</span></p>
					<img itemprop="image" src="/rye.png"><img itemprop="image" src="/crust.png"></div>
				<p id="more"><time itemprop="releaseDate" datetime="2026-01-02">January</time></p>`)
		case "/bare", "/broken", "/lost":
			w.Header().Set("Content-Type", "text/html")
			_, _ = fmt.Fprintf(w, "<!doctype html>%s", map[string]string{"/broken": `<link rel="manifest" href="/words">`, "/lost": `<link rel="manifest" href="/nowhere">`}[r.URL.Path])
		case "/words":
			_, _ = fmt.Fprint(w, "not json")
		case "/app/site.webmanifest":
			_, _ = fmt.Fprint(w, `{"name": "Corner Bakery", "short_name": 5, "start_url": "/", "display": "standalone",
				"icons": [{"src": "small.png", "sizes": "192x192"}, {"src": "/gone.png", "sizes": "512x512", "purpose": "maskable"}, {"src": "any.svg", "sizes": "any"}, "what"]}`)
		case "/app/small.png":
			_, _ = w.Write(icon.Bytes())
		case "/app/any.svg":
			w.Header().Set("Content-Type", "image/svg+xml") // The browser wouldn't install it without.
			_, _ = fmt.Fprint(w, "<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 9 9'><rect width='9' height='9'/></svg>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	open := func(path string) Described {
		t.Helper()
		if _, err := s.Open(ctx, server.URL+path); err != nil {
			t.Fatal(err)
		}
		ready(ctx, t, s, 1, path)
		got, err := s.Described(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	got := open("/")
	if len(got.Blocks) != 3 || got.Blocks[0].Text != `{"@type": "Bakery", "name": "Corner"}` || got.Blocks[1].From != "JSON-LD" || got.Blocks[2].From != "Microdata" {
		t.Fatalf("got %+v", got.Blocks)
	}
	var product map[string]any
	if err := json.Unmarshal([]byte(got.Blocks[2].Text), &product); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"@type": "Product", "name": "Rye", "offers": map[string]any{"@type": "Offer", "price": "4"},
		"image": []any{server.URL + "/rye.png", server.URL + "/crust.png"}, "releaseDate": "2026-01-02",
	}
	if !reflect.DeepEqual(product, want) {
		t.Errorf("the microdata is %v", product)
	}
	app := got.Manifest
	if app.Address != server.URL+"/app/site.webmanifest" || app.Problem != "" || app.Name != "Corner Bakery" || app.Short != "" || app.Display != "standalone" || len(app.Faults) == 0 {
		t.Errorf("the manifest is %+v", app)
	}
	icons := []Icon{
		{Address: "small.png", Sizes: "192x192", Status: 200, Width: 192, Height: 192},
		{Address: "/gone.png", Sizes: "512x512", Purpose: "maskable", Status: 404, Problem: "status"},
		{Address: "any.svg", Sizes: "any", Status: 200},
	}
	for i := range app.Icons {
		// Each that is there was drawn, and none that isn't.
		if drawn, err := png.DecodeConfig(bytes.NewReader(app.Icons[i].Drawn)); (err == nil) != (icons[i].Problem == "") || err == nil && drawn.Width != 192 {
			t.Errorf("icon %d is drawn as %+v (%v)", i, drawn, err)
		}
		app.Icons[i].Drawn = nil
	}
	if app.Touch.Address != server.URL+"/app/small.png" || app.Touch.Sizes != "180x180" || app.Touch.Width != 192 || len(app.Touch.Drawn) == 0 {
		t.Errorf("the icon for Apple is %+v", app.Touch)
	}
	if !reflect.DeepEqual(app.Kept, []string{}) {
		t.Errorf("the browser wouldn't install it: %q", app.Kept)
	}
	if !reflect.DeepEqual(app.Icons, icons) {
		t.Errorf("the icons are %+v", app.Icons)
	}

	if bare := open("/bare"); len(bare.Blocks) != 0 || bare.Manifest.Address != "" {
		t.Errorf("a page that says nothing says %+v", bare)
	}
	if broken := open("/broken"); broken.Manifest.Problem != "unreadable" {
		t.Errorf("a manifest of words is %+v", broken.Manifest)
	}
	if lost := open("/lost"); lost.Manifest.Problem != "status" || len(lost.Manifest.Kept) == 0 {
		t.Errorf("a manifest that isn't there is %+v", lost.Manifest)
	}
}
