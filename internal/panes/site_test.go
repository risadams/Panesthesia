package panes

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestASiteIsWalkedThrough(t *testing.T) {
	ctx, s, _ := running(t)
	var mu sync.Mutex
	asked := map[string]int{}
	forms := 0
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><title>Another site</title>`))
	}))
	defer other.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked[r.URL.RequestURI()]++
		if r.Method != http.MethodGet {
			forms++
		}
		mu.Unlock()
		page := func(body string) {
			w.Header().Set("Content-Type", "text/html")
			_, _ = fmt.Fprintf(w, `<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>%s</title><h1>Page</h1>%s`, r.URL.Path, body)
		}
		switch r.URL.Path {
		case "/":
			page(`<a href="/about">About</a> <a href="/about#team">Team</a> <a href="/private/diary">Diary</a> <a href="/logout">Sign out</a> <a href="/menu.pdf">Menu</a>
				<a href="/old">Old</a> <a href="/gone">Gone</a> <a href="/away">Away</a> <form method="post" action="/order"><input aria-label="Name"><button>Order</button></form>`)
		case "/about":
			page(`<img src="data:image/gif;base64,R0lGODlhAQABAAAAACw="><a href="/last">Last</a> <a href="/">Home</a>`)
		case "/last", "/third":
			page(`<img src="data:image/gif;base64,R0lGODlhAQABAAAAACw=">`)
		case "/old":
			http.Redirect(w, r, "/about", http.StatusFound)
		case "/away":
			http.Redirect(w, r, other.URL, http.StatusFound)
		case "/robots.txt":
			_, _ = fmt.Fprintf(w, "User-agent: *\nDisallow: /private\nSitemap: http://%s/maps.xml\n", r.Host)
		case "/maps.xml":
			_, _ = fmt.Fprintf(w, `<?xml version="1.0"?><sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><sitemap><loc>http://%s/pages.xml</loc></sitemap></sitemapindex>`, r.Host)
		case "/pages.xml":
			_, _ = fmt.Fprintf(w, `<?xml version="1.0"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><url><loc> http://%[1]s/last </loc></url><url><loc>http://%[1]s/third</loc></url><url><loc>http://%[1]s/private/diary</loc></url></urlset>`, r.Host)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	var told []Walked
	s.tell.Walked = func(one Walked) {
		mu.Lock()
		defer mu.Unlock()
		told = append(told, one)
	}
	walk := func(walk Walk) (pages []string, end Walked) {
		t.Helper()
		mu.Lock()
		told = nil
		mu.Unlock()
		walk.From = server.URL + "/"
		if err := s.WalkSite(ctx, walk); err != nil {
			t.Fatal(err)
		}
		mu.Lock()
		defer mu.Unlock()
		for _, one := range told {
			if one.Done {
				end = one
				continue
			}
			faults := 0
			for _, checked := range one.Found {
				for _, finding := range checked.Findings {
					if finding.Kind == "picture" {
						faults++
					}
				}
			}
			pages = append(pages, strings.TrimSpace(fmt.Sprintf("%s %d %d %s", strings.TrimPrefix(one.Address, server.URL), len(one.Found), faults, one.Problem)))
		}
		return pages, end
	}

	// The panes are six, and what is wrong is that a picture says nothing.
	pages, end := walk(Walk{By: "links", Most: 20})
	if want := []string{"/ 6 0", "/about 6 6", "/gone 0 0 status", "/away 0 0 elsewhere", "/last 6 6"}; !slices.Equal(pages, want) {
		t.Errorf("by its links: %q, not %q", pages, want)
	}
	if end.Refused != 1 || end.Left != 0 || end.Why != "" {
		t.Errorf("it ended as %+v", end)
	}
	mu.Lock()
	if forms > 0 || asked["/logout"] > 0 || asked["/private/diary"] > 0 || asked["/menu.pdf"] > 0 || asked["/order"] > 0 {
		t.Errorf("it asked for %v, and sent %d forms", asked, forms)
	}
	mu.Unlock()
	eventually(ctx, t, "the panes are back", func() bool { return ask(ctx, t, s, 1, "location.pathname") == `"/"` })

	if pages, end = walk(Walk{By: "links", Most: 2}); len(pages) != 2 || end.Left == 0 {
		t.Errorf("two at most: %q, %+v", pages, end)
	}
	if pages, end = walk(Walk{By: "sitemap", Most: 20}); !slices.Equal(pages, []string{"/last 6 6", "/third 6 6"}) || end.Refused != 1 {
		t.Errorf("by its sitemap: %q, %+v", pages, end)
	}
	if pages, _ = walk(Walk{By: "list", Most: 20, List: []string{" /third ", "", "/third", server.URL + "/last"}}); !slices.Equal(pages, []string{"/third 6 6", "/last 6 6"}) {
		t.Errorf("by a list: %q", pages)
	}
	if err := s.WalkSite(ctx, Walk{From: server.URL, By: "list", Most: 5, List: []string{"ftp://nowhere"}}); err == nil {
		t.Error("a list with an address that isn't one was taken")
	}

	// It can be stopped, and only one goes on at a time.
	began := make(chan struct{}, 20)
	mu.Lock()
	told = nil
	mu.Unlock()
	s.tell.Walked = func(one Walked) {
		mu.Lock()
		told = append(told, one)
		mu.Unlock()
		began <- struct{}{}
	}
	ended := make(chan error, 1)
	go func() { ended <- s.WalkSite(ctx, Walk{From: server.URL + "/", By: "links", Most: 20}) }()
	<-began
	if err := s.WalkSite(ctx, Walk{From: server.URL, By: "links", Most: 5}); err == nil {
		t.Error("two went on at once")
	}
	s.StopWalk()
	select {
	case err := <-ended:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("it didn't stop")
	}
	mu.Lock()
	defer mu.Unlock()
	if last := told[len(told)-1]; len(told) > 3 || !last.Done || last.Why != "stopped" {
		t.Errorf("once stopped it told %+v", told)
	}
}

func TestWhichPagesAWalkGoesTo(t *testing.T) {
	way := &route{site: web("https://shop.example/"), robots: "User-agent: *\nDisallow: /mine", asked: true, seen: map[string]bool{}, refused: map[string]bool{}}
	for _, one := range []string{
		"https://shop.example/a", "https://shop.example/a#part", "https://shop.example", "https://other.example/", "http://shop.example/b", "https://shop.example/account/sign-out",
		"https://shop.example/?action=logout", "https://shop.example/removers", "https://shop.example/list.PDF", "https://shop.example/mine/x", "mailto:a@shop.example", "https://shop.example/cart/remove/3",
	} {
		way.add(one)
	}
	if want := []string{"https://shop.example/a", "https://shop.example/", "https://shop.example/removers"}; !slices.Equal(way.pages, want) || len(way.refused) != 1 {
		t.Errorf("it goes to %q, and leaves %v alone", way.pages, way.refused)
	}
}
