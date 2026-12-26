package panes

import (
	"testing"
	"time"
)

func TestAnotherTabHasNothingToGoBackTo(t *testing.T) {
	ctx, s, site := running(t)
	for _, path := range []string{"/text", "/layout"} {
		if _, err := s.Open(ctx, site+path); err != nil {
			t.Fatal(err)
		}
		s.Settle(ctx)
		ready(ctx, t, s, 1, path)
	}
	// where waits until every pane is there, and says whether it could go back.
	where := func(address string, back bool) {
		t.Helper()
		for end := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
			right := 0
			for _, place := range s.Places() {
				if place.Address == address && place.Back == back && !place.Forward {
					right++
				}
			}
			if right == len(reference) {
				return
			}
			if time.Now().After(end) {
				t.Fatalf("they are at %+v", s.Places())
			}
		}
	}
	where(site+"/layout", true)
	if full, err := s.Turn(ctx, site+"/text"); err != nil || full != site+"/text" {
		t.Fatalf("%q, %v", full, err)
	}
	where(site+"/text", false)
}
