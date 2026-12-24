package fixtures

// Forms has a small form and a large one, with every kind of field. What is sent is put in `sent`, and
// what the page heard of in `heard`.
const Forms = "/forms"

func forms() []byte {
	return document("Forms", `form { display: grid; gap: 8px; justify-items: start; margin-bottom: 24px; }
.trap { position: absolute; left: -5000px; }
.drawn { position: absolute; opacity: 0; }
@media (max-width: 500px) { .wide { display: none; } }
@media (min-width: 1000px) { form { grid-template-columns: repeat(3, 1fr); } }
`, `<script>
window.sent = []
window.heard = []
addEventListener('submit', event => { event.preventDefault(); sent.push(event.target.id) })
for (const kind of ['input', 'change', 'blur']) addEventListener(kind, event => heard.push(kind + ' ' + (event.composedPath()[0].name ?? '')), true)
</script>
<form id="search"><label>Search <input type="search" name="q"></label><button>Search</button></form>
<form id="order">
<label>First name <input name="firstName" autocomplete="given-name" required></label>
<label>Last name <input name="last_name" maxlength="12" required></label>
<label>Email address <input name="mail" type="email" required></label>
<label>Phone <input name="phone" type="tel" pattern="[0-9]{10}"></label>
<label>Postcode <input name="postcode" pattern="[A-Z]{1,2}[0-9][0-9A-Z]? [0-9][A-Z]{2}" required></label>
<label>Your site <input name="site" type="url"></label>
<label>Loaves <input name="loaves" type="number" min="3" max="12" step="3" required></label>
<label>Pick up <input name="pickup" type="date" min="2030-01-01" max="2030-12-31"></label>
<label>Born <input name="birthday" type="date" autocomplete="bday"></label>
<label>At <input name="at" type="time" min="10:00" max="16:00"></label>
<label>Password <input name="password" type="password" minlength="8" required></label>
<label>Again <input name="confirm" type="password" minlength="8" required></label>
<label>Country <select name="country" required onchange="document.querySelector('#region').innerHTML = this.value ? '<label>Region <input name=region required></label>' : ''"><option value="">Choose one</option><option value="gone" disabled>Nowhere</option><option value="fr">France</option><option value="uk">United Kingdom</option></select></label>
<span id="region"></span>
<label>Kind <input type="radio" name="kind" value="rye" required> Rye</label><label><input type="radio" name="kind" value="wheat"> Wheat</label>
<label class="terms"><input class="drawn" type="checkbox" name="terms" required> I agree</label>
<label>A message <textarea name="message"></textarea></label>
<label>Invented code <input name="invented" pattern="Q[0-9]Q"></label>
<label class="wide">Only where it is wide <input name="wide"></label>
<label>Fixed <input name="fixed" value="as it was" readonly></label>
<label>Off <input name="off" value="as it was" disabled></label>
<label>Picture <input name="picture" type="file"></label>
<span class="trap"><input name="trap" tabindex="-1"></span>
<input name="hidden" type="hidden" value="as it was">
<x-field></x-field>
<button name="send">Send</button><button type="reset">Start again</button>
</form>
<script>
customElements.define('x-field', class extends HTMLElement {
	connectedCallback() { this.attachShadow({ mode: 'open' }).innerHTML = '<input name="within" aria-label="City">' }
})
// Some frameworks watch what a script puts in a field, and pass over it.
{
	const field = document.querySelector('[name=firstName]')
	const { get, set } = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')
	let known = ''
	Object.defineProperty(field, 'value', { get, set(text) { known = text; set.call(this, text) } })
	field.addEventListener('input', () => { if (get.call(field) !== known) window.state = known = get.call(field) })
}
</script>`)
}
