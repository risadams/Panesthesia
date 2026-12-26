package panes

import (
	"net"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type traveller struct {
	mu     sync.Mutex
	places map[int]Place
}

func (w *traveller) at(id int) Place {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.places[id]
}

func travellerOf(s *Service) *traveller {
	w := &traveller{places: map[int]Place{}}
	// The panes say where they are as they start. Nobody else changes who is told while they run.
	for busy := true; busy; time.Sleep(10 * time.Millisecond) {
		s.sayMu.Lock()
		busy = len(s.toSay) > 0
		s.sayMu.Unlock()
		for _, page := range s.pages {
			page.where.mu.Lock()
			busy = busy || page.where.busy || page.where.loading.Load()
			page.where.mu.Unlock()
		}
	}
	s.tell.Went = func(place Place) { w.mu.Lock(); w.places[place.Pane] = place; w.mu.Unlock() }
	return w
}

func TestBackForwardAndReload(t *testing.T) {
	ctx, s, site := running(t)
	w := travellerOf(s)
	every := func(path string, back, forward bool, but ...int) {
		t.Helper()
		for _, pane := range reference {
			if len(but) > 0 && pane.ID == but[0] {
				continue
			}
			var got Place
			eventually(ctx, t, "every pane is at "+path, func() bool {
				got = w.at(pane.ID)
				got.Turn = 0
				return got == Place{Pane: pane.ID, Address: site + path, Back: back, Forward: forward}
			})
			ready(ctx, t, s, pane.ID, strings.Split(path, "#")[0])
		}
	}
	travel := func(where string) {
		t.Helper()
		if err := s.Go(ctx, where); err != nil {
			t.Fatal(err)
		}
	}
	travel("back") // Nowhere to go.
	for _, path := range []string{"/text", "/layout"} {
		if _, err := s.Open(ctx, site+path); err != nil {
			t.Fatal(err)
		}
		every(path, path != "/text", false)
	}
	travel("back")
	every("/text", false, true)
	travel("back") // Not to the empty page that it began with.
	every("/text", false, true)
	travel("forward")
	every("/layout", true, false)
	for _, pane := range reference { // The page goes somewhere by itself.
		ask(ctx, t, s, pane.ID, "location.hash = 'here'; window.kept = true")
	}
	every("/layout#here", true, false)
	travel("reload")
	for _, pane := range reference {
		eventually(ctx, t, "it is loaded again", func() bool { return ask(ctx, t, s, pane.ID, "String(window.kept)") == `"undefined"` })
	}
	every("/layout#here", true, false)

	// One that is on its own goes alone, and the others leave it where it is.
	s.Together([]int{1, 2, 3, 4, 6})
	act(ctx, t, s, 5, Event{Kind: "move", X: 1, Y: 1})
	travel("back")
	eventually(ctx, t, "pane 5 is back", func() bool { return w.at(5).Address == site+"/layout" })
	every("/layout#here", true, false, 5)
	act(ctx, t, s, 1, Event{Kind: "press", X: 1, Y: 1, Button: "left", Held: 1, Clicks: 1}, Event{Kind: "release", X: 1, Y: 1, Button: "left", Clicks: 1})
	travel("back")
	every("/layout", true, true, 5)
	time.Sleep(200 * time.Millisecond)
	if got := w.at(5); got.Address != site+"/layout" || !got.Forward {
		t.Errorf("pane 5 is at %+v", got)
	}
	if s.Go(ctx, "sideways") == nil {
		t.Error("it can't go sideways")
	}
}

func TestPlacesAreWhatWasSaid(t *testing.T) {
	ctx, s, site := running(t)
	w := travellerOf(s)
	if _, err := s.Open(ctx, site+"/text"); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "every pane has loaded", func() bool {
		all := s.Places()
		for _, place := range all {
			if place.Loading || place.Address != site+"/text" || place != w.at(place.Pane) || place.Turn == 0 {
				return false
			}
		}
		return len(all) == len(reference)
	})
}

func TestAnAddressWhereNothingAnswers(t *testing.T) {
	ctx, s, _ := running(t)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	free := listener.Addr().String()
	_ = listener.Close()
	if _, err := s.Open(ctx, free); err == nil || err.Error() != "nothing answers at "+free+". Is its server running" {
		t.Errorf("got %v", err)
	}
	// The browser looks up nothing for this name, whatever the network.
	if _, err := s.Open(ctx, "http://nowhere.invalid"); err == nil || err.Error() != "there is no site called nowhere.invalid" {
		t.Errorf("got %v", err)
	}
}

