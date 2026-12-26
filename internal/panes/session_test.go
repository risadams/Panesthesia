package panes

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// signedIn is a site that knows people by a cookie, and says who it takes them for.
func signedIn(t *testing.T) string {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if as := r.URL.Query().Get("as"); as != "" {
			http.SetCookie(w, &http.Cookie{Name: "who", Value: as, Path: "/", MaxAge: 3600})
		}
		who := "nobody"
		if cookie, err := r.Cookie("who"); err == nil {
			who = cookie.Value
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = fmt.Fprintf(w, `<!doctype html><title>%s</title><a name="new" href="/new" target="_blank">New</a>`, who)
	}))
	t.Cleanup(site.Close)
	return site.URL
}

func TestAPaneHasASignInOfItsOwn(t *testing.T) {
	ctx, s, _ := running(t)
	site := signedIn(t)
	who := func(id int, want string) {
		t.Helper()
		eventually(ctx, t, fmt.Sprintf("pane %d is %s", id, want), func() bool {
			return ask(ctx, t, s, id, "document.title + '|' + (localStorage.who ?? '')") == `"`+want+`"`
		})
	}
	if _, err := s.Open(ctx, site+"/"); err != nil {
		t.Fatal(err)
	}
	ready(ctx, t, s, 1, "/")
	// One is shown, so that its pictures have to come from its new page.
	if err := s.Show(ctx, 1, 300, 300, 1); err != nil {
		t.Fatal(err)
	}
	anna, also, bert := reference[0], reference[1], reference[2]
	anna.Session, also.Session, bert.Session = "Anna", "Anna", "Bert"
	for _, pane := range []Pane{anna, also, bert} {
		if err := s.Change(ctx, pane); err != nil {
			t.Fatal(err)
		}
		ready(ctx, t, s, pane.ID, "/")
	}
	ask(ctx, t, s, 1, "document.cookie = 'who=anna; path=/'; localStorage.who = 'a'")
	ask(ctx, t, s, 3, "document.cookie = 'who=bert; path=/'; localStorage.who = 'b'")
	if err := s.Go(ctx, "reload"); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[int]string{1: "anna|a", 2: "anna|a", 3: "bert|b", 4: "nobody|"} {
		who(id, want)
	}
	page, _ := s.page(1)
	page.mu.Lock()
	if !page.streaming || page.width != 300 {
		t.Error("the pane's new page isn't shown")
	}
	page.mu.Unlock()

	stored, err := s.Stored(ctx, 1)
	if err != nil || stored.Session != "Anna" || len(stored.Items) != 2 || stored.Items[0].Kind != "cookie" {
		t.Fatalf("stored for Anna is %+v (%v)", stored, err)
	}
	if value, err := s.StoredValue(ctx, 1, stored.Items[0]); err != nil || value != "anna" { // It is covered until it is asked for.
		t.Errorf("Anna's cookie is %q (%v)", value, err)
	}
	if err := s.ClearSite(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if err := s.Go(ctx, "reload"); err != nil {
		t.Fatal(err)
	}
	who(2, "nobody|")
	who(3, "bert|b")

	// What a pane doesn't do in the profile it doesn't do here: open a window, know this computer's place, or
	// get at a file.
	pressNamed(ctx, t, s, 3, "new")
	eventually(ctx, t, "the window opens in the pane", func() bool { return ask(ctx, t, s, 3, "location.pathname") == `"/new"` })
	var place string
	evaluateLater(ctx, t, mustPage(t, s, 3), `new Promise((done) => navigator.geolocation.getCurrentPosition(() => done('told'), ({ code }) => done('refused ' + code)))`, &place)
	if !strings.HasPrefix(place, "refused") {
		t.Errorf("the page was %s where this computer is", place)
	}

	// Once nobody uses it, it is forgotten.
	bert.Session = ""
	if err := s.Change(ctx, bert); err != nil {
		t.Fatal(err)
	}
	who(3, "nobody|")
	bert.Session = "Bert"
	if err := s.Change(ctx, bert); err != nil {
		t.Fatal(err)
	}
	who(3, "nobody|")
	for _, wrong := range []string{" x", "x\n", strings.Repeat("x", 61)} {
		bert.Session = wrong
		if s.Change(ctx, bert) == nil {
			t.Errorf("%q was accepted", wrong)
		}
	}
	// It isn't written to the profile, where it would last.
	if found, _ := filepath.Glob(filepath.Join(s.profile, "**", "*Anna*")); len(found) > 0 {
		t.Errorf("the profile has %v", found)
	}
}

func mustPage(t *testing.T, s *Service, id int) *page {
	t.Helper()
	page, err := s.page(id)
	if err != nil {
		t.Fatal(err)
	}
	return page
}
