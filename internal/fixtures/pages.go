package fixtures

import (
	"fmt"
	"strings"
)

var words = strings.Fields(`the shop on the corner opens early and sells bread books and
	string to people who walk past it every day without thinking much about who keeps the
	lights on or why the window is never quite the same twice in one week`)

// sentence makes a sentence that is the same for the same number, and rarely the same as
// another's.
func sentence(number, length int) string {
	var out strings.Builder
	for i := range length {
		word := words[(number*7+i*(number%5+1))%len(words)]
		if i == 0 {
			word = strings.ToUpper(word[:1]) + word[1:]
		} else {
			out.WriteByte(' ')
		}
		out.WriteString(word)
	}
	out.WriteByte('.')
	return out.String()
}

func text() string {
	var out strings.Builder
	for section := 1; section <= 30; section++ {
		fmt.Fprintf(&out, "<h2 data-fixture=\"section-%d\">Section %d</h2>\n", section, section)
		for p := 1; p <= 4; p++ {
			fmt.Fprintf(&out, "<p data-fixture=\"section-%d-paragraph-%d\">", section, p)
			for s := range 4 {
				fmt.Fprintf(&out, "%s ", sentence(section*16+p*4+s, 14+(section+s)%9))
			}
			out.WriteString("</p>\n")
		}
	}
	return out.String()
}

const picturesStyle = `main { display: grid; gap: 16px; grid-template-columns: repeat(auto-fill, minmax(280px, 1fr)); }
img { display: block; width: 100%; height: auto; box-shadow: 0 4px 16px #0006; border-radius: 12px; }
figure { margin: 0; }
`

func pictures() string {
	var out strings.Builder
	out.WriteString("<main>\n")
	for n := 1; n <= pictureCount; n++ {
		fmt.Fprintf(&out, "<figure data-fixture=\"figure-%d\"><img src=\"/picture/%d\" width=\"480\" height=\"320\" alt=\"Pattern %d\"><figcaption>Pattern %d</figcaption></figure>\n", n, n, n, n)
	}
	return out.String() + "</main>"
}

const animationStyle = `.track { height: 80px; margin: 16px 0; background: #e8dfd0; overflow: hidden; }
.ball { width: 80px; height: 80px; border-radius: 50%; background: #cb0162; animation: roll 2s linear infinite alternate; }
@keyframes roll { from { margin-left: 0; } to { margin-left: calc(100% - 80px); } }
`

// The ball moves by its margin, so that every step is laid out and painted. A transform could
// be moved without painting anything, which would flatter a measurement.
func animation() string {
	return strings.Repeat("<div class=\"track\"><div class=\"ball\"></div></div>\n", 6) +
		`<p>Frame <output data-fixture="frame">0</output></p>
<script>
const frame = document.querySelector('output');
let count = 0;
requestAnimationFrame(function next() { frame.textContent = ++count; requestAnimationFrame(next); });
</script>`
}

var layoutStyle = fmt.Sprintf(`main { display: grid; gap: 16px; grid-template-columns: 1fr; }
article { padding: 16px; background: #fff; border: 1px solid #d8cdbb; }
@media (min-width: %dpx) { main { grid-template-columns: 1fr 1fr; } }
@media (min-width: %dpx) { main { grid-template-columns: 1fr 1fr 1fr; } }
`, Medium, Wide)

func layout() string {
	var out strings.Builder
	out.WriteString("<main>\n")
	for n := 1; n <= 30; n++ {
		fmt.Fprintf(&out, "<article data-fixture=\"card-%d\"><h2>Card %d</h2><p>%s</p><button data-fixture=\"card-%d-button\">Open card %d</button></article>\n",
			n, n, sentence(n, 20+n%12), n, n)
	}
	return out.String() + "</main>"
}

const sidewaysStyle = `table { border-collapse: collapse; width: 1600px; }
td, th { border: 1px solid #d8cdbb; padding: 8px; text-align: left; }
`