func TestAPageThatCrashes(t *testing.T) {
	ctx, s, site := running(t)
	w := travellerOf(s)
	if _, err := s.Open(ctx, site+"/text"); err != nil {
		t.Fatal(err)
	}
	ready(ctx, t, s, 5, "/text")
	ready(ctx, t, s, 6, "/text")
	ask(ctx, t, s, 6, "window.typed = 'kept'")
	page, _ := s.page(5)
	// This ends the page's process, which looks the same from here. A real crash does too, but a
	// system that keeps a dump of it may take a long time before it lets the browser know.
	_ = page.Send("Page.navigate", map[string]any{"url": "chrome://kill"})
	defer func() {
		if t.Failed() {
			t.Logf("it crashed: %v. The window was told %+v", page.where.crashed.Load(), w.at(5))
		}
	}()
	eventually(ctx, t, "it says so", func() bool { return w.at(5).Crashed && w.at(5).Address == site+"/text" })
	began := time.Now()
	act(ctx, t, s, 5, click(50, 50)...)
	if took := time.Since(began); took > time.Second {
		t.Errorf("pressing it took %v", took)
	}
	if err := s.Revive(ctx, 5); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "it is back", func() bool { return !w.at(5).Crashed })
	ready(ctx, t, s, 5, "/text")
	if kept := ask(ctx, t, s, 6, "window.typed"); kept != `"kept"` {
		t.Errorf("another pane was loaded again too, and has %s", kept)
	}
	if err := s.Revive(ctx, 99); err == nil {
		t.Error("a pane that isn't there was loaded again")
	}
}

func TestABrowserThatStops(t *testing.T) {
	ctx, s, site := running(t)
	stopped := make(chan struct{}, 1)
	s.mu.Lock()
	s.tell.Stopped = func() { stopped <- struct{}{} }
	s.mu.Unlock()
	process, err := os.FindProcess(s.browser.ID())
	if err != nil {
		t.Fatal(err)
	}
	if err := process.Kill(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-stopped:
	case <-ctx.Done():
		t.Fatal("nobody was told")
	}
	if _, err := s.Panes(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open(ctx, site+"/text"); err != nil {
		t.Fatal(err)
	}
	ready(ctx, t, s, 1, "/text")
	// Closing it on purpose is no news.
	if err := s.ServiceShutdown(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	if len(stopped) > 0 {
		t.Error("it said that the browser stopped when it was closed")
	}
}

// Another site has another process, and for a moment on the way there the browser has no page to ask.
func TestGoingBackWhileAnotherSiteOpens(t *testing.T) {
	ctx, s, site := running(t)
	other := strings.Replace(site, "127.0.0.1", "localhost", 1)
	if _, err := s.Open(ctx, site+"/text"); err != nil {
		t.Fatal(err)
	}
	for round := range 12 {
		if _, err := s.Open(ctx, other+"/text"); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Duration(round*8) * time.Millisecond)
		if err := s.Go(ctx, "back"); err != nil {
			t.Errorf("round %d: %v", round, err)
		}
	}
}

// What an agent may read depends on where a pane is, so nothing is said of that while it is being found
// out. That takes a moment that is too short to meet by chance.
func TestWhereAPaneIsIsWaitedFor(t *testing.T) {
	s := &Service{pages: map[int]*page{1: {}}}
	where := &s.pages[1].where
	where.busy, where.last = true, Place{Pane: 1, Address: "http://before.test/"}
	go func() {
		time.Sleep(100 * time.Millisecond)
		where.mu.Lock()
		defer where.mu.Unlock()
		where.busy, where.last = false, Place{Pane: 1, Address: "http://now.test/"}
	}()
	if _, places := s.Each(); places[1].Address != "http://now.test/" {
		t.Errorf("the pane is said to be at %s", places[1].Address)
	}
}

func TestAPageIsOpenedInTheEverydayBrowser(t *testing.T) {
	ctx, s, url := running(t)
	var opened atomic.Value
	s.tell.Linked = func(address string) { opened.Store(address) }
	if err := s.OpenOutside(1); err == nil {
		t.Error("a pane without a page was opened")
	}
	if err := s.OpenOutside(99); err == nil {
		t.Error("a pane that isn't there was opened")
	}
	if _, err := s.Open(ctx, url+"/?loaf=rye#crust"); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	if err := s.OpenOutside(1); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "it is opened", func() bool { return opened.Load() == url+"/?loaf=rye#crust" })
}
