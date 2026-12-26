package panes

import "testing"

func TestWhereAPaneCanBePut(t *testing.T) {
	for spot, can := range map[string]bool{"": true, "0,0": true, "120,40": true, "99999,99999": true, "-1,0": false, "1": false, "1, 2": false, "100000,0": false, "1,2\n": false, "a,b": false} {
		if err := (Pane{Width: 500, Height: 600, Spot: spot}).check(); (err == nil) != can {
			t.Errorf("%q: %v", spot, err)
		}
	}
}

func TestMovingAPaneLeavesItsPageAlone(t *testing.T) {
	ctx, s, site := running(t)
	if _, err := s.Open(ctx, site+"/text"); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	ready(ctx, t, s, 1, "/text")
	ask(ctx, t, s, 1, "window.sized = 0, addEventListener('resize', () => window.sized++), 1")
	s.mu.Lock()
	pane := s.panes[0]
	s.mu.Unlock()
	pane.Spot = "300,20"
	if err := s.Change(ctx, pane); err != nil {
		t.Fatal(err)
	}
	if got := ask(ctx, t, s, 1, "window.sized"); got != "0" {
		t.Errorf("the page was resized %s times", got)
	}
	if all, _ := s.Each(); all[0].Spot != "300,20" {
		t.Errorf("it is at %q", all[0].Spot)
	}
}
