package fixtures

import "net/http"

// Pickers has everything that a browser opens outside the page. It isn't in Pages, because
// pressing these isn't like pressing anything else. What changes is put in `changed`.
const Pickers = "/pickers"

func pickers(r *http.Request) []byte {
	const script = `<script>
window.changed = []
for (const kind of ['input', 'change']) {
	addEventListener(kind, event => {
		const [target] = event.composedPath()
		changed.push(kind + ' ' + target.name + '=' + target.value)
	}, true)
}
window.moved = []
for (const kind of ['focusin', 'focusout', 'focus', 'blur']) addEventListener(kind, event => moved.push(kind + ' ' + (event.target.name ?? '')), true)
</script>`
	if r.URL.Query().Has("frame") {
		return []byte("<!doctype html>" + script + `<body style="margin: 0"><select aria-label="Framed" name="framed" style="width: 180px; height: 30px"><option>red<option>green</select>`)
	}
	return document("Things to choose from", `form { display: grid; gap: 20px; justify-items: start; }
form > *, form label > * { width: 200px; height: 32px; box-sizing: border-box; }
@media (min-width: 1000px) { form { grid-template-columns: repeat(3, 1fr); } .late { order: -1; } }
.own, .own::picker(select) { appearance: base-select; }
`, script+`<form onsubmit="return false">
<select aria-label="Country" name="country" title="Where to send it">
<option value="">Choose one</option>
<optgroup label="Near"><option value="be">Belgium</option><option value="nl">Netherlands</option></optgroup>
<optgroup label="Far"><option value="nz">New Zealand</option><option value="aq" disabled>Antarctica</option></optgroup>
</select>
<input aria-label="Day" name="day" type="date" min="2026-01-01" max="2026-12-31">
<input aria-label="Hour" name="hour" type="time" step="900">
<input aria-label="Colour" name="colour" type="color" value="#336699">
<input aria-label="Fruit" name="fruit" list="fruits" autocomplete="off">
<datalist id="fruits"><option value="Apple"><option value="Apricot"><option value="Banana">Long and yellow</option></datalist>
<button type="button" name="calendar" onclick="document.querySelector('[name=day]').showPicker()">Calendar</button>
<select aria-label="Drawn by the page" name="own" class="own"><option>one<option>two</select>
<x-shaded class="late"></x-shaded>
<iframe class="late" src="?frame" style="border: 5px solid; height: 70px"></iframe>
<p title="Said by the paragraph">A paragraph with <b title="Said by the word">a word</b> in it.</p>
</form>
<script>
customElements.define('x-shaded', class extends HTMLElement {
	connectedCallback() {
		this.attachShadow({ mode: 'open' }).innerHTML = '<select aria-label="Shaded" name="shaded" style="width: 180px; height: 30px"><option>small<option>large</select>'
	}
})
// Lists differ by width now and then.
if (innerWidth >= 1000) document.querySelector('[name=country]').options[0].after(new Option('Everywhere', 'all'))
</script>`)
}
