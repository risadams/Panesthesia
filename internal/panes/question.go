package panes

import (
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

// Question is something that a page waits for an answer to. When several panes ask the same, it is
// one question, and its answer is for them all.
type Question struct {
	ID int `json:"id"`
	// "alert", "confirm" or "prompt" as a page's script asks them, "leave" before leaving a page
	// that has something unsaved, and "sign-in" for a name and a password. Empty for none.
	Kind    string `json:"kind"`
	Site    string `json:"site"`    // Who asks, such as "localhost:5173".
	Message string `json:"message"` // The page's own words.
	Value   string `json:"value"`   // What a prompt begins with.
	Again   bool   `json:"again"`   // Whether the last answer was wrong, for "sign-in".
	Panes   []int  `json:"panes"`   // Those that ask.
}

// Answer is the answer to a Question.
type Answer struct {
	OK       bool   `json:"ok"`
	Text     string `json:"text"` // What a prompt asked for, or the name to sign in with.
	Password string `json:"password"`

	files []string
}

// Files is what a page wants when it asks for files.
type Files struct {
	Several bool
	Folder  bool
	Accept  []string // As in HTML: ".pdf", "image/*", "image/png". Empty for any.
}

// Patterns returns what the names of the files look like, such as "*.png;*.pdf". It is empty if that
// can't be said, and then any will do.
func (f Files) Patterns() string {
	known := map[string]string{
		"image/*": "*.png;*.jpg;*.jpeg;*.gif;*.webp;*.avif;*.svg;*.bmp;*.ico", "image/jpeg": "*.jpg;*.jpeg", "image/svg+xml": "*.svg",
		"audio/*": "*.mp3;*.wav;*.ogg;*.m4a;*.flac;*.aac", "video/*": "*.mp4;*.webm;*.mov;*.mkv;*.avi",
		"text/plain": "*.txt", "text/csv": "*.csv", "text/html": "*.html;*.htm",
		"application/pdf": "*.pdf", "application/json": "*.json", "application/zip": "*.zip",
		"image/png": "*.png", "image/gif": "*.gif", "image/webp": "*.webp", "image/avif": "*.avif",
	}
	var all []string
	for _, kind := range f.Accept {
		extension, plain := strings.CutPrefix(kind, ".")
		switch {
		// The page's words, so nothing goes in that isn't part of a name.
		case plain && extension != "" && strings.Trim(extension, "abcdefghijklmnopqrstuvwxyz0123456789_-") == "":
			all = append(all, "*."+extension)
		case known[kind] != "":
			all = append(all, known[kind])
		default:
			return ""
		}
	}
	return strings.Join(all, ";")
}

// late is how long after an answer a pane that follows may still come to ask the same.
const late = 5 * time.Second

// questions is what the pages wait for, the oldest first. The window asks one at a time.
type questions struct {
	mu     sync.Mutex
	last   int
	open   []*asking
	recent []*answered
}

type asking struct {
	Question
	waiting map[int]func(Answer)
}

type answered struct {
	about  string
	answer Answer
	at     time.Time
	owed   map[int]bool // The panes that follow and hadn't asked yet.
	had    map[int]bool
}

func (q Question) about() string {
	return strings.Join([]string{q.Kind, q.Site, q.Message, q.Value}, "\x00")
}

func (q *questions) clear() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.open, q.recent = nil, nil
}

// question asks something for a pane, or adds the pane to those that ask the same. `then` is
// called with the answer. It may be called at once, and must not wait for the browser. It
// returns the question's number if it is a new one.
func (s *Service) question(p *page, asked Question, then func(Answer)) (made int) {
	q := &s.questions
	q.mu.Lock()
	q.recent = slices.DeleteFunc(q.recent, func(a *answered) bool { return time.Since(a.at) > late })
	about := asked.about()
	for _, before := range q.recent {
		if before.about != about {
			continue
		}
		if before.owed[p.id] {
			delete(before.owed, p.id)
			before.had[p.id] = true
			q.mu.Unlock()
			then(before.answer)
			return 0
		}
		asked.Again = asked.Again || before.had[p.id] && before.answer.OK
	}
	defer q.mu.Unlock()
	for _, open := range q.open {
		if open.about() == about && open.waiting[p.id] == nil {
			open.waiting[p.id] = then
			open.Panes = append(open.Panes, p.id)
			slices.Sort(open.Panes)
			s.show()
			return 0
		}
	}
	q.last++
	asked.ID, asked.Panes = q.last, []int{p.id}
	q.open = append(q.open, &asking{asked, map[int]func(Answer){p.id: then}})
	s.show()
	return asked.ID
}

