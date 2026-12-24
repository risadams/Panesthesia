package windowplace

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestWhatWasKept(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window.json")
	if _, ok := Read(path); ok {
		t.Error("there was a place before anything was kept")
	}
	for written, want := range map[string]bool{
		`{"X":-1900,"Y":20,"Width":1500,"Height":900}`:             true,
		`{"X":0,"Y":0,"Width":1500,"Height":900,"Maximised":true}`: true,
		`{"X":0,"Y":0,"Width":10,"Height":900}`:                    false,
		`{"X":0,"Y":0,"Width":1500,"Height":900000}`:               false,
		`{"X":99999999,"Y":0,"Width":1500,"Height":900}`:           false,
		`{"X":0,`: false,
		`{}`:      false,
		``:        false,
	} {
		if err := os.WriteFile(path, []byte(written), 0o600); err != nil {
			t.Fatal(err)
		}
		if got, ok := Read(path); ok != want {
			t.Errorf("%s gives %v, %v", written, got, ok)
		}
	}
}

func TestReachable(t *testing.T) {
	screens := []Rect{{0, 0, 1920, 1080}, {-2560, -200, 2560, 1440}}
	for window, want := range map[Rect]bool{
		{100, 100, 1280, 800}:    true,
		{-8, -8, 1936, 1056}:     true,
		{-2000, -150, 1280, 800}: true,
		{1870, 100, 1280, 800}:   false, // Too little of it.
		{100, 1060, 1280, 800}:   false, // Its top is under the taskbar.
		{100, -600, 1280, 800}:   false, // Its top is above the screen.
		{3000, 100, 1280, 800}:   false,
	} {
		if Reachable(window, screens) != want {
			t.Errorf("%v: got %v", window, !want)
		}
	}
	if Reachable(Rect{0, 0, 1280, 800}, nil) {
		t.Error("it is on a screen that isn't there")
	}
}

func TestMiddle(t *testing.T) {
	if got := Middle(Rect{100, 0, 1920, 1040}, 1280, 800); got != (Rect{420, 120, 1280, 800}) {
		t.Errorf("got %v", got)
	}
	if got := Middle(Rect{0, 30, 1024, 700}, 1280, 800); got != (Rect{0, 30, 1024, 700}) {
		t.Errorf("on a small screen, got %v", got)
	}
}

func TestItIsKeptOnceItRests(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new", "window.json") // Its folder isn't there yet.
	// Its clock stands still until a file is written, however long that takes.
	synctest.Test(t, func(t *testing.T) {
		var now atomic.Value
		var looks atomic.Int32
		k := NewKeeper(path, Place{}, func() (Place, bool) {
			looks.Add(1)
			place, ok := now.Load().(Place)
			return place, ok && place.Width > 0
		})
		rest := func(place Place) Place {
			t.Helper()
			now.Store(place)
			for range 5 {
				k.Moved()
			}
			time.Sleep(2 * soon)
			synctest.Wait()
			got, _ := Read(path)
			return got
		}
		normal := Place{Rect: Rect{40, 50, 1300, 850}}
		if got := rest(normal); got != normal {
			t.Errorf("got %v", got)
		}
		if n := looks.Load(); n != 1 {
			t.Errorf("it was looked at %d times", n)
		}
		large := normal
		large.Maximised = true
		if got := rest(Place{Rect{-8, -8, 1936, 1056}, true}); got != large {
			t.Errorf("maximised, got %v", got)
		}
		if got := rest(Place{}); got != large {
			t.Errorf("minimised, got %v", got)
		}
	})
}
