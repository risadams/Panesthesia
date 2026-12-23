package panes

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/risadams/panesthesia/internal/chromium"
	"github.com/risadams/panesthesia/internal/fixtures"
)

func TestAddresses(t *testing.T) {
	for typed, want := range map[string]string{
		"example.com":               "https://example.com",
		" example.com/a?b#c ":       "https://example.com/a?b#c",
		"http://example.com":        "http://example.com",
		"localhost:5173":            "http://localhost:5173",
		"shop.localhost":            "http://shop.localhost",
		"127.0.0.1:8080/x":          "http://127.0.0.1:8080/x",
		"192.168.1.20":              "http://192.168.1.20",
		"8.8.8.8":                   "https://8.8.8.8",
		"[::1]:3000":                "http://[::1]:3000",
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
	if len(got) != 2 || string(got[1].jpeg) != "new" || string(got[2].jpeg) != "other" {
		t.Errorf("got %v", got)
	}
	if got := f.since(t.Context(), got[2].number); len(got) != 1 || string(got[1].jpeg) != "new" {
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
	s := NewService(func() (chromium.Installed, error) { return chromium.Installed{}, chromium.ErrNoBrowser }, t.TempDir())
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
	s := NewService(chromium.Find, filepath.Join(t.TempDir(), "profile"))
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
	if err := page.Call(ctx, "Runtime.evaluate", map[string]any{"expression": expression, "returnByValue": true}, &answer); err != nil {
		t.Fatal(err)
	}
	return string(answer.Result.Value)
}

func eventually(ctx context.Context, t *testing.T, what string, happened func() bool) {
	t.Helper()
	for !happened() {
		select {
		case <-ctx.Done():
			t.Fatalf("never happened: %s", what)
		case <-time.After(20 * time.Millisecond):
		}
	}
}

func TestEveryPaneOpensTheAddressAtItsOwnSize(t *testing.T) {
	t.Parallel()
	ctx, s, site := running(t)
	if full, err := s.Open(ctx, site+"/layout"); err != nil || full != site+"/layout" {
		t.Fatalf("got %q, %v", full, err)
	}
	for _, pane := range reference {
		eventually(ctx, t, "the page is ready", func() bool {
			return ask(ctx, t, s, pane.ID, "location.pathname + document.readyState") == `"/layoutcomplete"`
		})
		if got := ask(ctx, t, s, pane.ID, "innerWidth"); got != strconv.Itoa(pane.Width) {
			t.Errorf("pane %d is %s wide, want %d", pane.ID, got, pane.Width)
		}
	}
	if _, err := s.Open(ctx, "http://127.0.0.1:1/"); err == nil {
		t.Error("an address where nothing answers was reported as open")
	}
}

func TestPicturesAreAsLargeAsThePaneIsShown(t *testing.T) {
	t.Parallel()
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
				config, err := jpeg.DecodeConfig(bytes.NewReader(got.jpeg))
				if err != nil {
					t.Fatal(err)
				}
				return config, got.number
			}
		}
	}
	number := uint32(0)
	// The last is larger than the pane, which never needs more pixels than it has.
	for _, test := range []struct{ width, height, want int }{{320, 200, 320}, {640, 400, 640}, {2560, 1600, 1280}} {
		if err := s.Show(ctx, 5, test.width, test.height); err != nil {
			t.Fatal(err)
		}
		var config image.Config
		eventually(ctx, t, "a picture of the new size", func() bool {
			config, number = picture(5, number)
			return config.Width == test.want
		})
	}
	// Out of sight, it stops. A picture or two may already be on the way.
	if err := s.Show(ctx, 5, 0, 0); err != nil {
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
	t.Parallel()
	ctx, s, site := running(t)
	if _, err := s.Open(ctx, site+"/layout"); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "the page is ready", func() bool {
		return ask(ctx, t, s, 1, "location.pathname + document.readyState") == `"/layoutcomplete"`
	})
	ask(ctx, t, s, 1, `window.did = []; for (const kind of ['mousedown', 'mouseup', 'click', 'dblclick'])
		addEventListener(kind, e => did.push(kind + ' ' + e.clientX + ' ' + e.clientY + (e.shiftKey ? ' shift' : ''))); 0`)
	press := func(clicks int) []Event {
		return []Event{
			{Kind: "move", X: 40, Y: 50},
			{Kind: "press", X: 40, Y: 50, Button: "left", Held: 1, Clicks: clicks, Keys: 8},
			{Kind: "release", X: 40, Y: 50, Button: "left", Clicks: clicks, Keys: 8},
		}
	}
	if err := s.Point(1, append(press(1), press(2)...)); err != nil {
		t.Fatal(err)
	}
	want := `"mousedown 40 50 shift,mouseup 40 50 shift,click 40 50 shift,mousedown 40 50 shift,mouseup 40 50 shift,click 40 50 shift,dblclick 40 50 shift"`
	eventually(ctx, t, "a double click", func() bool { return ask(ctx, t, s, 1, "String(did)") == want })

	if err := s.Point(1, []Event{{Kind: "wheel", X: 40, Y: 50, DeltaY: 300}}); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "a scroll", func() bool { return ask(ctx, t, s, 1, "scrollY") == "300" })

	if err := s.Point(1, []Event{{Kind: "pinch"}}); err == nil {
		t.Error("a pointer did something it can't")
	}
	if err := s.Point(99, nil); err == nil {
		t.Error("a pane that isn't there took the pointer")
	}
}

func TestABrowserThatStoppedIsStartedAgain(t *testing.T) {
	t.Parallel()
	ctx, s, site := running(t)
	s.browser.Close()
	if _, err := s.Panes(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open(ctx, site+"/text"); err != nil {
		t.Error(err)
	}
}
