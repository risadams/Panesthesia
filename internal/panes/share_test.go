package panes

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
)

func TestRobots(t *testing.T) {
	for _, test := range []struct {
		robots, address string
		want            bool
	}{
		{"", "https://a.example/", true},
		{"User-agent: *\nDisallow:", "https://a.example/", true},
		{"User-agent: *\nDisallow: /", "https://a.example", false},
		{"User-agent: bad\nDisallow: /", "https://a.example/", true},
		{"User-agent: bad\nUser-agent: *\nDisallow: / # all of it", "https://a.example/x", false},
		{"User-agent: *\nDisallow: /a\n\nUser-agent: bad\nDisallow: /", "https://a.example/b", true},
		{"\ufeffuser-agent:*\r\ndisallow:/shop\r\nallow:/shop/open\r\n", "https://a.example/shop/open/1", true},
		{"User-agent: *\nDisallow: /x\nAllow: /x", "https://a.example/x", true},
		{"User-agent: *\nDisallow: /*.pdf$", "https://a.example/a/b.pdf", false},
		{"User-agent: *\nDisallow: /*.pdf$", "https://a.example/a/b.pdf?x", true},
		{"User-agent: *\nDisallow: /*?draft", "https://a.example/a?draft=1", false},
		{"User-agent: *\nDisallow: /a$", "https://a.example/ab", true},
	} {
		at, err := url.Parse(test.address)
		if err != nil {
			t.Fatal(err)
		}
		if got := allowed(test.robots, at); got != test.want {
			t.Errorf("%q lets %s be found: %v", test.robots, test.address, got)
		}
	}
}

func TestHowALinkLooks(t *testing.T) {
	ctx, s, _ := running(t)
	if _, err := s.Head(ctx, 1); err == nil {
		t.Error("an empty pane has a link")
	}
	painted := image.NewRGBA(image.Rect(0, 0, 2400, 1260))
	for i := range painted.Pix {
		painted.Pix[i] = []uint8{0, 128, 0, 255}[i%4]
	}
	var file bytes.Buffer
	if err := png.Encode(&file, painted); err != nil {
		t.Fatal(err)
	}
	var cookies []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "abc", Path: "/"})
			w.Header().Set("Content-Type", "text/html")
			_, _ = fmt.Fprintf(w, `<!doctype html><html lang="en"><title> Corner Bakery </title><link rel="canonical" href="/">
				<meta name="description" content="Bread"><meta property="og:image" content="/%s"><meta property="og:image" content="/second">
				<meta name="keywords" content="rye">`, r.URL.Query().Get("picture"))
		case "/card.png":
			for _, cookie := range r.Cookies() {
				cookies = append(cookies, cookie.Name)
			}
			_, _ = w.Write(file.Bytes())
		case "/words.png":
			_, _ = w.Write([]byte("<svg xmlns='http://www.w3.org/2000/svg'/>"))
		case "/large.png":
			_, _ = w.Write(make([]byte, mostPicture+1))
		case "/robots.txt":
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /*large"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	open := func(picture string) Found {
		t.Helper()
		if _, err := s.Open(ctx, server.URL+"/?picture="+picture); err != nil {
			t.Fatal(err)
		}
		eventually(ctx, t, "the page is open", func() bool {
			head, err := s.Head(ctx, 1)
			return err == nil && head.Picture == server.URL+"/"+picture
		})
		found, err := s.Behind(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		return found
	}
	found := open("card.png")
	head, err := s.Head(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if head.Title != "Corner Bakery" || head.Lang != "en" || head.Canonical != "/" || !slices.Equal(head.Metas, []Meta{{"description", "Bread"}, {"og:image", "/card.png"}}) {
		t.Errorf("the page says %+v", head)
	}
	evaluate(ctx, t, s, 1, `document.body.insertAdjacentHTML('beforeend', '<p itemscope>'), 0`, new(int))
	if changed, err := s.Head(ctx, 1); err != nil || changed.Rest == head.Rest {
		t.Errorf("structured data came, and the page says %+v (%v)", changed, err)
	}
	if got := found.Picture; got.Problem != "" || got.Width != 2400 || got.Height != 1260 || got.Size != file.Len() || got.Status != 200 {
		t.Errorf("the picture is %+v", got)
	}
	if found.Robots != "open" || len(cookies) > 0 {
		t.Errorf("robots.txt is %q, and the cookies %v were sent", found.Robots, cookies)
	}
	serve := func(number uint64) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/frames?card=%d", number), nil))
		return w
	}
	copied, err := jpeg.Decode(serve(found.Picture.Number).Body)
	if err != nil {
		t.Fatal(err)
	}
	if r, g, _, _ := copied.At(5, 5).RGBA(); copied.Bounds().Dx() != 1200 || r>>8 > 10 || g>>8 < 118 {
		t.Errorf("the copy is %v and %v", copied.Bounds(), color.RGBAModel.Convert(copied.At(5, 5)))
	}
	if got := serve(found.Picture.Number + 1).Code; got != http.StatusNotFound {
		t.Errorf("one that isn't there answers %d", got)
	}

	for picture, problem := range map[string]string{"words.png": "unreadable", "gone.png": "status", "large.png": "large"} {
		found := open(picture)
		if found.Picture.Problem != problem || found.Picture.Number != 0 {
			t.Errorf("%s: %+v", picture, found.Picture)
		}
		if closed := found.Robots == "closed"; closed != strings.HasPrefix(picture, "large") {
			t.Errorf("%s: robots.txt is %q", picture, found.Robots)
		}
	}
}