// show tells the window what to ask now. The questions' mu is held.
func (s *Service) show() {
	var next Question
	for _, open := range s.questions.open {
		if open.Kind != "files" { // The system asks for these.
			next = open.Question
			next.Panes = slices.Clone(next.Panes)
			break
		}
	}
	s.say(func() { s.tell.Questioned(next) })
}

// Answer answers a question in every pane that asked it. Those that follow and are about to ask it
// get the same answer.
func (s *Service) Answer(_ context.Context, id int, answer Answer) error {
	q := &s.questions
	q.mu.Lock()
	i := slices.IndexFunc(q.open, func(open *asking) bool { return open.ID == id })
	if i < 0 {
		q.mu.Unlock()
		return nil // Its page has gone, and the question with it.
	}
	open := q.open[i]
	q.open = slices.Delete(q.open, i, i+1)
	done := &answered{about: open.about(), answer: answer, at: time.Now(), owed: map[int]bool{}, had: map[int]bool{}}
	// The browser asks for a name and a password for one pane at a time, and they do for all.
	everyone := open.Kind == "sign-in"
	followed := everyone
	for id := range open.waiting {
		done.had[id] = true
		followed = followed || s.sync.synced(id)
	}
	if followed {
		for _, pane := range reference {
			if !done.had[pane.ID] && (everyone || s.sync.synced(pane.ID)) {
				done.owed[pane.ID] = true
			}
		}
	}
	q.recent = append(q.recent, done)
	s.show()
	q.mu.Unlock()
	for _, then := range open.waiting {
		then(answer)
	}
	return nil
}

// withdraw drops what a pane asks, because its page has gone or stopped asking. Only questions of
// the kinds named are dropped.
func (s *Service) withdraw(p *page, kinds ...string) {
	q := &s.questions
	q.mu.Lock()
	defer q.mu.Unlock()
	changed := false
	q.open = slices.DeleteFunc(q.open, func(open *asking) bool {
		if open.waiting[p.id] == nil || !slices.Contains(kinds, open.Kind) {
			return false
		}
		changed = true
		delete(open.waiting, p.id)
		open.Panes = slices.DeleteFunc(open.Panes, func(id int) bool { return id == p.id })
		return len(open.waiting) == 0
	})
	if changed {
		s.show()
	}
}

func site(address string) string {
	parsed, err := url.Parse(address)
	if err != nil {
		return ""
	}
	return parsed.Host
}

var scripted = map[string]string{"alert": "alert", "confirm": "confirm", "prompt": "prompt", "beforeunload": "leave"}

// listen deals with what the browser reports and a pane can't show.
func (s *Service) listen(ctx context.Context, p *page) error {
	p.On("Page.javascriptDialogOpening", func(params json.RawMessage) {
		var opened struct {
			URL     string `json:"url"`
			Message string `json:"message"`
			Kind    string `json:"type"`
			Value   string `json:"defaultPrompt"`
		}
		_ = json.Unmarshal(params, &opened)
		p.stopped.Store(true)
		asked := Question{Kind: scripted[opened.Kind], Site: site(opened.URL), Message: opened.Message, Value: opened.Value}
		if asked.Kind == "leave" {
			asked.Message = "" // Browsers no longer show the page's own words here.
		}
		s.question(p, asked, func(answer Answer) {
			_ = p.Send("Page.handleJavaScriptDialog", map[string]any{"accept": answer.OK, "promptText": answer.Text})
		})
	})
	p.On("Page.javascriptDialogClosed", func(json.RawMessage) {
		p.stopped.Store(false)
		s.withdraw(p, "alert", "confirm", "prompt", "leave")
	})
	p.On("Page.fileChooserOpened", func(params json.RawMessage) {
		var opened struct {
			Mode string `json:"mode"`
			Node int    `json:"backendNodeId"`
		}
		if json.Unmarshal(params, &opened) != nil || opened.Node == 0 {
			return
		}
		go s.chooseFiles(p, opened.Node, opened.Mode == "selectMultiple")
	})
	// The window it would open is kept shut (chromium.KeepWindowsShut), and its page opens here.
	// Panes that follow do the same, each with its own.
	p.On("Page.windowOpen", func(params json.RawMessage) {
		var opened struct {
			URL string `json:"url"`
		}
		_ = json.Unmarshal(params, &opened)
		if to, err := url.Parse(opened.URL); err != nil || to.Scheme != "http" && to.Scheme != "https" {
			go s.note(p.id, "window") // A script means to fill it, and has nothing to fill.
			return
		}
		_ = p.Send("Page.navigate", map[string]any{"url": opened.URL})
	})
	p.On("Page.downloadWillBegin", func(json.RawMessage) { go s.note(p.id, "download") })
	return p.Call(ctx, "Page.setInterceptFileChooserDialog", map[string]any{"enabled": true}, nil)
}

