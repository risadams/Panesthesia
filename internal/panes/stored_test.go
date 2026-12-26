package panes

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestWhatASiteHasStored(t *testing.T) {
	ctx, s, _ := running(t)
	if _, err := s.Stored(ctx, 1); err == nil {
		t.Error("an empty pane has a site")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			return
		}
		if len(r.Cookies()) == 0 {
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "abc", HttpOnly: true, SameSite: http.SameSiteLaxMode, Path: "/"})
			http.SetCookie(w, &http.Cookie{Name: "seen", Value: "yes", MaxAge: 3600, Path: "/"})
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><title>Shop</title><script>localStorage.basket = '["rye"]'; localStorage.long = 'x'.repeat(5000)
			sessionStorage.width = innerWidth; indexedDB.open('bread').onupgradeneeded = (e) => e.target.result.createObjectStore('loaves').put('x'.repeat(9999), 1)</script>`))
	}))
	defer server.Close()
	if _, err := s.Open(ctx, server.URL); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	named := func(pane int) map[string]Item {
		t.Helper()
		got, err := s.Stored(ctx, pane)
		if err != nil {
			t.Fatal(err)
		}
		if got.Site != server.URL {
			t.Errorf("the site is %q", got.Site)
		}
		all := map[string]Item{}
		for _, item := range got.Items {
			all[item.Kind+" "+item.Name] = item
		}
		return all
	}
	all := named(4)
	if len(all) != 5 {
		t.Errorf("got %+v", all)
	}
	if got := all["cookie session"]; got.Value != "" || !got.Covered || got.Size != 3 || got.Expires != 0 || !reflect.DeepEqual(got.Flags, []string{"HttpOnly", "SameSite=Lax"}) {
		t.Errorf("got %+v", got)
	}
	if got := all["cookie seen"]; !got.Covered || got.Expires < 1e9 {
		t.Errorf("got %+v", got)
	}
	if got := all["local long"]; got.Size != 5000 || len(got.Value) != mostValue {
		t.Errorf("it is %d long, of %d", len(got.Value), got.Size)
	}
	if all["local basket"].Value != `["rye"]` || all["session width"].Value != "1024" || named(1)["session width"].Value == "1024" {
		t.Errorf("got %+v", all)
	}
	eventually(ctx, t, "a database is there", func() bool {
		got, err := s.Stored(ctx, 4)
		return err == nil && len(got.Sizes) == 1 && got.Sizes[0].Name == "IndexedDB" && got.Sizes[0].Size > 0
	})

	// What is covered is told when it is asked for, and so is all of what is long.
	for name, want := range map[string]string{"cookie session": "abc", "local long": strings.Repeat("x", 5000), "session width": "1024"} {
		if got, err := s.StoredValue(ctx, 4, all[name]); err != nil || got != want {
			t.Errorf("%s is %.20q, %v", name, got, err)
		}
	}
	// Another value leaves the rest of it as it is.
	store := func(item Item, value string) {
		t.Helper()
		if err := s.Store(ctx, 4, item, value); err != nil {
			t.Fatal(err)
		}
	}
	store(all["cookie session"], "def")
	store(all["cookie seen"], "no")
	store(all["local basket"], "[]")
	store(Item{Kind: "session", Name: "token"}, "hush")
	store(Item{Kind: "local", Name: "who"}, "eyJhbGciOi.x.y")
	store(Item{Kind: "cookie", Name: "lang"}, "de")
	changed := named(4)
	if got := changed["cookie session"]; !reflect.DeepEqual(got.Flags, []string{"HttpOnly", "SameSite=Lax"}) || got.Domain != all["cookie session"].Domain || got.Expires != 0 {
		t.Errorf("changed, it is %+v", got)
	}
	if got := changed["cookie seen"]; got.Expires != all["cookie seen"].Expires {
		t.Errorf("changed, it is %+v", got)
	}
	if got := changed["cookie lang"]; got.Domain != "127.0.0.1" || got.Path != "/" || got.Expires != 0 {
		t.Errorf("the new one is %+v", got)
	}
	if len(changed) != 8 || changed["local basket"].Value != "[]" || changed["local basket"].Covered || !changed["session token"].Covered || changed["session token"].Value != "" || !changed["local who"].Covered {
		t.Errorf("got %+v", changed)
	}
	if got := ask(ctx, t, s, 1, "[localStorage.basket, sessionStorage.token, document.cookie.split('; ').sort()].join()"); got != `"[],,lang=de,seen=no"` {
		t.Errorf("another pane's page has %s", got)
	}
	if got, err := s.StoredValue(ctx, 4, all["cookie session"]); err != nil || got != "def" {
		t.Errorf("it is %q, %v", got, err)
	}
	for _, bad := range []Item{{Kind: "local"}, {Kind: "cookie", Name: "a;b"}, {Kind: "other", Name: "a"}} {
		if err := s.Store(ctx, 4, bad, "x"); err == nil {
			t.Errorf("%+v was stored", bad)
		}
	}
	for _, extra := range []Item{{Kind: "session", Name: "token"}, {Kind: "local", Name: "who"}, changed["cookie lang"]} {
		if err := s.Unstore(ctx, 4, extra); err != nil {
			t.Fatal(err)
		}
	}

	// The caches go alone.
	ask(ctx, t, s, 4, "caches.open('shop').then((cache) => cache.put('/loaf', new Response('x'.repeat(5000)))).then(() => (window.cached = 1)), 0")
	eventually(ctx, t, "there is a cache", func() bool { return ask(ctx, t, s, 4, "window.cached") == "1" })
	if err := s.ClearCaches(ctx, 4); err != nil {
		t.Fatal(err)
	}
	ask(ctx, t, s, 4, "caches.keys().then((all) => (window.cached = all.length)), 0")
	eventually(ctx, t, "the caches are gone", func() bool { return ask(ctx, t, s, 4, "window.cached") == "0" })
	if left := named(4); len(left) != 5 || left["cookie session"].Size != 3 {
		t.Errorf("without the caches there is %+v", left)
	}

	for _, name := range []string{"cookie session", "local basket", "session width"} {
		if err := s.Unstore(ctx, 4, all[name]); err != nil {
			t.Fatal(err)
		}
	}
	if left := named(4); len(left) != 2 || left["cookie seen"].Name == "" || left["local long"].Name == "" {
		t.Errorf("there is still %+v", left)
	}
	if left := named(1); len(left) != 3 { // Its own is still there, and what they share isn't.
		t.Errorf("another pane has %+v", left)
	}
	if err := s.ClearSite(ctx, 4); err != nil {
		t.Fatal(err)
	}
	for _, pane := range []int{4, 1} {
		if left := named(pane); len(left) != 0 {
			t.Errorf("pane %d still has %+v", pane, left)
		}
	}
	if got := ask(ctx, t, s, 1, "document.cookie"); strings.Trim(got, `"`) != "" {
		t.Errorf("the page still has %s", got)
	}
}
