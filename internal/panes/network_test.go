package panes

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestWhatThePagesAskForIsOneList(t *testing.T) {
	ctx, s, _ := running(t)
	var wrong, served atomic.Int32
	s.tell.Fetched = func(now int) { wrong.Store(int32(now)) }
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/frame" {
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<!doctype html><script src="/in-a-frame.js"></script>`))
			return
		}
		_, _ = w.Write([]byte("1")) // Which the page may not read.
	}))
	defer other.Close()
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		switch r.URL.Path {
		case "/":
			served.Add(1)
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<!doctype html><meta name="viewport" content="width=device-width"><link rel="icon" href="data:,"><script src="/shop.js?v=2"></script>
				<h1>Bread</h1><iframe src="` + "http://localhost" + other.URL[len("http://127.0.0.1"):] + `/frame"></iframe>
				<script>fetch('/old'); fetch('/missing'); fetch('` + other.URL + `/read').catch(() => 0); fetch('/hours', { method: 'POST' })
				if (innerWidth > 1000) fetch('/wide'); fetch('/twice'); fetch('/twice')</script>`))
		case "/old":
			http.Redirect(w, r, "/new", http.StatusFound)
		case "/missing":
			http.NotFound(w, r)
		case "/shop.js":
			w.Header().Set("Content-Type", "text/javascript")
			_, _ = w.Write(slices.Repeat([]byte("/* bread */\n"), 1000))
		default:
			time.Sleep(20 * time.Millisecond)
			_, _ = w.Write([]byte("{}"))
		}
	}))
	defer site.Close()
	load := func(open func() error) map[string][]Request {
		t.Helper()
		if err := open(); err != nil {
			t.Fatal(err)
		}
		all := map[string][]Request{}
		eventually(ctx, t, "all of it came", func() bool {
			clear(all)
			for _, request := range s.Requests() {
				all[request.Name] = append(all[request.Name], request)
				// What a script fetches and doesn't read stays answered. The rest is done a moment later.
				if slices.ContainsFunc(request.By, func(by Fetched) bool {
					return by.State == "waiting" || by.State == "answered" && request.Kind != "Fetch"
				}) {
					return false
				}
			}
			return len(all["/"]) == 1 && len(all["/"][0].By) == 6 && len(all["in-a-frame.js"]) == 1 && len(all["in-a-frame.js"][0].By) == 6 && len(all["wide"]) == 1 && len(all["wide"][0].By) == 3 && len(all["twice"]) == 2 && len(all["new"]) == 1 && len(all["new"][0].By) == 6
		})
		return all
	}
	check := func(all map[string][]Request) {
		t.Helper()
		for _, want := range []struct {
			name, method, kind, state string
			status, panes             int
		}{
			{"/", "GET", "Document", "done", 200, 6},
			{"shop.js?v=2", "GET", "Script", "done", 200, 6},
			{"old", "GET", "Fetch", "done", 302, 6},
			{"new", "GET", "Fetch", "answered", 200, 6},
			{"missing", "GET", "Fetch", "answered", 404, 6},
			{"hours", "POST", "Fetch", "answered", 200, 6},
			{"wide", "GET", "Fetch", "answered", 200, 3},
			{"frame", "GET", "Document", "done", 200, 6},
			{"in-a-frame.js", "GET", "Script", "done", 200, 6},
			{"read", "GET", "Fetch", "failed", 0, 6},
		} {
			got := all[want.name]
			if len(got) != 1 || got[0].Method != want.method || got[0].Kind != want.kind || len(got[0].By) != want.panes {
				t.Errorf("%s: got %+v", want.name, got)
				continue
			}
			for _, by := range got[0].By {
				if by.State != want.state || by.Status != want.status || by.Took <= 0 || by.Began < 0 || by.Began > 20000 {
					t.Errorf("%s: got %+v", want.name, by)
				}
			}
		}
		if by := all["read"][0].By[0]; by.Why == "" {
			t.Errorf("nothing says why: %+v", by)
		}
		if size := all["shop.js?v=2"][0].By[0].Size; size < 12000 || size > 13000 {
			t.Errorf("the script is %d bytes", size)
		}
		eventually(ctx, t, "it is said that two went wrong", func() bool { return wrong.Load() == 2 })
	}
	check(load(func() error { _, err := s.Open(ctx, site.URL); return err }))
	// A page that loads again has a list of its own.
	check(load(func() error {
		err := s.Go(ctx, "reload")
		eventually(ctx, t, "it starts again", func() bool { return served.Load() == 12 })
		return err
	}))

	speeds := s.Speeds(ctx)
	if len(speeds) != 6 {
		t.Fatalf("got %+v", speeds)
	}
	eventually(ctx, t, "each shows something", func() bool {
		return !slices.ContainsFunc(s.Speeds(ctx), func(speed Speed) bool {
			return speed.Problem != "" || speed.Answer <= 0 || speed.First < speed.Answer || speed.Loaded <= 0 || speed.Largest <= 0
		})
	})
	if err := s.Remove(ctx, 4); err != nil {
		t.Fatal(err)
	}
	for _, request := range s.Requests() {
		if slices.ContainsFunc(request.By, func(by Fetched) bool { return by.Pane == 4 }) {
			t.Errorf("%s is still of the pane that went", request.Name)
		}
	}
}

func TestTheEndOfAnAddress(t *testing.T) {
	for address, want := range map[string]string{
		"http://a.test": "/", "http://a.test/": "/", "http://a.test/?q=1": "/?q=1", "http://a.test/js/shop.js?v=2#x": "shop.js?v=2", "http://a.test/api/hours/": "hours/",
	} {
		if got := endOf(address); got != want {
			t.Errorf("%s is %q, not %q", address, got, want)
		}
	}
}

func TestWhatTheSpeedOfAPageIsAbout(t *testing.T) {
	ctx, s, _ := running(t)
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><meta name="viewport" content="width=device-width"><style>body { margin: 0; font: 16px/20px sans-serif } * { margin: 0 }</style>
			<button style="display: block; width: 100%; height: 60px" onclick="const until = performance.now() + 120; while (performance.now() < until);">Buy</button>
			<div id="room"></div><h1 style="font: 60px/80px sans-serif">Three loaves of rye</h1><p id="hours">Open from eight</p>
			<script>setTimeout(() => (room.style.height = '200px'), 700)</script>`))
	}))
	defer site.Close()
	if _, err := s.Open(ctx, site.URL); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	of := func(id int) Speed {
		for _, speed := range s.Speeds(ctx) {
			if speed.Pane == id {
				return speed
			}
		}
		return Speed{}
	}
	eventually(ctx, t, "it says what jumped", func() bool { return of(4).Jumps > 0 && len(of(4).Jumped) > 0 })
	speed := of(4)
	if speed.Big.Name != "h1" || speed.Press != 0 || !slices.ContainsFunc(speed.Jumped, func(part Part) bool { return part.Name == "h1" && part.By > 0 }) {
		t.Errorf("got %+v", speed)
	}
	if got, err := s.PointLayer(ctx, 4, speed.Big.Layer, true); err != nil || got.Name != "h1" || len(got.Shapes) != 6 {
		t.Errorf("the largest is %+v, %v", got, err)
	}
	if err := s.Input(ctx, 4, []Event{{Kind: "press", X: 50, Y: 30, Button: "left", Clicks: 1, Held: 1}, {Kind: "release", X: 50, Y: 30, Button: "left", Clicks: 1}}); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "it says how long the press took", func() bool { return of(4).Press >= 100 })
	if press := of(4).Press; press > 5000 {
		t.Errorf("the press took %v", press)
	}
}
