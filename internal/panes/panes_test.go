package panes

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"image"
	_ "image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/risadams/panesthesia/internal/chromium"
	"github.com/risadams/panesthesia/internal/fixtures"
)

func TestAddresses(t *testing.T) {
	for typed, want := range map[string]string{
		"example.com":               "https://example.com/",
		" example.com/a?b#c ":       "https://example.com/a?b#c",
		"http://example.com":        "http://example.com/",
		"localhost:5173":            "http://localhost:5173/",
		"shop.localhost":            "http://shop.localhost/",
		"127.0.0.1:8080/x":          "http://127.0.0.1:8080/x",
		"192.168.1.20":              "http://192.168.1.20/",
		"8.8.8.8":                   "https://8.8.8.8/",
		"[::1]:3000":                "http://[::1]:3000/",
		"":                          "",
		"two words":                 "",
		"file:///etc/passwd":        "",
		"javascript://x/%0aalert()": "",
		"chrome://settings":         "",
	} {
		got, err := address(typed)
		if got != want || (want == "") != errors.Is(err, errAddress) {
			t.Errorf("%q: got %q, %v; want %q", typed, got, err, want)
		}
	}
}

func TestOnlyTheNewestPictureOfEachPaneIsKept(t *testing.T) {
	f := newFrames()
	f.put(1, []byte("old"))
	f.put(2, []byte("other"))
	f.put(1, []byte("new"))
	got := f.since(t.Context(), 0)
	if len(got) != 2 || string(got[1].data) != "new" || string(got[2].data) != "other" {
		t.Errorf("got %v", got)
	}
	if got := f.since(t.Context(), got[2].number); len(got) != 1 || string(got[1].data) != "new" {
		t.Errorf("after the other pane's picture: got %v", got)
	}
}

func TestARequestWaitsForTheNextPicture(t *testing.T) {
	f := newFrames()
	f.put(1, []byte("first"))
	answer := make(chan *httptest.ResponseRecorder)
	go func() {
		w := httptest.NewRecorder()
		f.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/frames?after=1", nil))
		answer <- w
	}()
	select {
	case <-answer:
		t.Fatal("it answered with nothing new to say")
	case <-time.After(50 * time.Millisecond):
	}
	f.put(3, []byte("second"))
	body := (<-answer).Body.Bytes()
	var header [3]uint32
	if err := binary.Read(bytes.NewReader(body), binary.LittleEndian, &header); err != nil {
		t.Fatal(err)
	}
	if header != [3]uint32{3, 2, 6} || string(body[12:]) != "second" {
		t.Errorf("got %v %q", header, body[12:])
	}
}

func TestARequestEndsWithItsPage(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if got := newFrames().since(ctx, 0); got != nil {
		t.Errorf("got %v", got)
	}
}

func TestNoBrowserIsReported(t *testing.T) {
	s := NewService(func() (chromium.Installed, error) { return chromium.Installed{}, chromium.ErrNoBrowser }, t.TempDir(), Tell{})
	if _, err := s.Panes(t.Context()); !errors.Is(err, chromium.ErrNoBrowser) {
		t.Errorf("got %v", err)
	}
}

// running starts the panes in the real browser, with the fixture pages to open in them.
func running(t *testing.T) (context.Context, *Service, string) {
	t.Helper()
	if _, err := chromium.Find(); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skip(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	t.Cleanup(cancel)
	s := NewService(chromium.Find, t.TempDir(), Tell{
		Copied: func(string) {}, Followed: func(Note) {}, Asked: func(Ask) {}, Tipped: func(Tip) {}, Questioned: func(Question) {}, Went: func(Place) {}, Stopped: func() {}, Ended: func() {}, Raised: func(Keyboard) {}, Fitted: func(Fits) {}, Logged: func(Errors) {}, Shaped: func(Shape) {}, Marked: func(Marks) {}, Arranged: func([]Pane) {}, Watched: func(Watched) {}, Walked: func(Walked) {}, Changed: func(int) {}, Grown: func(int) {}, Fetched: func(int) {}, Noted: func([]LeftNote) {}, Linked: func(string) {}, Untooled: func() {}, Save: func(string) (string, error) { return "", nil },
		ChooseFolder: func() (string, error) { return "", nil }, ChooseFile: func() (string, error) { return "", nil }, Wished: func() {},
	})
	t.Cleanup(func() { _ = s.ServiceShutdown() })
	if _, err := s.Panes(ctx); err != nil {
		t.Fatal(err)
	}
	server, err := fixtures.Serve()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Close() })
	return ctx, s, server.URL
}

