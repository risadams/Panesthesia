package panes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWhatACommandLineAsksFor(t *testing.T) {
	in := t.TempDir()
	site := filepath.Join(in, "example.com")
	if err := os.Mkdir(site, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, one := range []struct {
		arguments []string
		want      string
	}{
		{nil, ""},
		{[]string{""}, ""},
		{[]string{"--help"}, ""},
		{[]string{"localhost:5173"}, "localhost:5173"},
		{[]string{"-x", "localhost:5173", "other"}, "localhost:5173"},
		{[]string{"example.com"}, site}, // It is there, so it is what was meant.
		{[]string{"https://example.com"}, "https://example.com"},
		{[]string{"example.org"}, "example.org"},
		{[]string{"."}, in},
		{[]string{"./gone"}, filepath.Join(in, "gone")},
		{[]string{site}, site},
	} {
		if got, err := wishOf(one.arguments, in); err != nil || got != (Wish{Address: one.want}) {
			t.Errorf("%q asks for %+v, %v", one.arguments, got, err)
		}
	}
}

func TestALinkOnlyOpensAnAddress(t *testing.T) {
	for link, want := range map[string]Wish{
		"panesthesia://open?url=http%3A%2F%2Flocalhost%3A5173%2Fmenu%3Fa%3D1": {Address: "http://localhost:5173/menu?a=1"},
		"PANESTHESIA://open/?url=localhost:5173":                              {Address: "http://localhost:5173/"},
		"panesthesia://open?url=http://127.0.0.1:80/":                         {Address: "http://127.0.0.1:80/"},
		"panesthesia://open?url=http://[::1]:80/":                             {Address: "http://[::1]:80/"},
		"panesthesia://open?url=example.com":                                  {Address: "https://example.com/", Ask: true},
		"panesthesia://open?url=http://192.168.1.1/":                          {Address: "http://192.168.1.1/", Ask: true}, // Someone's router.
		"panesthesia://open?url=http://localhost.example.com/":                {Address: "http://localhost.example.com/", Ask: true},
		"panesthesia://open?url=http://localhost:1@example.com/":              {Address: "http://example.com/", Ask: true},
	} {
		// What was slipped in beside it changes nothing.
		for _, arguments := range [][]string{{link}, {link, `C:\`}, {"localhost:1", link}} {
			if got, err := wishOf(arguments, t.TempDir()); err != nil || got != want {
				t.Errorf("%q asks for %+v, %v", arguments, got, err)
			}
		}
	}
	for _, link := range []string{
		"panesthesia:", "panesthesia://", "panesthesia://open", "panesthesia://open?url=", "panesthesia://close?url=localhost",
		"panesthesia://open/more?url=localhost", "panesthesia://open?url=localhost&url=example.com",
		"panesthesia://open?url=file%3A%2F%2F%2Fetc%2Fpasswd", "panesthesia://open?url=C%3A%5C", "panesthesia://open?url=%2Fetc",
		"panesthesia://open?url=javascript%3Aalert(1)", "panesthesia://open?url=chrome%3A%2F%2Fsettings", "panesthesia://open?url=https%3A%2F%2Fa%E2%80%AEb.example",
		"panesthesia://open?url=localhost/" + strings.Repeat("x", longestLink),
	} {
		if got, err := wishOf([]string{link}, t.TempDir()); err == nil {
			t.Errorf("%.80q asks for %+v", link, got)
		}
	}
}

func TestAWishIsGrantedOnce(t *testing.T) {
	ctx, told := t.Context(), 0
	s := NewService(nil, t.TempDir(), Tell{Wished: func() { told++ }})
	s.Wants(nil, "")
	if told != 0 || s.Wished() != (Wish{}) {
		t.Errorf("nothing was wished for, and there is %+v", s.Wished())
	}
	s.Wants([]string{"panesthesia://open?url=one.example"}, "")
	first := s.Wished()
	s.Wants([]string{"panesthesia://open?url=two.example"}, "")
	second := s.Wished()
	if told != 2 || first.ID == second.ID || second.Address != "https://two.example/" {
		t.Fatalf("%+v, then %+v", first, second)
	}
	if at, err := s.Grant(ctx, first.ID, true); at != "" || err != nil || s.Wished() != second {
		t.Errorf("an answer to the first opened %q, %v", at, err)
	}
	if at, err := s.Grant(ctx, second.ID, false); at != "" || err != nil || s.Wished() != (Wish{}) {
		t.Errorf("no opened %q, %v", at, err)
	}
	s.Wants([]string{"panesthesia://"}, "")
	if at, err := s.Grant(ctx, s.Wished().ID, true); at != "" || err == nil {
		t.Errorf("a link that says nothing opened %q, %v", at, err)
	}
}

func TestACommandLineTakesThePlaceOfWhatWasOpen(t *testing.T) {
	ctx, s, site := running(t)
	s.kept.address = site + "/text"
	s.Wants([]string{site + "/layout"}, "")
	if at, err := s.Resume(ctx); at != "" || err != nil {
		t.Errorf("%q was opened first, %v", at, err)
	}
	if at, err := s.Grant(ctx, s.Wished().ID, true); err != nil || at != site+"/layout" {
		t.Fatalf("%q, %v", at, err)
	}
	s.Settle(ctx)
	ready(ctx, t, s, 1, "/layout")
}
