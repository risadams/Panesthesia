package panes

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/risadams/panesthesia/internal/fixtures"
)

// spotted is what page.js answers when it is asked to find something.
type spotted struct {
	X, Y    float64
	Problem string
}

// namedAt says which of the fixture page's elements is at a point of what is in sight.
const namedAt = `(x, y) => document.elementFromPoint(x + visualViewport.offsetLeft, y + visualViewport.offsetTop)?.closest('[data-fixture]')?.dataset.fixture ?? ''`

// evaluate runs an expression in the pane's page, waits for what it promises, and reads it.
func evaluate(ctx context.Context, t *testing.T, s *Service, id int, expression string, result any) {
	t.Helper()
	page, err := s.page(id)
	if err != nil {
		t.Fatal(err)
	}
	var answer struct {
		Result struct{ Value json.RawMessage }
		Fault  json.RawMessage `json:"exceptionDetails"`
	}
	if err := page.Call(ctx, "Runtime.evaluate", map[string]any{"expression": expression, "returnByValue": true}, &answer); err != nil {
		t.Fatal(err)
	}
	if answer.Fault != nil {
		t.Fatalf("%s", answer.Fault)
	}
	if err := json.Unmarshal(answer.Result.Value, result); err != nil {
		t.Fatalf("%s: %v", answer.Result.Value, err)
	}
}

// Every element a fixture page names is found in every other pane that shows it, and in no pane
// that doesn't.
func TestTheSameElementIsFoundInEveryPane(t *testing.T) {
	ctx, s, site := running(t)
	panes := []int{1, 3, 5} // Narrower than Medium, between, and wider than Wide.
	for _, fixture := range fixtures.Pages() {
		if _, err := s.Open(ctx, site+fixture.Path); err != nil {
			t.Fatal(err)
		}
		// Which elements each pane shows.
		shows := map[int]map[string]bool{}
		for _, id := range panes {
			ready(ctx, t, s, id, fixture.Path)
			var all map[string]bool
			evaluate(ctx, t, s, id, `Object.fromEntries([...document.querySelectorAll('[data-fixture]')].map(e => [e.dataset.fixture, e.getClientRects().length > 0]))`, &all)
			shows[id] = all
		}
		found, refused := 0, 0
		for _, from := range panes {
			page, _ := s.page(from)
			for name, shown := range shows[from] {
				if !shown || !worthTrying(name) {
					continue
				}
				var at struct {
					X, Y float64
					Name string
				}
				evaluate(ctx, t, s, from, fmt.Sprintf(`(() => {
					const element = document.querySelector('[data-fixture="%s"]')
					element.scrollIntoView({ block: 'center', inline: 'center', behavior: 'instant' })
					const box = element.getClientRects()[0]
					const x = box.left + Math.min(box.width / 2, 30) - visualViewport.offsetLeft, y = box.top + Math.min(box.height / 2, 8) - visualViewport.offsetTop
					return { x, y, name: (%s)(x, y) }
				})()`, name, namedAt), &at)
				var wanted json.RawMessage
				if err := page.inWorld(ctx, "describe", &wanted, at.X, at.Y); err != nil {
					t.Fatal(err)
				}
				for _, to := range panes {
					if to == from {
						continue
					}
					other, _ := s.page(to)
					var spot spotted
					if err := other.inWorld(ctx, "find", &spot, wanted, "press"); err != nil {
						t.Fatal(err)
					}
					if !shows[to][at.Name] {
						refused++
						if spot.Problem == "" {
							t.Errorf("%s: %s in pane %d isn't in pane %d, and something was found", fixture.Path, at.Name, from, to)
						}
						continue
					}
					var got string
					evaluate(ctx, t, s, to, fmt.Sprintf("(%s)(%f, %f)", namedAt, spot.X, spot.Y), &got)
					if spot.Problem != "" || got != at.Name {
						t.Errorf("%s: %s in pane %d: pane %d gave %q (%s)", fixture.Path, at.Name, from, to, got, spot.Problem)
					}
					found++
				}
			}
		}
		t.Logf("%s: %d found, %d rightly refused", fixture.Path, found, refused)
	}
}

// worthTrying leaves out most of the long pages' many like elements, to save time.
func worthTrying(name string) bool {
	for _, kind := range []string{"section-", "cell-", "row-", "card-", "figure-"} {
		if number, ok := strings.CutPrefix(name, kind); ok {
			number, _, _ = strings.Cut(number, "-")
			return slices.Contains([]string{"1", "2", "17", "30", "39"}, number)
		}
	}
	return true
}

