package agent

import (
	"bytes"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestAnAgentDoesWhatTheWindowDoes(t *testing.T) {
	ctx, s, elsewhere := start(t)
	var followed atomic.Int32
	shop := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/there" {
			if r.URL.Path == "/gone" {
				followed.Add(1)
			}
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, `<!doctype html><title>Shop</title><meta name=viewport content='width=device-width'><style>body { margin: 0; height: 4000px }</style>
			<form><label>Name <input id="who" name="name" autocomplete="name" required></label><label>Email <input id="mail" type="email" required></label><button>Send</button></form>
			<a href="/there">There</a> <a href="/gone?code=hush">Gone</a> <a href="#nowhere">Part</a> <a href="`+elsewhere+`/x?what=was-read">Elsewhere</a>
			<p id="late" hidden>Loaves are here</p><p id="soon">Loading</p>
			<script>setTimeout(() => { late.hidden = false; soon.remove() }, 1500)</script>`)
	}))
	defer shop.Close()
	if _, err := s.panes.Open(ctx, shop.URL); err != nil {
		t.Fatal(err)
	}
	s.panes.Settle(ctx)
	use := connect(ctx, t, s)
	fine := func(tool string, arguments map[string]any) string {
		t.Helper()
		result, said := use(tool, arguments)
		if result.IsError {
			t.Fatalf("%s: %s", tool, said)
		}
		return said
	}
	fails := func(tool string, arguments map[string]any, why string) {
		t.Helper()
		if result, said := use(tool, arguments); !result.IsError || !strings.Contains(said, why) {
			t.Errorf("%s: it was told %s", tool, said)
		}
	}

	// Waiting.
	contains(t, fine("wait", map[string]any{"selector": "#late", "text": "Loaves are"}), "Pane 1 (390 by 844, touch, density 3, says it is iphone): it is there", "Pane 6 (1920 by 1080): it is there")
	contains(t, fine("wait", map[string]any{"text": "Loading", "gone": true}), "it is gone")
	fails("wait", map[string]any{"text": "Cake", "seconds": 1, "panes": []int{2}}, "not after 1 seconds")
	fails("wait", map[string]any{"selector": "p["}, "isn't a CSS selector")
	fails("wait", nil, "give a selector")

	// Links. None is asked for on a site that the agent couldn't open.
	said := fine("links", nil)
	contains(t, said, "a “Gone”, in panes 1, 2, 3, 4, 5, 6: "+shop.URL+"/gone?… answers with 404", "a “Part”, in panes 1, 2, 3, 4, 5, 6 leads to a part of the page that isn't there",
		"Links that lead somewhere: 1.", "hasn't allowed "+elsewhere+": 1.")
	if strings.Contains(said, "hush") || strings.Contains(said, "was-read") || followed.Load() != 1 {
		t.Errorf("%d were followed, and it was told %s", followed.Load(), said)
	}

	// A whole page, in parts.
	result, said := use("picture", map[string]any{"panes": []int{4}, "whole": true})
	if result.IsError {
		t.Fatal(said)
	}
	tall, parts := 0, 0
	for _, content := range result.Content {
		if picture, ok := content.(*mcp.ImageContent); ok {
			drawn, err := jpeg.Decode(bytes.NewReader(picture.Data))
			if err != nil {
				t.Fatal(err)
			}
			tall += drawn.Bounds().Dy()
			parts++
		}
	}
	if tall != 4000 || parts != 3 {
		t.Errorf("the page of 4000 is %d in %d parts", tall, parts)
	}
	contains(t, said, "in 3 parts from top to bottom")
	fails("picture", map[string]any{"whole": true}, "one or two panes")

	// A pane's settings, undone in the order that they were made. What the user changed since stays.
	before, _ := s.panes.Pane(2)
	fails("set_pane", map[string]any{"pane": 2, "why": "x", "width": before.Width}, "like that already")
	fails("set_pane", map[string]any{"pane": 2, "why": "x", "width": 3}, "a pane can be from")
	fails("set_pane", map[string]any{"pane": 9, "why": "x", "width": 500}, "no such panes")
	contains(t, fine("set_pane", map[string]any{"pane": 2, "why": "To see it wider", "width": 700, "scheme": "dark", "language": "ar-EG"}), "Pane 2 (700 by ", "dark", "ar-EG")
	fine("set_pane", map[string]any{"pane": 2, "why": "Wider still", "width": 800, "motion": "reduce"})
	now, _ := s.panes.Pane(2)
	if now.Width != 800 || now.Scheme != "dark" || now.Language != "ar-EG" || now.Motion != "reduce" || now.Height != before.Height {
		t.Errorf("the pane is %+v", now)
	}
	var ids []int
	for _, did := range s.State().Did {
		if did.State == "tried" {
			ids = append(ids, did.ID)
		}
	}
	if len(ids) != 2 {
		t.Fatalf("there are %d changes to undo", len(ids))
	}
	contains(t, fine("changes", nil), "still being tried: To see it wider", "Changed pane 2: width 700, scheme dark, language ar-EG", "not for the source")
	now.Scheme = "light" // The user does.
	if err := s.panes.Change(ctx, now); err != nil {
		t.Fatal(err)
	}
	if err := s.Undo(ctx, ids[0]); err != nil {
		t.Fatal(err)
	}
	if now, _ := s.panes.Pane(2); now.Width != 800 || now.Scheme != "light" || now.Language != before.Language || now.Motion != "reduce" {
		t.Errorf("with the first undone, the pane is %+v", now)
	}
	fine("undo", map[string]any{"change": ids[1]})
	if now, _ := s.panes.Pane(2); now.Width != before.Width || now.Scheme != "light" || now.Motion != before.Motion {
		t.Errorf("with both undone, the pane is %+v", now)
	}
	fails("undo", map[string]any{"change": ids[1]}, "no such change")

	// Filling a form in is typing, so the user is asked.
	s.panes.Settle(ctx)
	go func() {
		for range 500 {
			if want := s.State().Wants; want != nil {
				if !want.Acts || want.Site != shop.URL {
					t.Errorf("it asks for %+v", want)
				}
				s.Allow(want.ID, true)
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Error("the user was never asked")
	}()
	contains(t, fine("fill", nil), "Filled a form in with test data: 2 fields in 6 panes")
	contains(t, fine("read", map[string]any{"selector": "#mail"}), "filled")
	contains(t, fine("fill", map[string]any{"with": "empty"}), "Emptied a form")
	fails("fill", map[string]any{"with": "secrets"}, "one of right")

	log := ""
	for _, did := range s.State().Did {
		log += did.What + "\n"
	}
	contains(t, log, "Waited for #late “Loaves are” in every pane", "Followed the links of every pane", "Took a picture of the whole page in the pane at", "Filled a form in with test data: 2 fields")
}
