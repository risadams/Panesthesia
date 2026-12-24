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
	if got := all["cookie session"]; got.Value != "abc" || got.Expires != 0 || !reflect.DeepEqual(got.Flags, []string{"HttpOnly", "SameSite=Lax"}) {
		t.Errorf("got %+v", got)
	}
	if got := all["cookie seen"]; got.Value != "yes" || got.Expires < 1e9 {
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
