package fixtures

import "net/http"

const (
	// Questions asks for what a browser answers outside the page. It keeps the answers in `got`.
	Questions = "/questions"
	// Locked wants a name and a password: "reader" and "open sesame".
	Locked = "/locked"
)

func questions(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Has("file") {
		w.Header().Set("Content-Disposition", `attachment; filename="report.txt"`)
		send(w, "text/plain; charset=utf-8", []byte("a report"))
		return
	}
	send(w, "text/html; charset=utf-8", document("Questions", "body > * { display: block; margin: 12px; }", `<button name="alert" onclick="alert('Saved'); got.push('seen')">Alert</button>
<button name="confirm" onclick="got.push(confirm('Delete it?'))">Confirm</button>
<button name="prompt" onclick="got.push(prompt('Your name?', 'Ann'))">Prompt</button>
<button name="unsaved" onclick="window.addEventListener('beforeunload', event => event.preventDefault())">Change something</button>
<input name="file" aria-label="Pictures" type="file" multiple accept="image/*,.pdf" onchange="got.push([...this.files].map(file => file.name).join())">
<input name="one" aria-label="A table" type="file" accept=".csv">
<input name="folder" aria-label="A folder" type="file" webkitdirectory>
<button name="picker" onclick="showOpenFilePicker().catch(error => got.push(error.name))">From where it is</button>
<div name="drop" style="padding: 20px; border: 2px dashed" ondragenter="got.push('over')" ondragover="event.preventDefault()" ondrop="event.preventDefault(); got.push([...event.dataTransfer.files].map(file => file.name).join()); window.dropped = [...event.dataTransfer.files]">Drop files here</div>
<a name="new" href="/text" target="_blank">In a new window</a>
<button name="script" onclick="window.open('/layout')">From a script</button>
<button name="blank" onclick="window.open('')">An empty one</button>
<a name="download" href="?file">A download</a>
<script>window.got = []</script>`))
}

func locked(w http.ResponseWriter, r *http.Request) {
	if name, password, ok := r.BasicAuth(); !ok || name != "reader" || password != "open sesame" {
		w.Header().Set("WWW-Authenticate", `Basic realm="The staging site"`)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	send(w, "text/html; charset=utf-8", document("Unlocked", "", "<p>You're in.</p>"))
}