// ask returns what an expression comes to in a pane, as JSON.
func ask(ctx context.Context, t *testing.T, s *Service, id int, expression string) string {
	t.Helper()
	page, err := s.page(id)
	if err != nil {
		t.Fatal(err)
	}
	var answer struct {
		Result struct{ Value json.RawMessage }
	}
	for {
		err := page.Call(ctx, "Runtime.evaluate", map[string]any{"expression": expression, "returnByValue": true}, &answer)
		if err == nil {
			return string(answer.Result.Value)
		}
		// The page that was asked has gone, and what was done in it as well. So the next one is asked.
		if !strings.Contains(err.Error(), "navigated or closed") {
			t.Fatal(err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func eventually(ctx context.Context, t *testing.T, what string, happened func() bool) {
	t.Helper()
	// The slowest runner takes a few seconds, and a test that waits a minute hides the rest.
	patience, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	for !happened() {
		select {
		case <-patience.Done():
			t.Fatalf("never happened: %s", what)
		case <-time.After(20 * time.Millisecond):
		}
	}
}

// withMice takes the touch screens away, for a test of pointers that hover.
func withMice(ctx context.Context, t *testing.T, s *Service) {
	t.Helper()
	for _, pane := range reference {
		pane.Touch = false
		if err := s.Change(ctx, pane); err != nil {
			t.Fatal(err)
		}
	}
}

// ready waits until a pane has loaded a fixture page.
func ready(ctx context.Context, t *testing.T, s *Service, id int, path string) {
	t.Helper()
	eventually(ctx, t, "the page is ready", func() bool {
		return ask(ctx, t, s, id, "location.pathname + document.readyState") == strconv.Quote(path+"complete")
	})
}

func TestEveryPaneOpensTheAddressAtItsOwnSize(t *testing.T) {
	ctx, s, site := running(t)
	if full, err := s.Open(ctx, site+"/layout"); err != nil || full != site+"/layout" {
		t.Fatalf("got %q, %v", full, err)
	}
	for _, pane := range reference {
		ready(ctx, t, s, pane.ID, "/layout")
		if got := ask(ctx, t, s, pane.ID, "innerWidth"); got != strconv.Itoa(pane.Width) {
			t.Errorf("pane %d is %s wide, want %d", pane.ID, got, pane.Width)
		}
	}
	if _, err := s.Open(ctx, "http://127.0.0.1:1/"); err == nil {
		t.Error("an address where nothing answers was reported as open")
	}
}

func TestPicturesAreAsLargeAsThePaneIsShown(t *testing.T) {
	ctx, s, site := running(t)
	if _, err := s.Open(ctx, site+"/animation"); err != nil {
		t.Fatal(err)
	}
	picture := func(id int, after uint32) (image.Config, uint32) {
		for {
			got, found := s.frames.since(ctx, after)[id]
			if ctx.Err() != nil {
				t.Fatal("no picture came")
			}
			if found {
				config, _, err := image.DecodeConfig(bytes.NewReader(got.data))
				if err != nil {
					t.Fatal(err)
				}
				return config, got.number
			}
		}
	}
	number := uint32(0)
	// This page never settles, so these all come from the stream. It is at normal density on a
	// dense screen, and never larger than the pane.
	for _, test := range []struct {
		width, height int
		density       float64
		want          int
	}{{320, 200, 1, 320}, {640, 400, 1, 640}, {960, 600, 2, 480}, {2560, 1600, 1, 1280}} {
		if err := s.Show(ctx, 5, test.width, test.height, test.density); err != nil {
			t.Fatal(err)
		}
		var config image.Config
		eventually(ctx, t, "a picture of the new size", func() bool {
			config, number = picture(5, number)
			return config.Width == test.want
		})
	}
	// Out of sight, it stops. A picture or two may already be on the way.
	if err := s.Show(ctx, 5, 0, 0, 1); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	s.frames.mu.Lock()
	before := s.frames.last
	s.frames.mu.Unlock()
	time.Sleep(300 * time.Millisecond)
	s.frames.mu.Lock()
	defer s.frames.mu.Unlock()
	if s.frames.last != before {
		t.Errorf("%d pictures came from a pane that is out of sight", s.frames.last-before)
	}
}

func TestThePointerReachesThePage(t *testing.T) {
	ctx, s, site := running(t)
	if _, err := s.Open(ctx, site+"/layout"); err != nil {
		t.Fatal(err)
	}
	ready(ctx, t, s, 1, "/layout")
	ask(ctx, t, s, 1, `window.did = []; for (const kind of ['mousedown', 'mouseup', 'click', 'dblclick'])
		addEventListener(kind, e => did.push(kind + ' ' + e.clientX + ' ' + e.clientY + (e.shiftKey ? ' shift' : ''))); 0`)
	press := func(clicks int) []Event {
		return []Event{
			{Kind: "move", X: 40, Y: 50},
			{Kind: "press", X: 40, Y: 50, Button: "left", Held: 1, Clicks: clicks, Keys: 8},
			{Kind: "release", X: 40, Y: 50, Button: "left", Clicks: clicks, Keys: 8},
		}
	}
	if err := s.Input(ctx, 1, append(press(1), press(2)...)); err != nil {
		t.Fatal(err)
	}
	want := `"mousedown 40 50 shift,mouseup 40 50 shift,click 40 50 shift,mousedown 40 50 shift,mouseup 40 50 shift,click 40 50 shift,dblclick 40 50 shift"`
	eventually(ctx, t, "a double click", func() bool { return ask(ctx, t, s, 1, "String(did)") == want })

	if err := s.Input(ctx, 1, []Event{{Kind: "wheel", X: 40, Y: 50, DeltaY: 300}}); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "a scroll", func() bool { return ask(ctx, t, s, 1, "scrollY") == "300" })

	if err := s.Input(ctx, 1, []Event{{Kind: "pinch"}}); err == nil {
		t.Error("a pointer did something it can't")
	}
	if err := s.Input(ctx, 99, nil); err == nil {
		t.Error("a pane that isn't there took the pointer")
	}
}

func TestABrowserThatStoppedIsStartedAgain(t *testing.T) {
	ctx, s, site := running(t)
	s.browser.Close()
	if _, err := s.Panes(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open(ctx, site+"/text"); err != nil {
		t.Error(err)
	}
}

// sharpOf waits for a pane's sharp picture, which is the only kind that is a PNG.
func sharpOf(ctx context.Context, t *testing.T, s *Service, id int, after uint32) (image.Image, uint32) {
	t.Helper()
	for {
		got, found := s.frames.since(ctx, after)[id]
		if ctx.Err() != nil {
			t.Fatal("the pane never settled")
		}
		if !found {
			continue
		}
		after = got.number
		if picture, err := png.Decode(bytes.NewReader(got.data)); err == nil {
			return picture, after
		}
	}
}

func TestASettledPaneIsDrawnForTheScreensOwnPixels(t *testing.T) {
	ctx, s, site := running(t)
	if _, err := s.Open(ctx, site+"/layout"); err != nil {
		t.Fatal(err)
	}
	ready(ctx, t, s, 3, "/layout")
	// Something fixed, a page scrolled part of the way, and a page that would say if it noticed.
	ask(ctx, t, s, 3, `document.body.insertAdjacentHTML('beforeend', '<div style="position:fixed;left:0;top:0;width:100px;height:50px;background:rgb(0,0,255)"></div>');
		scrollTo(0, 333); window.noticed = [];
		const start = performance.now();
		addEventListener('resize', () => noticed.push('resize after ' + Math.round(performance.now() - start) + ' ms to ' + [innerWidth, innerHeight, visualViewport.width, visualViewport.height]));
		(function look() { if (devicePixelRatio !== 2 || innerWidth !== 768 || scrollY !== 333) noticed.push('changed'); requestAnimationFrame(look) })(); 0`)

	// A slow computer may still be telling it of the size it was loaded at. That isn't a picture's
	// doing, because none has been taken.
	time.Sleep(300 * time.Millisecond)
	if early := ask(ctx, t, s, 3, "String(noticed.splice(0))"); early != `""` {
		t.Logf("before it was shown, the page noticed: %s", early)
	}

	number := uint32(0)
	for _, scale := range []float64{0.5, 1, 2} {
		width, height := int(768*scale), int(1024*scale)
		if err := s.Show(ctx, 3, width, height, 1); err != nil {
			t.Fatal(err)
		}
		var picture image.Image
		eventually(ctx, t, "a sharp picture of the new size", func() bool {
			picture, number = sharpOf(ctx, t, s, 3, number)
			return picture.Bounds().Dx() == width
		})
		if picture.Bounds().Dy() != height {
			t.Errorf("at %v it is %d high, want %d", scale, picture.Bounds().Dy(), height)
		}
		// The fixed corner is still in the corner, to the pixel.
		blue := func(x, y float64) bool {
			r, _, b, _ := picture.At(int(x*scale), int(y*scale)).RGBA()
			return r == 0 && b == 0xffff
		}
		if !blue(0, 0) || !blue(98, 48) || blue(102, 20) || blue(20, 52) {
			t.Errorf("at %v the picture isn't of what the pane shows", scale)
		}
	}
	if got := ask(ctx, t, s, 3, "String(noticed)"); got != `""` {
		t.Errorf("the page noticed: %s", got)
	}

	// Nothing on the page is changing, so nothing more is sent once the last picture was checked.
	time.Sleep(2 * recheck)
	s.frames.mu.Lock()
	before := s.frames.last
	s.frames.mu.Unlock()
	time.Sleep(time.Second)
	s.frames.mu.Lock()
	defer s.frames.mu.Unlock()
	if s.frames.last != before {
		t.Errorf("a page that isn't changing sent %d pictures in a second", s.frames.last-before)
	}
}

// A press can land while a sharp picture is being taken, and the browser then streams nothing for
// it. Six panes together, pressed at every moment around that, is what brings it out.
func TestEveryPressShowsInEveryPane(t *testing.T) {
	ctx, s, site := running(t)
	s.Together(nil) // Each is pressed here, and once is enough.
	if _, err := s.Open(ctx, site+"/flash"); err != nil {
		t.Fatal(err)
	}
	for _, pane := range reference {
		ready(ctx, t, s, pane.ID, "/flash")
		if err := s.Show(ctx, pane.ID, pane.Width/2, pane.Height/2, 1); err != nil {
			t.Fatal(err)
		}
	}
	white := func(id int) bool {
		s.frames.mu.Lock()
		data := s.frames.newest[id].data
		s.frames.mu.Unlock()
		picture, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return false
		}
		r, _, _, _ := picture.At(picture.Bounds().Dx()/2, picture.Bounds().Dy()/2).RGBA()
		return r > 0x8000
	}
	for press := range 24 {
		for _, pane := range reference {
			err := s.Input(ctx, pane.ID, []Event{
				{Kind: "press", X: 50, Y: 50, Button: "left", Held: 1, Clicks: 1},
				{Kind: "release", X: 50, Y: 50, Button: "left", Clicks: 1},
			})
			if err != nil {
				t.Fatal(err)
			}
		}
		for _, pane := range reference {
			patience, cancel := context.WithTimeout(ctx, 5*time.Second)
			for white(pane.ID) != (press%2 == 0) {
				if patience.Err() != nil {
					t.Fatalf("press %d never showed in pane %d", press, pane.ID)
				}
				time.Sleep(10 * time.Millisecond)
			}
			cancel()
		}
		time.Sleep(time.Duration(100+press*8) * time.Millisecond)
	}
}
