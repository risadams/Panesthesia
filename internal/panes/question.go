package panes

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
)

// Question is something that a page waits for an answer to. When several panes ask the same, it is
// one question, and its answer is for them all.
type Question struct {
	ID int `json:"id"`
	// "alert", "confirm" or "prompt" as a page's script asks them, "leave" before leaving a page
	// that has something unsaved, "sign-in" for a name and a password, "files", and "certificate"
	// before going on to a site nearby whose certificate isn't trusted. Empty for none.
	Kind    string `json:"kind"`
	Site    string `json:"site"`    // Who asks, such as "localhost:5173".
	Message string `json:"message"` // The page's own words. For "certificate", the browser's name for what is wrong.
	Value   string `json:"value"`   // What a prompt begins with.
	Again   bool   `json:"again"`   // Whether the last answer was wrong, for "sign-in".
	Files   *Wants `json:"files"`   // For "files", what it wants.
	Panes   []int  `json:"panes"`   // Those that ask.
}

// Answer is the answer to a Question.
type Answer struct {
	OK       bool   `json:"ok"`
	Text     string `json:"text"` // What a prompt asked for, or the name to sign in with.
	Password string `json:"password"`
	Sample   Sample `json:"sample,omitzero"` // For "files".

	files []string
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
	files, _ := json.Marshal(q.Files)
	return strings.Join([]string{q.Kind, q.Site, q.Message, q.Value, string(files)}, "\x00")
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
	if len(s.questions.open) > 0 {
		next = s.questions.open[0].Question
		next.Panes = slices.Clone(next.Panes)
	}
	s.say(func() { s.tell.Questioned(next) })
}

// Answer answers a question in every pane that asked it. Those that follow and are about to ask it
// get the same answer.
func (s *Service) Answer(_ context.Context, id int, answer Answer) error {
	awake := s.awake()
	q := &s.questions
	find := func() int { return slices.IndexFunc(q.open, func(open *asking) bool { return open.ID == id }) }
	q.mu.Lock()
	i := find()
	if i >= 0 && q.open[i].Files != nil && answer.OK {
		wants := *q.open[i].Files
		q.mu.Unlock() // A large one takes a moment.
		var err error
		if answer.files, err = s.samples.make(wants, answer.Sample); err != nil {
			return err // It is asked still.
		}
		q.mu.Lock()
		i = find()
	}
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
	if followed && open.Kind != "certificate" { // What is said of a site holds for them all already.
		for id := range awake {
			if !done.had[id] && (everyone || s.sync.synced(id)) {
				done.owed[id] = true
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
		_ = json.Unmarshal(params, &opened)
		if opened.Node == 0 { // A script asks to read or write files where they are, and is refused.
			go s.note(p.id, "picker")
			return
		}
		go s.askFiles(p, opened.Node, opened.Mode == "selectMultiple")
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
	p.On("Page.downloadWillBegin", func(params json.RawMessage) {
		var begun struct {
			Name string `json:"suggestedFilename"`
		}
		_ = json.Unmarshal(params, &begun)
		go s.takeNote(Note{p.id, "download", plainName(begun.Name)})
	})
	if err := doubt(ctx, p.Page, func(event int, name string, at *url.URL) { s.doubted(p, event, name, at) }); err != nil {
		return err
	}
	return p.Call(ctx, "Page.setInterceptFileChooserDialog", map[string]any{"enabled": true}, nil)
}

// plainName returns a name that a page gave a file, fit to be shown.
func plainName(name string) string {
	const most = 80
	letters := []rune(strings.Map(func(letter rune) rune {
		if unicode.IsPrint(letter) {
			return letter
		}
		return -1
	}, name))
	if len(letters) > most {
		letters = append(letters[:most], '…')
	}
	return string(letters)
}

// askFiles asks what to give a field for files. Panes that want the same are given the same.
func (s *Service) askFiles(p *page, node int, several bool) {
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
	accept, folder := "", false
	for i := 0; i+1 < len(field.Node.Attributes); i += 2 {
		switch field.Node.Attributes[i] {
		case "accept":
			accept = field.Node.Attributes[i+1]
		case "webkitdirectory":
			folder = true
		}
	}
	wants := wantsFor(accept)
	wants.Several, wants.Folder = several, folder
	s.question(p, Question{Kind: "files", Site: site(p.where.address()), Files: &wants}, func(answer Answer) {
		if answer.OK {
			_ = p.Send("DOM.setFileInputFiles", map[string]any{"files": answer.files, "backendNodeId": node})
		}
	})
}

// Drop asks for samples, and drops them on what is at a point of a pane, and on the same in those that
// follow it. A page may have a place for that instead of a field, or as well.
func (s *Service) Drop(ctx context.Context, id int, x, y float64) error {
	p, err := s.page(id)
	if err != nil {
		return err
	}
	shrunk := p.told.shrunk()
	at := action{leader: p, event: Event{Kind: "press", X: x / shrunk, Y: y / shrunk}}
	if err := p.inWorld(ctx, "describe", &at.target, at.event.X, at.event.Y); err != nil {
		return errors.New("the page doesn't answer")
	}
	s.sync.lead(id)
	wants := wantsFor("")
	wants.Drop = true
	s.question(p, Question{Kind: "files", Site: site(p.where.address()), Files: &wants}, func(answer Answer) {
		if answer.OK {
			go s.drop(at, answer.files)
		}
	})
	return nil
}

func (s *Service) drop(at action, files []string) {
	ctx, cancel := context.WithTimeout(context.Background(), appearing+describing)
	defer cancel()
	put := func(p *page, x, y float64) {
		p.settler.touch()
		var landed bool
		_ = p.inWorld(ctx, "hasLanded", &landed, x, y)
		for _, kind := range []string{"dragEnter", "dragOver", "drop"} {
			if p.Call(ctx, "Input.dispatchDragEvent", map[string]any{
				"type": kind, "x": x, "y": y,
				"data": map[string]any{"items": []any{}, "files": files, "dragOperationsMask": 1},
			}, nil) != nil {
				return
			}
		}
		if p.inWorld(ctx, "hasLanded", &landed, x, y) == nil && !landed {
			s.note(p.id, "undropped")
		}
	}
	var all sync.WaitGroup
	defer all.Wait()
	all.Go(func() { put(at.leader, at.event.X, at.event.Y) })
	if !s.sync.synced(at.leader.id) {
		return
	}
	for id, p := range s.awake() {
		if id == at.leader.id || !s.sync.synced(id) {
			continue
		}
		all.Go(func() {
			found := p.find(ctx, at)
			s.note(id, found.Problem)
			if found.Problem == "" {
				put(p, found.X, found.Y)
			}
		})
	}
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
