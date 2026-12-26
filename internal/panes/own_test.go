package panes

import (
	"strings"
	"testing"
)

func TestWhereAPaneWithItsOwnSiteGoes(t *testing.T) {
	const local = "http://localhost:5173/menu?day=2#top"
	for _, one := range []struct {
		pane Pane
		want string
	}{
		{Pane{}, local},
		{Pane{Own: "example.com"}, "https://example.com/menu?day=2#top"},
		{Pane{Own: "http://staging.example.com:8080/about"}, "http://staging.example.com:8080/menu?day=2#top"},
		{Pane{Own: "example.com/about", Stays: true}, "https://example.com/about"},
	} {
		if got := one.pane.where(local); got != one.want {
			t.Errorf("%+v goes to %s, not %s", one.pane, got, one.want)
		}
	}
	live, plain, stays := Pane{Own: "example.com"}, Pane{}, Pane{Own: "example.org", Stays: true}
	for _, one := range []struct {
		pane, leader Pane
		at, now      string
		want         string
	}{
		{plain, plain, local, "http://localhost:5173/", local},
		{live, plain, local, "https://example.com/", "https://example.com/menu?day=2#top"},
		{plain, live, "https://example.com/hours", "http://localhost:5173/menu", "http://localhost:5173/hours"},
		{stays, plain, local, "https://example.org/", ""},
		{plain, stays, "https://example.org/x", local, ""},
	} {
		if got := one.pane.after(one.leader, one.at, one.now); got != one.want {
			t.Errorf("%+v goes to %q after %+v, not %q", one.pane, got, one.leader, one.want)
		}
	}
	for _, wrong := range []string{"javascript:alert(1)", "file:///C:/x", "https://me:secret@example.com", "two words"} {
		if checkOwn(wrong) == nil {
			t.Errorf("%q was accepted", wrong)
		}
	}
}

func TestAPaneKeepsToItsOwnSite(t *testing.T) {
	ctx, s, site := running(t)
	other := strings.Replace(site, "127.0.0.1", "localhost", 1)
	if other == site {
		t.Fatalf("the test site is at %s", site)
	}
	is := func(id int, want string) {
		t.Helper()
		eventually(ctx, t, "a pane is at "+want, func() bool {
			page, _ := s.page(id)
			return page.where.address() == want
		})
	}
	if _, err := s.Open(ctx, site+"/text"); err != nil {
		t.Fatal(err)
	}
	is(1, site+"/text")
	is(2, site+"/text")
	live, stays := reference[0], reference[1]
	live.Own, stays.Own, stays.Stays = other, other+"/layout", true
	for _, pane := range []Pane{live, stays} {
		if err := s.Change(ctx, pane); err != nil {
			t.Fatal(err)
		}
	}
	is(1, other+"/text")
	is(2, other+"/layout")
	if _, err := s.Open(ctx, site+"/scroll"); err != nil {
		t.Fatal(err)
	}
	is(1, other+"/scroll")
	is(3, site+"/scroll")
	is(2, other+"/layout")
	if got := s.common(); got != site+"/scroll" {
		t.Errorf("the others are said to be at %s", got)
	}

	// Focus on one, go elsewhere there, and each follows on its own site.
	if err := s.Focus(ctx, 1, 0, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open(ctx, site+"/text"); err != nil {
		t.Fatal(err)
	}
	is(1, other+"/text")
	if err := s.Focus(ctx, 0, 0, 0); err != nil {
		t.Fatal(err)
	}
	is(3, site+"/text")
	is(2, other+"/layout")

	// One that is added has it from the start, and one that gives it up goes to the others.
	added, err := s.Add(ctx, Pane{Width: 500, Height: 500, Own: other})
	if err != nil {
		t.Fatal(err)
	}
	is(added.ID, other+"/text")
	live.Own = ""
	if err := s.Change(ctx, live); err != nil {
		t.Fatal(err)
	}
	is(1, site+"/text")
}
