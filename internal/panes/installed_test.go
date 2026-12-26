package panes

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPaneIsAnInstalledApp(t *testing.T) {
	ctx, s, _ := running(t)
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = fmt.Fprintf(w, `<!doctype html><title>%s</title><style>b { top: 1px } @media (display-mode: standalone) { b { top: 2px } }</style>
			<b>x</b><i style="display:block;height:100vh"></i><i style="display:block;height:100svh"></i><a name="new" href="/new" target="_blank">New</a>`, r.URL.Path)
	}))
	defer site.Close()
	if _, err := s.Open(ctx, site.URL+"/"); err != nil {
		t.Fatal(err)
	}
	ready(ctx, t, s, 1, "/")
	ready(ctx, t, s, 2, "/")
	if err := s.Show(ctx, 1, 300, 300, 1); err != nil {
		t.Fatal(err)
	}
	// What the CSS finds, what Safari's own word is, whether the panes share what is stored, and what the bars take.
	const look = "[getComputedStyle(document.querySelector('b')).top, navigator.standalone, localStorage.kept, document.querySelectorAll('i')[0].offsetHeight - document.querySelectorAll('i')[1].offsetHeight].join()"
	is := func(want string) {
		t.Helper()
		eventually(ctx, t, "pane 1 is "+want, func() bool {
			page, err := s.page(1)
			if err != nil {
				return false
			}
			var got struct{ Result struct{ Value string } }
			// It may be loading again, and then the page that is asked goes away.
			err = page.Call(ctx, "Runtime.evaluate", map[string]any{"expression": look, "returnByValue": true}, &got)
			return err == nil && got.Result.Value == want
		})
	}
	ask(ctx, t, s, 2, "localStorage.kept = 'yes'")
	pane := reference[0]
	pane.Agent, pane.Bars = "iphone", 180
	if err := s.Change(ctx, pane); err != nil {
		t.Fatal(err)
	}
	is("1px,false,yes,180")
	pane.Installed = true
	if err := s.Change(ctx, pane); err != nil {
		t.Fatal(err)
	}
	ready(ctx, t, s, 1, "/")
	is("2px,true,yes,0")

	// It goes where the others go, and a new window opens in it.
	ask(ctx, t, s, 1, "document.querySelector('a').click()")
	ready(ctx, t, s, 1, "/new")
	is("2px,true,yes,0")

	apart := pane
	apart.Session = "Anna"
	if s.Change(ctx, apart) == nil {
		t.Error("an installed app has a sign-in of its own")
	}
	pane.Installed = false
	if err := s.Change(ctx, pane); err != nil {
		t.Fatal(err)
	}
	ready(ctx, t, s, 1, "/new")
	is("1px,false,yes,180")
}
