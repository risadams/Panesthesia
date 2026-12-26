package fixtures

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

// Two pages that aren't in Pages, because they aren't the same in every pane.
const (
	// Told says what it was told about where it is: by the server in `sent`, by the browser in
	// `told()`, and in a frame from another site in `framed`.
	Told = "/told"
	// Unfit has no viewport tag, so a phone lays it out wide and shrinks it to fit.
	Unfit = "/unfit"
)

const toldScript = `
const is = query => matchMedia(query).matches
const told = () => ({
	width: innerWidth, height: innerHeight,
	touch: navigator.maxTouchPoints > 0 && 'ontouchstart' in window && is('(pointer: coarse)') && !is('(hover: hover)'),
	mouse: navigator.maxTouchPoints === 0 && !('ontouchstart' in window) && is('(pointer: fine)') && is('(hover: hover)'),
	scheme: is('(prefers-color-scheme: dark)') ? 'dark' : 'light',
	motion: is('(prefers-reduced-motion: reduce)') ? 'reduce' : 'no-preference',
	contrast: ['more', 'less'].find(much => is('(prefers-contrast: ' + much + ')')) ?? '',
	forced: is('(forced-colors: active)'), opaque: is('(prefers-reduced-transparency: reduce)'), print: is('print'),
	saving: navigator.connection?.saveData ?? false,
	language: navigator.language, written: new Intl.NumberFormat().resolvedOptions().locale,
	zone: Intl.DateTimeFormat().resolvedOptions().timeZone, way: getComputedStyle(document.documentElement).direction,
	agent: navigator.userAgent, platform: navigator.platform,
	mobile: navigator.userAgentData?.mobile ?? false, brands: (navigator.userAgentData?.brands ?? []).map(({ brand }) => brand),
})
`

func told(r *http.Request) []byte {
	sent, _ := json.Marshal(map[string]string{
		"agent": r.UserAgent(), "mobile": r.Header.Get("Sec-CH-UA-Mobile"), "platform": r.Header.Get("Sec-CH-UA-Platform"), "saving": r.Header.Get("Save-Data"), "language": r.Header.Get("Accept-Language"),
	})
	// json.Marshal escapes what could end the script.
	script := fmt.Sprintf("const sent = %s\n%s", sent, toldScript)
	if r.URL.Query().Has("frame") {
		return fmt.Appendf(nil, "<!doctype html><script>%s\nparent.postMessage({ ...told(), sent }, '*')</script>", script)
	}
	page := document("What this page was told", `body { color-scheme: light dark; }
pre { white-space: pre-wrap; }
iframe { display: none; }
`, `<pre></pre>
<script>`+script+`
let framed, worked
const show = () => document.querySelector('pre').textContent = JSON.stringify({ ...told(), sent, framed, worked }, null, 2)
addEventListener('message', event => { framed = event.data; show() })
// This computer under its other name is another site.
const frame = document.body.appendChild(document.createElement('iframe'))
frame.src = location.href.replace('127.0.0.1', 'localhost').replace(/[?#].*|$/, '?frame')
const worker = new Worker(URL.createObjectURL(new Blob(['postMessage(navigator.userAgent)'])))
worker.onmessage = event => { worked = event.data; show() }
addEventListener('resize', show)
show()
</script>`)
	return page
}

func unfit() []byte {
	page := document("Not made for phones", "", `<p>This was laid out for a desk.</p>
<button data-fixture="far" style="position: absolute; left: 700px; top: 1200px; width: 160px; height: 60px">Far</button>
<input aria-label="Name" data-fixture="name" style="position: absolute; left: 600px; top: 300px; width: 200px; height: 40px">
<div style="height: 4000px"></div>`)
	return bytes.Replace(page, []byte(`<meta name="viewport" content="width=device-width, initial-scale=1">`+"\n"), nil, 1)
}
