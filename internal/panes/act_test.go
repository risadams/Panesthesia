package panes

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const shop = `<!doctype html><title>Shop</title><meta name="viewport" content="width=device-width">
<style>body { margin: 0; font: 16px sans-serif } .far { margin-top: 2500px } .cover { position: relative } .cover i { position: absolute; inset: 0; background: red }
@media (max-width: 400px) { .wide { display: none } }</style>
<h1>Shop</h1>
<form onsubmit="event.preventDefault(); said.textContent += ' sent:' + new URLSearchParams(new FormData(this))">
<label>Name <input id="name" name="name" value="before"></label>
<label>Code <input id="code" name="code" type="password"></label>
<select id="size" name="size"><option value="s">Small</option><option value="l">Large</option><option disabled>None</option></select>
<input id="day" name="day" type="date"><button id="send">Send</button>
</form>
<textarea id="note"></textarea><div id="rich" contenteditable>Old</div>
<input id="fixed" readonly><button id="off" disabled>Off</button><input id="files" type="file">
<p class="cover"><button id="under">Under</button><i></i></p>
<button class="wide" id="only">Only here</button>
<p class="far"><button id="buy" onclick="said.textContent += ' bought:' + event.isTrusted">Buy a loaf</button></p><p id="said"></p>`

func TestPressingAndTypingForAnAgent(t *testing.T) {
	ctx, s, _ := running(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, shop)
	}))
	defer server.Close()
	if _, err := s.Open(ctx, server.URL); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	quiet := func() map[int]string {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		return s.Quiet(ctx)
	}
	everywhere := func(what, expression, want string) {
		t.Helper()
		for _, pane := range reference {
			if got := ask(ctx, t, s, pane.ID, expression); got != `"`+want+`"` {
				t.Errorf("%s: pane %d has %s, not %s", what, pane.ID, got, want)
			}
		}
	}

	got, err := s.Press(ctx, 5, server.URL, "#buy")
	if err != nil || got.Name != "button#buy" || got.Words != "Buy a loaf" {
		t.Errorf("%+v, %v", got, err)
	}
	if apart := quiet(); len(apart) > 0 {
		t.Errorf("not in %v", apart)
	}
	everywhere("pressed", "said.textContent", " bought:true")

	for _, one := range []struct{ selector, text string }{{"#name", "Ann & Bo"}, {"#code", "secret"}, {"#size", "large"}, {"#day", "2026-12-24"}, {"#note", "one\ntwo"}, {"#rich", "New"}} {
		if _, err := s.Type(ctx, 1, server.URL, one.selector, one.text, false); err != nil {
			t.Errorf("%s: %v", one.selector, err)
		}
	}
	quiet()
	everywhere("typed", "[...document.querySelectorAll('input:not([readonly]):not([type=file]), select, textarea')].map(e => e.value.replace('\\n', '/')).join('|') + '|' + rich.textContent", "Ann & Bo|secret|l|2026-12-24|one/two|New")
	if _, err := s.Type(ctx, 1, server.URL, "#name", "", true); err != nil {
		t.Error(err)
	}
	quiet()
	everywhere("sent", "said.textContent", " bought:true sent:name=&code=secret&size=l&day=2026-12-24")

	// One that isn't in every pane.
	if _, err := s.Press(ctx, 5, server.URL, "#only"); err != nil {
		t.Error(err)
	}
	if apart := quiet(); len(apart) != 1 || apart[1] == "" {
		t.Errorf("not in %v", apart)
	}

	for _, one := range []struct{ how, selector, text, why string }{
		{"press", "[", "", "CSS selector"},
		{"press", "#none", "", "nothing that shows"},
		{"press", "#off", "", "turned off"},
		{"press", "#under", "", "covers"},
		{"press", "#size", "", `with "type"`},
		{"press", "#files", "", "only the user"},
		{"type", "#files", "C:/x", "only the user"},
		{"type", "#fixed", "x", "nothing can be typed"},
		{"type", "#buy", "x", "nothing can be typed"},
		{"type", "#size", "None", "no such option"},
		{"type", "#day", "tomorrow", "doesn't take that"},
		{"type", "#name", strings.Repeat("x", mostTyped+1), "letters"},
	} {
		if one.how == "press" {
			_, err = s.Press(ctx, 5, server.URL, one.selector)
		} else {
			_, err = s.Type(ctx, 5, server.URL, one.selector, one.text, false)
		}
		if err == nil || !strings.Contains(err.Error(), one.why) {
			t.Errorf("%s in %s: %v", one.how, one.selector, err)
		}
	}
	if _, err := s.Press(ctx, 5, "http://localhost:1", "#buy"); err == nil || !strings.Contains(err.Error(), "another site") {
		t.Errorf("on a site that wasn't allowed: %v", err)
	}
	quiet()
	everywhere("nothing more was pressed", "String(said.textContent.split('bought').length)", "2")

	if err := s.Scroll(ctx, 5, "", "top"); err != nil {
		t.Error(err)
	}
	eventually(ctx, t, "every pane is at the top", func() bool { return ask(ctx, t, s, 1, "scrollY") == "0" && ask(ctx, t, s, 5, "scrollY") == "0" })
	if err := s.Scroll(ctx, 5, "#buy", ""); err != nil {
		t.Error(err)
	}
	eventually(ctx, t, "every pane goes along", func() bool { return ask(ctx, t, s, 1, "scrollY > 1000") == "true" })

	// One that is on its own is pressed alone.
	s.Together([]int{2, 3, 4, 5, 6})
	if with := s.With(1); len(with) != 1 || len(s.With(2)) != 5 {
		t.Errorf("with the first: %v", with)
	}
}

// What an agent scrolls to in one pane is where the others go, also if that one was there already, and
// if they had been following another until then.
func TestPanesGoAlongWithAnAgent(t *testing.T) {
	ctx, s, _ := running(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, shop)
	}))
	defer server.Close()
	if _, err := s.Open(ctx, server.URL); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	ask(ctx, t, s, 1, "scrollTo(0, 500)")
	time.Sleep(200 * time.Millisecond) // Nobody follows this one.
	if err := s.Scroll(ctx, 5, "", "top"); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "the other is at the top too", func() bool { return ask(ctx, t, s, 1, "scrollY") == "0" })

	s.sync.lead(1)
	if _, _, err := s.handle(ctx, 5, server.URL, "#buy", "press", ""); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "the other goes along before anything is pressed", func() bool { return ask(ctx, t, s, 1, "scrollY > 1000") == "true" })
}