// chooseFiles asks for files once, and gives them to every pane that wants them.
func (s *Service) chooseFiles(p *page, node int, several bool) {
	ctx, cancel := context.WithTimeout(context.Background(), describing)
	defer cancel()
	var field struct {
		Node struct {
			Attributes []string `json:"attributes"` // Names and values by turns.
		} `json:"node"`
	}
	if p.Call(ctx, "DOM.describeNode", map[string]any{"backendNodeId": node}, &field) != nil {
		return
	}
	wanted := Files{Several: several}
	accept := ""
	for i := 0; i+1 < len(field.Node.Attributes); i += 2 {
		switch field.Node.Attributes[i] {
		case "accept":
			accept = field.Node.Attributes[i+1]
		case "webkitdirectory":
			wanted.Folder = true
		}
	}
	for kind := range strings.SplitSeq(accept, ",") {
		if kind = strings.ToLower(strings.TrimSpace(kind)); kind != "" {
			wanted.Accept = append(wanted.Accept, kind)
		}
	}
	about, _ := json.Marshal(wanted)
	made := s.question(p, Question{Kind: "files", Message: string(about)}, func(answer Answer) {
		if answer.OK {
			_ = p.Send("DOM.setFileInputFiles", map[string]any{"files": answer.files, "backendNodeId": node})
		}
	})
	if made == 0 {
		return
	}
	chosen, err := s.tell.ChooseFiles(wanted)
	_ = s.Answer(ctx, made, Answer{OK: err == nil && len(chosen) > 0, files: chosen})
}

// signing is where a pane is in signing in to a site.
type signing struct {
	mu sync.Mutex
	// Empty, "asking" while the browser is to ask for a name, and "settled" once a page came of
	// that, whichever it was.
	state string
}

// signIn has the browser ask for the name and the password that a page wants. It asks for them only
// while it is told to hold every request for a page, so that is only done when it has to be.
func (s *Service) signIn(p *page) {
	p.signing.mu.Lock()
	defer p.signing.mu.Unlock()
	if p.signing.state != "" { // It was asked, and nobody gave a name. This is the page that says so.
		p.signing.state = ""
		return
	}
	p.signing.state = "asking"
	p.On("Fetch.requestPaused", func(params json.RawMessage) {
		_ = p.Send("Fetch.continueRequest", map[string]any{"requestId": request(params)})
	})
	p.On("Fetch.authRequired", func(params json.RawMessage) {
		var wanted struct {
			By struct {
				Origin string `json:"origin"`
				Realm  string `json:"realm"`
			} `json:"authChallenge"`
		}
		_ = json.Unmarshal(params, &wanted)
		id := request(params)
		s.question(p, Question{Kind: "sign-in", Site: site(wanted.By.Origin), Message: wanted.By.Realm}, func(answer Answer) {
			response := map[string]any{"response": "CancelAuth"}
			if answer.OK {
				response = map[string]any{"response": "ProvideCredentials", "username": answer.Text, "password": answer.Password}
			}
			_ = p.Send("Fetch.continueWithAuth", map[string]any{"requestId": id, "authChallengeResponse": response})
		})
	})
	_ = p.Send("Fetch.enable", map[string]any{"handleAuthRequests": true, "patterns": []map[string]any{{"urlPattern": "*", "resourceType": "Document"}}})
	_ = p.Send("Page.reload", nil)
}

// arrived says that another page has come, and stops holding requests if it was asked for with a
// name and a password.
func (p *page) arrived() {
	p.signing.mu.Lock()
	defer p.signing.mu.Unlock()
	if p.signing.state == "asking" {
		p.signing.state = "settled"
		_ = p.Send("Fetch.disable", nil)
	} else {
		p.signing.state = ""
	}
}

func request(params json.RawMessage) string {
	var paused struct {
		ID string `json:"requestId"`
	}
	_ = json.Unmarshal(params, &paused)
	return paused.ID
}
