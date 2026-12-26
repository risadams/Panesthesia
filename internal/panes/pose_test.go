package panes

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestWhatIsPickedIsHeld(t *testing.T) {
	ctx, s, _ := running(t)
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><meta name="viewport" content="width=device-width"><style>
body { margin: 0 } a { display: block; height: 100px; outline: 0 }
a:hover { order: 1 } .card:hover a { order: 2; z-index: 1 } a:focus { gap: 1px } a:focus-visible { padding-top: 3px } .card:focus-within { padding-left: 4px }
a:active { margin-top: 5px } a:visited { color: red } :visited { fill: red }
p { height: 100px; margin: 0 }</style><div class="card"><a href="/never">Bread</a></div><p>Hours</p>`))
	}))
	defer site.Close()
	if _, err := s.Open(ctx, site.URL); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	if err := s.HoldAs(ctx, []string{"hover"}); err == nil {
		t.Error("nothing is picked, and it was held")
	}
	if got, err := s.Point(ctx, 4, 100, 20, true); err != nil || got.Name != "a" {
		t.Fatalf("got %+v, %v", got, err)
	}
	looks := func(when, want string) {
		t.Helper()
		for id := 1; id <= 6; id++ {
			eventually(ctx, t, when, func() bool {
				return ask(ctx, t, s, id, "document.querySelector('a') && (({ order, zIndex, rowGap, paddingTop, marginTop }, card) => [order, zIndex, rowGap, paddingTop, marginTop, card].join())(getComputedStyle(document.querySelector('a')), getComputedStyle(document.querySelector('.card')).paddingLeft)") == `"`+want+`"`
			})
		}
	}
	hold := func(states ...string) {
		t.Helper()
		if err := s.HoldAs(ctx, states); err != nil {
			t.Fatal(err)
		}
	}
	const still = "0,auto,normal,0px,0px,0px"
	looks("nothing is held", still)
	hold("hover") // And so is what it is in.
	looks("hovered", "2,1,normal,0px,0px,0px")
	selectors := func(id int) []string {
		t.Helper()
		all, err := s.Rules(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, rule := range all {
			got = append(got, rule.Selector)
		}
		return got
	}
	if got := selectors(2); !reflect.DeepEqual(got, []string{".card:hover a", "a:hover", "a"}) {
		t.Errorf("hovered, its rules are %q", got)
	}
	hold("focus")
	looks("focused", "0,auto,1px,0px,0px,4px")
	hold("focus-visible", "active")
	looks("pressed, with a ring", "2,1,1px,3px,5px,4px")
	hold("visited")
	looks("visited", still)
	if got := selectors(5); !slices.Contains(got, "a:visited") {
		t.Errorf("visited, its rules are %q", got)
	}

	hold("hover")
	if err := s.Go(ctx, "reload"); err != nil {
		t.Fatal(err)
	}
	looks("loaded again", "2,1,normal,0px,0px,0px")
	hold()
	looks("let go of", still)
	hold("hover")
	if got, err := s.Point(ctx, 4, 100, 150, true); err != nil || got.Name != "p" {
		t.Fatalf("got %+v, %v", got, err)
	}
	looks("something else is picked", still)
	hold("hover")
	s.Unpick()
	looks("nothing is picked", still)
	if err := s.HoldAs(ctx, []string{"sideways"}); err == nil || !strings.Contains(err.Error(), "held") {
		t.Errorf("got %v", err)
	}
}
