package panes

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPageIsTriedWithWhatItWasNotMadeFor(t *testing.T) {
	ctx, s, _ := running(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/dot":
			w.Header().Set("Content-Type", "image/svg+xml")
			w.Header().Set("Cache-Control", "max-age=600")
			_, _ = w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="7" height="7"/>`))
		case "/site.css":
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte(`p { color: rgb(1, 2, 3) }`))
		default:
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><link rel="stylesheet" href="/site.css"><style>p { padding-left: 3px }</style>
				<p>Add to the basket</p><textarea>Mine to keep</textarea><img src="/dot" alt="Dot"><b></b>
				<script>document.querySelector('b').textContent = 'Later'; sessionStorage.setItem('been', document.querySelector('p').textContent)</script>`))
		}
	}))
	defer server.Close()
	if _, err := s.Open(ctx, server.URL); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	const says = `(() => { const p = document.querySelector('p'); const style = getComputedStyle(p); const img = document.images[0]
		return [p.textContent, document.querySelector('b').textContent, document.querySelector('textarea').value, style.color, style.paddingLeft, style.fontSize, style.letterSpacing, style.lineHeight, img.naturalWidth, document.adoptedStyleSheets.length, document.documentElement.outerHTML.includes('style=')].join('|') })()`
	becomes := func(id int, want string) {
		t.Helper()
		got := ""
		eventually(ctx, t, fmt.Sprintf("pane %d is %s", id, want), func() bool {
			got = strings.Trim(ask(ctx, t, s, id, says), `"`)
			return got == want
		})

	}
	try := func(kinds ...string) {
		t.Helper()
		if err := s.Strain(ctx, kinds); err != nil {
			t.Fatal(err)
		}
		s.Settle(ctx)
	}
	const plain = "Add to the basket|Later|Mine to keep|rgb(1, 2, 3)|3px|16px|normal|normal|7|0|false"
	becomes(1, plain)

	try("longer")
	becomes(1, "Addd too thee basketet|Laterer|Mine to keep|rgb(1, 2, 3)|3px|16px|normal|normal|7|0|false")
	// What comes later is reworded too, once.
	ask(ctx, t, s, 1, "document.querySelector('b').textContent = 'Now'")
	eventually(ctx, t, "a later text is longer", func() bool { return ask(ctx, t, s, 1, "document.querySelector('b').textContent") == `"Noww"` })
	try("long")
	becomes(5, "Addtothebasket|Later|Mine to keep|rgb(1, 2, 3)|3px|16px|normal|normal|7|0|false")

	try("spacing", "letters")
	becomes(1, "Add to the basket|Later|Mine to keep|rgb(1, 2, 3)|3px|32px|3.84px|48px|7|1|false")
	// Without a page being loaded, the same goes.
	ask(ctx, t, s, 1, "window.stays = true")
	try("letters")
	becomes(1, "Add to the basket|Later|Mine to keep|rgb(1, 2, 3)|3px|32px|normal|normal|7|0|false")
	try()
	becomes(1, plain)
	if ask(ctx, t, s, 1, "window.stays") != "true" {
		t.Error("the page was loaded again for its letters")
	}

	try("scripts")
	becomes(1, "Add to the basket||Mine to keep|rgb(1, 2, 3)|3px|16px|normal|normal|7|0|false")
	if all := s.Check(ctx); all[0].Problem != "" || len(all[0].Findings) == 0 {
		t.Errorf("without scripts it is looked at with %+v", all[0])
	}
	try("styles", "pictures")
	becomes(1, "Add to the basket|Later|Mine to keep|rgb(0, 0, 0)|0px|16px|normal|normal|0|0|false")
	// It holds for pages and panes that come later.
	if _, err := s.Open(ctx, server.URL+"/other"); err != nil {
		t.Fatal(err)
	}
	added, err := s.Add(ctx, Pane{Width: 500, Height: 500})
	if err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	for _, id := range []int{1, added.ID} {
		becomes(id, "Add to the basket|Later|Mine to keep|rgb(0, 0, 0)|0px|16px|normal|normal|0|0|false")
	}

	try()
	becomes(1, plain)
	becomes(added.ID, plain)
	if s.Strain(ctx, []string{"gravity"}) == nil {
		t.Error("a page was tried with gravity")
	}
}

// Both hold requests, and the browser only knows the last list of what to hold.
func TestAPageWithoutPicturesStillGetsItsHeaders(t *testing.T) {
	ctx, s, _ := running(t)
	site := telling(t, func(_ string, w http.ResponseWriter) {
		_, _ = fmt.Fprint(w, `<!doctype html><title>x</title><img src="/picture">`)
	})
	if _, err := s.SendHeader(Header{Site: site.URL, Name: "X-Staging-Key"}, "secret"); err != nil {
		t.Fatal(err)
	}
	if err := s.Strain(ctx, []string{"pictures"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open(ctx, site.URL+"/page"); err != nil {
		t.Fatal(err)
	}
	ready(ctx, t, s, 1, "/page")
	if sent, _ := site.got("/page"); !strings.HasPrefix(sent, "secret|") {
		t.Errorf("without pictures, the page was asked for with %q", sent)
	}
	if _, came := site.got("/picture"); came {
		t.Error("a picture was asked for")
	}
	if err := s.Strain(ctx, nil); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "the picture is asked for with the header", func() bool {
		sent, _ := site.got("/picture")
		return strings.HasPrefix(sent, "secret|")
	})
}
