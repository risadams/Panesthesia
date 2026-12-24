// Package fixtures serves the pages that tests and measurements open in the panes. They are
// generated, the same every time, and come from this computer, so nothing depends on a live
// site or contacts one (docs/PLAN.md, House rules).
//
// Every element a test may need to name has a data-fixture attribute. It is there for tests to
// check an answer with. Code that finds an element in another pane must never look at it,
// because real pages have nothing of the kind.
package fixtures

import (
	"bytes"
	"fmt"
	"html"
	"image"
	"image/color"
	"image/png"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// The widths, in CSS pixels, from which the pages that change their layout do so.
const (
	Medium = 600
	Wide   = 1000
)

// Page is one fixture page.
type Page struct {
	Path  string // Where it is served, such as "/text".
	About string // What it is there to show.
	style string
	body  func() string
}

// Pages returns every fixture page.
func Pages() []Page {
	return []Page{
		{"/text", "Long text, which reflows to a different height at every width", "", text},
		{"/pictures", "Pictures, which are costly to draw while scrolling", picturesStyle, pictures},
		{"/animation", "Something always moving, so that there is always a new frame", animationStyle, animation},
		{"/layout", "One, two or three columns, by width", layoutStyle, layout},
		{"/sideways", "A page wider than a phone, which scrolls sideways", sidewaysStyle, sideways},
		{"/repeated", "Many elements that look alike, and buttons with the same words", repeatedStyle, repeated},
		{"/moved", "The same elements in a different order when wide", movedStyle, moved},
		{"/missing", "Elements that some widths hide, and others that they leave out", missingStyle, missing},
		{"/flash", "A page that turns white when pressed, and black when pressed again", flashStyle, flash},
	}
}

// Server is a running set of fixture pages.
type Server struct {
	URL  string // The address the pages are under, with no slash at the end.
	http *http.Server
}

// Serve starts serving the pages to this computer only, on a port that was free.
func Serve() (*Server, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("serving the fixture pages: %w", err)
	}
	s := &Server{
		URL:  "http://" + listener.Addr().String(),
		http: &http.Server{Handler: Handler(), ReadHeaderTimeout: 10 * time.Second},
	}
	go func() { _ = s.http.Serve(listener) }()
	return s, nil
}

// Close stops the server.
func (s *Server) Close() error { return s.http.Close() }

// Handler answers for the pages, their pictures, and a list of them all at "/".
func Handler() http.Handler {
	mux := http.NewServeMux()
	var list strings.Builder
	for _, page := range Pages() {
		content := document(page.About, page.style, page.body())
		mux.HandleFunc("GET "+page.Path, func(w http.ResponseWriter, _ *http.Request) { send(w, "text/html; charset=utf-8", content) })
		fmt.Fprintf(&list, "<li><a href=%q>%s</a>\n", page.Path, html.EscapeString(page.About))
	}
	mux.HandleFunc("GET "+Told, func(w http.ResponseWriter, r *http.Request) { send(w, "text/html; charset=utf-8", told(r)) })
	mux.HandleFunc("GET "+Pickers, func(w http.ResponseWriter, r *http.Request) { send(w, "text/html; charset=utf-8", pickers(r)) })
	fmt.Fprintf(&list, "<li><a href=%q>What a browser opens outside the page</a>\n", Pickers)
	mux.HandleFunc("GET "+Questions, questions)
	fmt.Fprintf(&list, "<li><a href=%q>What a page asks for</a>\n", Questions)
	mux.HandleFunc("GET "+Forms, func(w http.ResponseWriter, _ *http.Request) { send(w, "text/html; charset=utf-8", forms()) })
	fmt.Fprintf(&list, "<li><a href=%q>Forms to fill in</a>\n", Forms)
	mux.HandleFunc("GET "+Locked, locked)
	fmt.Fprintf(&list, "<li><a href=%q>A page behind a name and a password</a>\n", Locked)
	mux.HandleFunc("GET "+Unfit, func(w http.ResponseWriter, _ *http.Request) { send(w, "text/html; charset=utf-8", unfit()) })
	fmt.Fprintf(&list, "<li><a href=%q>What the page was told about where it is</a>\n", Told)
	fmt.Fprintf(&list, "<li><a href=%q>A page that wasn't made for phones</a>\n", Unfit)
	index := document("Fixture pages", "", "<ul>\n"+list.String()+"</ul>")
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) { send(w, "text/html; charset=utf-8", index) })
	mux.HandleFunc("GET /picture/{number}", func(w http.ResponseWriter, r *http.Request) {
		number, err := strconv.Atoi(r.PathValue("number"))
		if err != nil || number < 1 || number > pictureCount {
			http.NotFound(w, r)
			return
		}
		send(w, "image/png", picture(number))
	})
	return mux
}

func send(w http.ResponseWriter, kind string, content []byte) {
	w.Header().Set("Content-Type", kind)
	// A measurement that loads a page twice should do the same work both times.
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(content)
}

func document(title, style, body string) []byte {
	return fmt.Appendf(nil, `<!doctype html>
<html lang="en">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<link rel="icon" href="data:,">
<title>%[1]s</title>
<style>
* { box-sizing: border-box; }
body { margin: 0; padding: 16px; font: 16px/1.5 sans-serif; color: #1a1614; background: #faf6ef; }
%[2]s</style>
<h1 data-fixture="title">%[1]s</h1>
%[3]s
</html>
`, html.EscapeString(title), style, body)
}

const pictureCount = 24

// picture draws a picture that doesn't compress to nothing, as a flat colour would.
func picture(number int) []byte {
	const width, height = 480, 320
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(x*number/2 + y),
				G: uint8((x ^ y) + number*40),
				B: uint8(y*2 + number*90),
				A: 255,
			})
		}
	}
	var out bytes.Buffer
	_ = png.Encode(&out, img) // Writing to memory can't fail, and the size is a legal one.
	return out.Bytes()
}