func sideways() string {
	var out strings.Builder
	out.WriteString("<table>\n")
	for row := range 40 {
		out.WriteString("<tr>")
		for column := 1; column <= 12; column++ {
			if row == 0 {
				fmt.Fprintf(&out, "<th data-fixture=\"column-%d\">Column %d</th>", column, column)
			} else {
				fmt.Fprintf(&out, "<td data-fixture=\"cell-%d-%d\">%d</td>", row, column, row*column)
			}
		}
		out.WriteString("</tr>\n")
	}
	return out.String() + "</table>"
}

const repeatedStyle = `li { padding: 12px; border-bottom: 1px solid #d8cdbb; }
`

// repeated has nothing to tell one row from the next but its place in the list. Half the rows
// have an id that another row has too, as careless pages do.
func repeated() string {
	var out strings.Builder
	out.WriteString("<ul>\n")
	for n := 1; n <= 40; n++ {
		id := ""
		if n%2 == 0 {
			id = ` id="row"`
		}
		fmt.Fprintf(&out, "<li%s data-fixture=\"row-%d\">Paperback <button data-fixture=\"row-%d-buy\">Buy</button> <button data-fixture=\"row-%d-save\">Save</button></li>\n", id, n, n, n)
	}
	return out.String() + "</ul>"
}

var movedStyle = fmt.Sprintf(`main { display: flex; flex-direction: column; gap: 16px; }
main > * { padding: 16px; background: #fff; border: 1px solid #d8cdbb; }
@media (min-width: %dpx) { main { flex-direction: row-reverse; } main > * { flex: 1; } }
`, Wide)

// moved changes order in both of the ways pages do it: the styles draw the three parts the other
// way round, and script takes the search box out of one parent and puts it into another.
func moved() string {
	return fmt.Sprintf(`<header data-fixture="header"><form data-fixture="search"><input aria-label="Search" data-fixture="search-box"><button type="button" data-fixture="search-button">Search</button></form></header>
<main>
<nav data-fixture="menu"><a href="#new" data-fixture="menu-new">New</a> <a href="#used" data-fixture="menu-used">Used</a></nav>
<section data-fixture="content"><h2>Content</h2><p>%s</p></section>
<aside data-fixture="aside"><h2>Aside</h2><p>%s</p></aside>
</main>
<script>
const wide = matchMedia('(min-width: %dpx)');
const search = document.querySelector('form');
const place = () => document.querySelector(wide.matches ? 'aside' : 'header').append(search);
wide.addEventListener('change', place);
place();
</script>`, sentence(3, 40), sentence(5, 30), Wide)
}

var missingStyle = fmt.Sprintf(`nav { display: none; }
@media (min-width: %[1]dpx) { nav { display: block; } #menu { display: none; } }
`, Medium)

// missing hides the links on a narrow page and the menu button on others, and only a wide page
// has the offer at all.
func missing() string {
	return fmt.Sprintf(`<button id="menu" data-fixture="menu-button">Menu</button>
<nav data-fixture="links"><a href="#new" data-fixture="link-new">New</a> <a href="#used" data-fixture="link-used">Used</a></nav>
<p data-fixture="always">%s</p>
<div id="offers"></div>
<script>
const wide = matchMedia('(min-width: %dpx)');
const offers = document.getElementById('offers');
const place = () => { offers.innerHTML = wide.matches ? '<button data-fixture="offer">See the offer</button>' : ''; };
wide.addEventListener('change', place);
place();
</script>`, sentence(9, 30), Wide)
}

const flashStyle = `body { min-height: 100vh; background: #000; color: #888; }
body.on { background: #fff; }
`

// flash changes every pixel at once, so that how long a press takes to show can be timed by
// looking at any one of them.
func flash() string {
	return `<p>Press anywhere.</p>
<script>addEventListener('mousedown', () => document.body.classList.toggle('on'));</script>`
}
