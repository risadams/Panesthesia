package panes

import (
	"strings"
	"testing"
	"time"
)

func TestCSSThatLoadsSomething(t *testing.T) {
	for css, want := range map[string]bool{
		"p { color: red }": false, `p { background: url("data:image/png;base64,AA") }`: false, "p { filter: url( #blur ) }": false,
		`a[href*="url"] { color: red }`: false, `p::before { content: "\201C" }`: false,
		"p { background: url(https://example.com) }": true, "p { background: URL( 'x.png' ) }": true, `p { background: \75rl(x) }`: true,
		`p { background: \000075 rl(x) }`: true, `p { background: u\rl(x) }`: true, `p { background: -webkit-image-set("x" 1x) }`: true,
		`@import "x";`: true, "@font-face { src: url(x) }": true, "p { --a: url(//example.com) }": true, "p { background: url() url(x) }": true,
	} {
		if got := fetches(css); got != want {
			t.Errorf("%s: %v, want %v", css, got, want)
		}
	}
}

func TestTryingCSS(t *testing.T) {
	ctx, s, site := running(t)
	if _, _, err := s.Restyle(ctx, "p { color: red }", []int{1}); err == nil {
		t.Error("it was given to a pane with no page")
	}
	if _, err := s.Open(ctx, site+"/text"); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int{1, 5} {
		ready(ctx, t, s, id, "/text")
	}
	colour := func(id int) string { return ask(ctx, t, s, id, "getComputedStyle(document.querySelector('p')).color") }
	usual := colour(1)
	ask(ctx, t, s, 1, "window.own = new CSSStyleSheet(); own.replaceSync('p { opacity: 0.5 }'); document.adoptedStyleSheets = [own]; 0")
	red, dressed, err := s.Restyle(ctx, "p { color: red }", []int{1})
	if err != nil || len(dressed) != 1 || len(dressed[0].Rules) != 1 || dressed[0].Rules[0].Count == 0 {
		t.Fatalf("got %+v, %v", dressed, err)
	}
	blue, _, err := s.Restyle(ctx, "p { color: blue }", []int{1, 5})
	if err != nil {
		t.Fatal(err)
	}
	if one, other := colour(1), colour(5); one != `"rgb(0, 0, 255)"` || other != one {
		t.Errorf("the last one doesn't win: %s and %s", one, other)
	}
	if err := s.Undress(ctx, blue); err != nil {
		t.Fatal(err)
	}
	if one, other := colour(1), colour(5); one != `"rgb(255, 0, 0)"` || other != usual {
		t.Errorf("with the last one gone it is %s and %s", one, other)
	}
	// Another site doesn't get it, and it is there again on the way back.
	if _, err := s.Open(ctx, strings.Replace(site, "127.0.0.1", "localhost", 1)+"/text"); err != nil {
		t.Fatal(err)
	}
	ready(ctx, t, s, 1, "/text")
	time.Sleep(100 * time.Millisecond)
	if got := colour(1); got != usual {
		t.Errorf("another site got it: %s", got)
	}
	if err := s.Go(ctx, "back"); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "it is there again", func() bool { return colour(1) == `"rgb(255, 0, 0)"` })
	if err := s.Undress(ctx, red); err != nil {
		t.Fatal(err)
	}
	if got := colour(1); got != usual {
		t.Errorf("undone, it is %s", got)
	}
	if s.Undress(ctx, red) == nil {
		t.Error("it was undone twice")
	}
}