func TestFindingWhenPagesDiffer(t *testing.T) {
	ctx, s, site := running(t)
	if _, err := s.Open(ctx, site+"/flash"); err != nil {
		t.Fatal(err)
	}
	ready(ctx, t, s, 1, "/flash")
	ready(ctx, t, s, 5, "/flash")
	card := func(title, button string) string {
		return "<section><h3>" + title + "</h3><button>" + button + "</button></section>"
	}
	for _, test := range []struct{ name, here, there, want string }{
		// `want` is what the pressed element's data-is says, or the problem.
		{"cards in another order",
			card("Fog", `<i data-is=fog data-at>Buy</i>`) + card("Tide", "<i>Buy</i>"),
			card("Tide", "<i data-is=tide>Buy</i>") + card("Fog", `<i data-is=fog>Buy</i>`), "fog"},
		{"a card that isn't there, among others as like",
			card("Fog", "<i data-at>Buy</i>") + card("Tide", "<i>Buy</i>"),
			card("Tide", "<i data-is=tide>Buy</i>") + card("Knots", "<i data-is=knots>Buy</i>") + card("Gulls", "<i data-is=gulls>Buy</i>"), "missing"},
		{"a slide that is hidden, and another shown in its place",
			card("Fog", "<i data-at>Buy</i>") + `<div hidden>` + card("Tide", "<i>Buy</i>") + `</div>`,
			`<div hidden>` + card("Fog", "<i data-is=fog>Buy</i>") + `</div>` + card("Tide", "<i data-is=tide>Buy</i>"), "hidden"},
		{"another number of lookalikes", "<b>Buy</b><b data-at>Buy</b>", "<b>Buy</b><b data-is=2>Buy</b><b>Buy</b>", "missing"},
		{"another button in the same place", "<button data-at>See the offer</button>", "<button data-is=menu>Menu</button>", "missing"},
		{"a link shown in one place or another",
			`<nav hidden><a href=/new>New</a></nav><footer><a href=/new data-at>New</a></footer>`,
			`<nav><a href=/new data-is=nav>New</a></nav><footer hidden><a href=/new>New</a></footer>`, "nav"},
		{"a number that goes up", "<p data-at>3 people are looking</p>", "<p data-is=count>12 people are looking</p>", "count"},
		{"an id made up on each load", `<button id=r7 data-at>Save</button>`, `<button id=r19 data-is=save>Save</button>`, "save"},
		{"an icon drawn another way", `<button aria-label=Save><svg width=20 height=20 data-at><rect width=20 height=20 /></svg></button>`, `<button aria-label=Save data-is=save>S</button>`, "save"},
		{"a field with something typed in it", `<input aria-label=Name value=Ann data-at>`, `<input aria-label=Name data-is=name>`, "name"},
		{"one radio button of two", `<input type=radio name=size value=s><input type=radio name=size value=l data-at>`, `<input type=radio name=size value=l data-is=l><input type=radio name=size value=s data-is=s>`, "l"},
		{"covered by something else", "<button data-at>Go</button>", `<button data-is=go>Go</button><div data-is=cover style="position:fixed;inset:0;background:#fff"></div>`, "covered"},
		{"a link inside what was pressed isn't pressed", `<div style="height:80px" data-at></div><p>.</p>`, `<div style="height:80px"><a href=/x data-is=link style="display:block;height:80px"></a></div><p>.</p>`, "covered"},
		{"far down the page", "<button data-at>Go</button>", `<div style="height:3000px"></div><button data-is=go>Go</button>`, "go"},
		{"a part of the page that holds something else", `<aside data-at style="padding:40px"><p>One</p></aside>`, `<aside data-is=aside style="padding:40px"><p>One</p><p>Two</p></aside>`, "aside"},
		{"two such parts", `<aside data-at style="padding:40px"><p>One</p></aside>`, `<aside data-is=1><p>Two</p></aside><aside data-is=2><p>Three</p></aside>`, "missing"},
		{"bare ground that is taken up by something else", `<aside data-at style="height:80px"></aside>`, `<aside><div data-is=ad style="height:80px">Ad</div></aside>`, "covered"},
		{"in a frame", `<iframe srcdoc="<button data-at>Go</button>"></iframe>`, `<p>Down</p><iframe srcdoc="<p>x</p><button data-is=go>Go</button>"></iframe>`, "go"},
		{"in a frame of another site", `<iframe data-at sandbox srcdoc="<button>Go</button>"></iframe>`, `<iframe sandbox srcdoc="<button data-is=go>Go</button>"></iframe>`, "nothing"},
	} {
		place := func(id int, body string) {
			var done bool
			quoted, _ := json.Marshal(body)
			evaluate(ctx, t, s, id, fmt.Sprintf(`document.body.innerHTML = %s, scrollTo(0, 0), true`, quoted), &done)
			eventually(ctx, t, "the frames are ready", func() bool {
				evaluate(ctx, t, s, id, `[...document.querySelectorAll('iframe')].every(f => !f.contentDocument || f.contentDocument.body?.childElementCount > 0)`, &done)
				return done
			})
		}
		place(1, test.here)
		place(5, test.there)
		var at struct{ X, Y float64 }
		evaluate(ctx, t, s, 1, `(() => {
			let left = 0, top = 0, element = document.querySelector('[data-at]')
			for (const frame of document.querySelectorAll('iframe')) if (!element) {
				element = frame.contentDocument.querySelector('[data-at]')
				left = frame.getBoundingClientRect().left + frame.clientLeft
				top = frame.getBoundingClientRect().top + frame.clientTop
			}
			const box = element.getBoundingClientRect()
			return { x: left + box.left + box.width / 2, y: top + box.top + box.height / 2 }
		})()`, &at)
		from, _ := s.page(1)
		to, _ := s.page(5)
		var wanted json.RawMessage
		if err := from.inWorld(ctx, "describe", &wanted, at.X, at.Y); err != nil {
			t.Fatal(err)
		}
		if string(wanted) == "null" {
			if test.want != "nothing" {
				t.Errorf("%s: there was nothing to describe", test.name)
			}
			continue
		}
		var spot spotted
		if err := to.inWorld(ctx, "find", &spot, wanted, "press"); err != nil {
			t.Fatal(err)
		}
		got := spot.Problem
		if got == "" {
			evaluate(ctx, t, s, 5, fmt.Sprintf(`(() => {
				let x = %f, y = %f, element = document.elementFromPoint(x, y)
				if (element.localName === 'iframe') {
					const box = element.getBoundingClientRect()
					element = element.contentDocument.elementFromPoint(x - box.left - element.clientLeft, y - box.top - element.clientTop)
				}
				return element.closest('[data-is]')?.dataset.is ?? element.outerHTML
			})()`, spot.X, spot.Y), &got)
		}
		if got != test.want {
			t.Errorf("%s: got %q, want %q", test.name, got, test.want)
		}
	}
}
