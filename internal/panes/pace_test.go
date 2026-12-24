package panes

import (
	"fmt"
	"testing"
	"testing/synctest"
	"time"
)

func TestPicturesComeNoFasterThanThePace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var p pacer
		start := time.Now()
		var at []time.Duration
		got := func() { at = append(at, time.Since(start)) }
		if p.after(paceIdle, got) {
			t.Error("the first one waited")
		}
		for range 2 {
			if !p.after(paceIdle, got) {
				t.Error("the next ones didn't wait")
			}
		}
		time.Sleep(time.Second)
		synctest.Wait()
		if want := fmt.Sprint([]time.Duration{0, paceIdle, 2 * paceIdle}); fmt.Sprint(at) != want {
			t.Errorf("they came at %v, not %s", at, want)
		}
		if p.after(paceIdle, got) {
			t.Error("one after a rest waited")
		}

		// Something is done in it.
		at, start = nil, time.Now()
		p.after(paceIdle, got)
		p.after(paceIdle, got)
		time.Sleep(10 * time.Millisecond)
		synctest.Wait()
		p.rouse()
		if p.after(paceIdle, got) {
			t.Error("the first one after that waited")
		}
		time.Sleep(time.Second)
		synctest.Wait()
		if want := fmt.Sprint([]time.Duration{10 * time.Millisecond, 10 * time.Millisecond, 10 * time.Millisecond}); fmt.Sprint(at) != want {
			t.Errorf("they came at %v, not %s", at, want)
		}
	})
}

func TestThePaneThatIsUsedIsTheQuickest(t *testing.T) {
	ctx, s, site := running(t)
	if _, err := s.Open(ctx, site+"/animation"); err != nil {
		t.Fatal(err)
	}
	for _, pane := range reference {
		if err := s.Show(ctx, pane.ID, pane.Width/4, pane.Height/4, 1); err != nil {
			t.Fatal(err)
		}
	}
	paces := func(want map[int]time.Duration, others time.Duration) {
		t.Helper()
		for _, pane := range reference {
			page, _ := s.page(pane.ID)
			expected, there := want[pane.ID]
			if !there {
				expected = others
			}
			if got := s.pace(page); got != expected {
				t.Errorf("pane %d rests %v, not %v", pane.ID, got, expected)
			}
		}
	}
	paces(nil, paceFollowed)
	pressAt(ctx, t, s, 5, 5, 5)
	repeated(ctx, t, s)
	time.Sleep(attention + 100*time.Millisecond)
	paces(map[int]time.Duration{5: paceUsed}, paceIdle)
	s.InFront(false)
	paces(nil, paceIdle)
	s.InFront(true)
	page, _ := s.page(2)
	page.settler.touch()
	paces(map[int]time.Duration{5: paceUsed, 2: paceFollowed}, paceIdle)
}
