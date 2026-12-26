package agent

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/risadams/panesthesia/internal/panes"
)

func TestAnAgentPressesAndTypes(t *testing.T) {
	ctx, s, _ := start(t)
	page := func(text string) *httptest.Server {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/gone.js" {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "text/html")
			w.Header().Set("Set-Cookie", "key=hush")
			_, _ = io.WriteString(w, "<!doctype html><meta name=viewport content='width=device-width'>"+text)
		}))
		t.Cleanup(server.Close)
		return server
	}
	other := page(`<title>Other</title><h1>Not for the agent</h1>`)
	shop := page(`<title>Shop</title><style>#wide { width: 600px }</style><h1>Shop</h1><p id="wide">Wide</p><input id="who"><input id="code" type="password">
		<button id="ok" onclick="wide.textContent = 'Hello ' + who.value; console.error('pressed', who.value)">OK</button>
		<a id="away" href="` + other.URL + `/signed-in?code=hush">Away</a><script src="/gone.js?token=hush"></script>`)
	if _, err := s.panes.Open(ctx, shop.URL); err != nil { // The user does, so the agent may look.
		t.Fatal(err)
	}
	s.panes.Settle(ctx)
	use := connect(ctx, t, s)
	asked := func(wants Want, yes bool, tool string, arguments map[string]any) (bool, string) {
		t.Helper()
		answered := make(chan bool)
		go func() {
			defer close(answered)
			for range 500 {
				if want := s.State().Wants; want != nil {
					if want.Site != wants.Site || want.Acts != wants.Acts {
						t.Errorf("it asks for %+v", want)
					}
					s.Allow(want.ID, yes)
					return
				}
				time.Sleep(10 * time.Millisecond)
			}
			t.Errorf("the user was never asked for %+v", wants)
		}()
		result, said := use(tool, arguments)
		<-answered
		return !result.IsError, said
	}
	fine := func(tool string, arguments map[string]any) string {
		t.Helper()
		result, said := use(tool, arguments)
		if result.IsError {
			t.Errorf("%s: %s", tool, said)
		}
		return said
	}

	// Looking, without being asked.
	contains(t, fine("check", nil), "p#wide", "scroll sideways", "is a field without a label", "in panes 1, 2")
	if said := fine("check", nil); strings.Contains(said, ": 0") {
		t.Errorf("it was told of nothing: %s", said)
	}
	listed := fine("network", nil)
	contains(t, listed, "GET "+shop.URL+"/ (document): 200 in panes 1, 2, 3, 4, 5, 6", "/gone.js?… (script): 404")
	if strings.Contains(listed, "hush") || strings.Contains(listed, "ookie") {
		t.Errorf("it was told of a header: %s", listed)
	}
	if said := fine("network", map[string]any{"wrong": true, "panes": []int{2}}); strings.Contains(said, "document") || strings.Contains(said, "hush") || !strings.Contains(said, "404 in pane 2") {
		t.Errorf("of what went wrong it was told %s", said)
	}
	fine("scroll", map[string]any{"to": "bottom"})
	if result, _ := use("scroll", map[string]any{"to": "sideways"}); !result.IsError {
		t.Error("it scrolled sideways")
	}

	// Pressing and typing, once the user allows it.
	acting := Want{Site: shop.URL, Acts: true}
	if ok, said := asked(acting, false, "type", map[string]any{"selector": "#who", "text": "Ann"}); ok || !strings.Contains(said, errRefused.Error()) {
		t.Errorf("refused, it was told %s", said)
	}
	if ok, said := asked(acting, true, "type", map[string]any{"selector": "#who", "text": "Ann"}); !ok {
		t.Fatal(said)
	}
	contains(t, fine("press", map[string]any{"selector": "#ok", "pane": 5}), "Pressed button#ok “OK”")
	fine("type", map[string]any{"selector": "#code", "text": "hush"})
	contains(t, fine("read", nil), `"Hello Ann"`)
	contains(t, fine("console", map[string]any{"panes": []int{1, 5}}), "error in panes 1, 5: pressed Ann")
	log := ""
	for _, did := range s.State().Did {
		log += did.What + "\n"
	}
	contains(t, log, "Typed “Ann” in input#who", "Pressed button#ok “OK”", "Typed a password in input#code")
	if strings.Contains(log, "hush") {
		t.Errorf("the log has the password:\n%s", log)
	}
	if sites := s.State().Sites; len(sites) != 1 || sites[0] != (Site{shop.URL, true}) {
		t.Errorf("it may work on %+v", sites)
	}

	// Panes of its own.
	contains(t, fine("add_pane", map[string]any{"width": 700, "height": 500, "scheme": "dark"}), "It is pane 7.", "Pane 7 (700 by 500, dark): at "+shop.URL)
	fine("remove_pane", map[string]any{"pane": 7})
	if result, said := use("remove_pane", map[string]any{"pane": 1}); !result.IsError || !strings.Contains(said, "the user's") {
		t.Errorf("of the user's pane it was told %s", said)
	}
	if all, _ := s.panes.Each(); len(all) != 6 {
		t.Errorf("there are %d panes", len(all))
	}

	// Pressing a link to another site doesn't get it that site.
	said := fine("press", map[string]any{"selector": "#away"})
	contains(t, said, "Pane 1", "on "+other.URL+", which the user hasn't allowed yet")
	if strings.Contains(said, "hush") {
		t.Errorf("it was told the code: %s", said)
	}
	looking := Want{Site: other.URL}
	for _, tool := range []string{"read", "picture", "console", "network", "check"} {
		if ok, said := asked(looking, false, tool, nil); ok || strings.Contains(said, "Not for the agent") {
			t.Errorf("%s: it was told %s", tool, said)
		}
	}
	if ok, _ := asked(looking, false, "restyle", map[string]any{"css": "h1 { color: red }", "why": "no"}); ok {
		t.Error("it tried CSS there")
	}
	if ok, said := asked(looking, true, "read", nil); !ok || !strings.Contains(said, "Not for the agent") {
		t.Errorf("allowed, it was told %s", said)
	}

	// What was allowed can be taken back.
	fine("open", map[string]any{"address": shop.URL})
	s.TakeBack(shop.URL)
	if ok, _ := asked(Want{Site: shop.URL}, false, "read", nil); ok {
		t.Error("it still reads what was taken back")
	}
	if ok, _ := asked(acting, false, "press", map[string]any{"selector": "#ok"}); ok {
		t.Error("it still presses")
	}
	s.TakeBack("https://never.test")
	if sites := s.State().Sites; len(sites) != 1 || sites[0].Site != other.URL || sites[0].Acts {
		t.Errorf("it may work on %+v", sites)
	}
	s.Stop()
	if sites := s.State().Sites; len(sites) != 0 {
		t.Errorf("stopped, it may work on %+v", sites)
	}
}

// Nobody answers for a while, and the page goes elsewhere meanwhile.
func TestLeaveIsForTheSiteThatWasAskedFor(t *testing.T) {
	ctx, s, at := start(t)
	if _, err := s.panes.Open(ctx, at); err != nil {
		t.Fatal(err)
	}
	s.panes.Settle(ctx)
	use := connect(ctx, t, s)
	elsewhere := strings.Replace(at, "127.0.0.1", "localhost", 1)
	go func() {
		for s.State().Wants == nil {
			time.Sleep(10 * time.Millisecond)
		}
		if _, err := s.panes.Open(ctx, elsewhere); err != nil {
			t.Error(err)
		}
		s.panes.Settle(ctx)
		s.Allow(s.State().Wants.ID, true)
	}()
	if result, said := use("press", map[string]any{"selector": "#buy"}); !result.IsError || !strings.Contains(said, errElsewhere.Error()) {
		t.Errorf("it was told %s", said)
	}
	if s.may(panes.Site(elsewhere), acts) {
		t.Error("it may press there")
	}
}
