package panes

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// beating serves a page that counts by itself, and says what loaded it.
func beating(t *testing.T) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><meta name="viewport" content="width=device-width"><p>` + r.URL.Path + `</p>
			<button style="position:fixed;inset:0;width:100%" onclick="this.textContent = 'pressed'">0</button>
			<script>beats = 0; born = Math.random(); setInterval(() => beats++, 10)</script>`))
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func at(ctx context.Context, t *testing.T, s *Service, id int, path string) {
	t.Helper()
	eventually(ctx, t, "the pane is at "+path, func() bool {
		page, err := s.page(id)
		if err != nil {
			t.Fatal(err)
		}
		return strings.HasSuffix(page.where.address(), path) && ask(ctx, t, s, id, "location.pathname + document.readyState") == `"`+path+`complete"`
	})
}

// beats reports whether a pane's page is running.
func beats(ctx context.Context, t *testing.T, s *Service, id int) bool {
	t.Helper()
	before := ask(ctx, t, s, id, "beats")
	time.Sleep(200 * time.Millisecond)
	return ask(ctx, t, s, id, "beats") != before
}

func TestPanesAreAddedAndRemoved(t *testing.T) {
	ctx, s, _ := running(t)
	site := beating(t)
	if _, err := s.Open(ctx, site+"/shop"); err != nil {
		t.Fatal(err)
	}
	at(ctx, t, s, 1, "/shop")
	added, err := s.Add(ctx, Pane{ID: 3, Width: 640, Height: 700, Scheme: "dark"})
	if err != nil {
		t.Fatal(err)
	}
	if added.ID != 7 {
		t.Errorf("it is pane %d", added.ID)
	}
	at(ctx, t, s, 7, "/shop")
	if got := ask(ctx, t, s, 7, "innerWidth + ' ' + matchMedia('(prefers-color-scheme: dark)').matches"); got != `"640 true"` {
		t.Errorf("the new pane is %s", got)
	}
	if err := s.Show(ctx, 7, 320, 350, 1); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "the new pane has a picture", func() bool { return s.frames.has(7) })

	for _, id := range []int{1, 2, 3, 4, 5, 6} {
		if err := s.Remove(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Input(ctx, 7, []Event{{Kind: "press", X: 50, Y: 50, Button: "left", Clicks: 1, Held: 1}, {Kind: "release", X: 50, Y: 50, Button: "left", Clicks: 1}}); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "the one that is left is pressed", func() bool {
		return ask(ctx, t, s, 7, "document.querySelector('button').textContent") == `"pressed"`
	})
	if err := s.Remove(ctx, 7); err != nil {
		t.Fatal(err)
	}
	if s.frames.has(7) {
		t.Error("its picture was kept")
	}
	all, err := s.Panes(ctx)
	if err != nil || all == nil || len(all) != 0 {
		t.Errorf("there are still %v, %v", all, err)
	}
	if _, err := s.Open(ctx, site+"/none"); err != nil {
		t.Errorf("with no panes an address isn't opened: %v", err)
	}
	if err := s.Go(ctx, "reload"); err != nil {
		t.Error(err)
	}
	if added, err = s.Add(ctx, Pane{Width: 400, Height: 600}); err != nil || added.ID != 8 {
		t.Errorf("got %v, %v", added, err)
	}
	if _, err = s.Add(ctx, Pane{Width: 100, Height: 600}); err == nil {
		t.Error("a pane can be too narrow")
	}
}

func (f *frames) has(pane int) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, there := f.newest[pane]
	return there
}

func TestTheOthersSleepWhileOnePaneHasFocus(t *testing.T) {
	ctx, s, _ := running(t)
	site := beating(t)
	if _, err := s.Open(ctx, site+"/home"); err != nil {
		t.Fatal(err)
	}
	for _, pane := range reference {
		at(ctx, t, s, pane.ID, "/home")
	}
	s.Together([]int{1, 2, 3, 4, 5}) // Six is on its own.
	if err := s.Show(ctx, 2, 215, 466, 1); err != nil {
		t.Fatal(err)
	}
	if err := s.Focus(ctx, 5, 1500, 900); err != nil {
		t.Fatal(err)
	}
	if got := ask(ctx, t, s, 5, "innerWidth + ' ' + innerHeight"); got != `"1500 900"` {
		t.Errorf("the pane with focus is %s", got)
	}
	if !beats(ctx, t, s, 5) {
		t.Error("the pane with focus has stopped")
	}
	for _, id := range []int{1, 2, 3, 4, 6} {
		if beats(ctx, t, s, id) {
			t.Errorf("pane %d is still running", id)
		}
	}
	if two, _ := s.page(2); two.streaming {
		t.Error("a pane that sleeps is still drawn")
	}
	if all, _ := s.Panes(ctx); all[4] != reference[4] {
		t.Errorf("its own size was lost: %v", all[4])
	}

	// It goes elsewhere, and focus moves on before the others have seen it.
	if _, err := s.Open(ctx, site+"/shop"); err != nil {
		t.Fatal(err)
	}
	at(ctx, t, s, 5, "/shop")
	if err := s.Focus(ctx, 1, 0, 0); err != nil {
		t.Fatal(err)
	}
	at(ctx, t, s, 1, "/shop")
	if got := ask(ctx, t, s, 1, "innerWidth"); got != "390" {
		t.Errorf("it doesn't keep its own width: %s", got)
	}
	if beats(ctx, t, s, 5) {
		t.Error("the one that had focus is still running")
	}
	if err := s.Focus(ctx, 0, 0, 0); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int{1, 2, 3, 4, 5} {
		at(ctx, t, s, id, "/shop")
		if !beats(ctx, t, s, id) {
			t.Errorf("pane %d didn't wake", id)
		}
	}
	at(ctx, t, s, 6, "/home")
	if got := ask(ctx, t, s, 5, "innerWidth"); got != "1280" {
		t.Errorf("it didn't get its own width back: %s", got)
	}
	if two, _ := s.page(2); !two.streaming {
		t.Error("a pane that woke isn't drawn")
	}
}

func TestWhatThePaneWithFocusDidIsMadeUpFor(t *testing.T) {
	ctx, s, _ := running(t)
	site := beating(t)
	if _, err := s.Open(ctx, site+"/home"); err != nil {
		t.Fatal(err)
	}
	for _, pane := range reference {
		at(ctx, t, s, pane.ID, "/home")
	}
	born := map[int]string{}
	see := func() {
		for _, pane := range reference {
			born[pane.ID] = ask(ctx, t, s, pane.ID, "born")
		}
	}

	see()
	if err := s.Focus(ctx, 4, 0, 0); err != nil {
		t.Fatal(err)
	}
	if err := s.Focus(ctx, 0, 0, 0); err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	if got := ask(ctx, t, s, 2, "born"); got != born[2] {
		t.Error("a pane was loaded again for nothing")
	}

	if err := s.Focus(ctx, 4, 0, 0); err != nil {
		t.Fatal(err)
	}
	if err := s.Go(ctx, "reload"); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "the pane with focus is loaded again", func() bool {
		now := ask(ctx, t, s, 4, "document.readyState === 'complete' ? born : null")
		return now != "null" && now != born[4]
	})
	style, dressed, err := s.Restyle(ctx, "p { color: rgb(1, 2, 3) }", []int{2, 4})
	if err != nil || dressed[0].Problem == "" || dressed[1].Problem != "" {
		t.Fatalf("got %v, %v", dressed, err)
	}
	if err := s.Focus(ctx, 0, 0, 0); err != nil {
		t.Fatal(err)
	}
	for _, pane := range reference {
		eventually(ctx, t, "every pane is loaded again", func() bool {
			now := ask(ctx, t, s, pane.ID, "typeof born === 'number' ? born : null")
			return now != "null" && now != born[pane.ID]
		})
	}
	colour := "getComputedStyle(document.querySelector('p')).color"
	eventually(ctx, t, "the CSS reaches the pane that slept", func() bool { return ask(ctx, t, s, 2, colour) == `"rgb(1, 2, 3)"` })
	if err := s.Focus(ctx, 4, 0, 0); err != nil {
		t.Fatal(err)
	}
	if err := s.Undress(ctx, style); err != nil {
		t.Fatal(err)
	}
	if err := s.Focus(ctx, 0, 0, 0); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "and leaves it", func() bool { return ask(ctx, t, s, 2, colour) == `"rgb(0, 0, 0)"` })
}

func TestAPaneThatWasRemovedComesBack(t *testing.T) {
	ctx, s, _ := running(t)
	site := beating(t)
	if _, err := s.Open(ctx, site+"/shop"); err != nil {
		t.Fatal(err)
	}
	at(ctx, t, s, 1, "/shop")
	at(ctx, t, s, 2, "/shop")
	s.mu.Lock()
	second, last := s.panes[1], s.panes[5]
	s.mu.Unlock()
	second.Scheme = "dark"
	for _, id := range []int{2, 6} {
		if err := s.Remove(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	for _, step := range []struct {
		pane       Pane
		at, id     int
		where, now string
		order      []int
	}{
		{last, 99, 7, "", "/shop", []int{1, 3, 4, 5, 7}}, // There are fewer by now.
		{second, 1, 8, site + "/hours", "/hours", []int{1, 8, 3, 4, 5, 7}},
	} {
		back, err := s.Restore(ctx, step.pane, step.at, step.where)
		if err != nil {
			t.Fatal(err)
		}
		if back.ID != step.id || back.Width != step.pane.Width || back.Scheme != step.pane.Scheme {
			t.Errorf("%+v came back as %+v", step.pane, back)
		}
		at(ctx, t, s, back.ID, step.now)
		if got := s.ids(); !slices.Equal(got, step.order) {
			t.Errorf("the panes are %v, not %v", got, step.order)
		}
	}
	if got := ask(ctx, t, s, 8, "innerWidth + ' ' + matchMedia('(prefers-color-scheme: dark)').matches"); got != fmt.Sprintf(`"%d true"`, second.Width) {
		t.Errorf("the second is %s", got)
	}
	at(ctx, t, s, 1, "/shop") // One that comes back elsewhere takes nobody along.
	if _, err := s.Restore(ctx, second, 1, "file:///C:/secret.txt"); err == nil {
		t.Error("a pane came back to a file")
	}
}

func TestAPaneIsAddedAndRemovedWithFocus(t *testing.T) {
	ctx, s, _ := running(t)
	if _, err := s.Open(ctx, beating(t)+"/home"); err != nil {
		t.Fatal(err)
	}
	at(ctx, t, s, 1, "/home")
	at(ctx, t, s, 3, "/home")
	if err := s.Focus(ctx, 1, 0, 0); err != nil {
		t.Fatal(err)
	}
	added, err := s.Add(ctx, Pane{Width: 700, Height: 500})
	if err != nil {
		t.Fatal(err)
	}
	at(ctx, t, s, added.ID, "/home")
	if !s.Sleeps(1) || s.Sleeps(added.ID) || beats(ctx, t, s, 1) {
		t.Error("the new pane didn't take focus")
	}
	if err := s.Remove(ctx, added.ID); err != nil {
		t.Fatal(err)
	}
	if !beats(ctx, t, s, 1) || !beats(ctx, t, s, 3) {
		t.Error("the others didn't wake")
	}
}

func TestAPaneThatWaitsForAnAnswerCanSleepAndGo(t *testing.T) {
	ctx, s, _ := running(t)
	if _, err := s.Open(ctx, beating(t)+"/home"); err != nil {
		t.Fatal(err)
	}
	at(ctx, t, s, 1, "/home")
	at(ctx, t, s, 2, "/home")
	for _, id := range []int{1, 2} {
		page, _ := s.page(id)
		if err := page.Send("Runtime.evaluate", map[string]any{"expression": "alert('here')"}); err != nil {
			t.Fatal(err)
		}
		eventually(ctx, t, "it asks", page.stopped.Load)
	}
	quick, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	for _, id := range []int{4, 0} {
		if err := s.Focus(quick, id, 0, 0); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []int{1, 2} {
		if err := s.Remove(quick, id); err != nil {
			t.Fatal(err)
		}
	}
	s.questions.mu.Lock()
	defer s.questions.mu.Unlock()
	if len(s.questions.open) != 0 {
		t.Error("a pane that is gone still asks")
	}
}
