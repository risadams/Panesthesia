package panes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/risadams/panesthesia/internal/chromium"
)

// Place is where a pane is.
type Place struct {
	Pane    int    `json:"pane"`
	Address string `json:"address"` // Empty before anything has been opened.
	Loading bool   `json:"loading"`
	Back    bool   `json:"back"` // Whether there is somewhere to go back to.
	Forward bool   `json:"forward"`
	Crashed bool   `json:"crashed"` // Whether its page has crashed. Loading it again helps.
	Turn    int    `json:"turn"`    // Counts up with each change, so that old news is known for what it is.
}

// whereabouts keeps track of one pane's Place.
type whereabouts struct {
	loading, crashed atomic.Bool
	turning          turning

	mu    sync.Mutex
	last  Place
	busy  bool // Whether it is being found out,
	again bool // and has to be once more after that.
}

// history is where a pane has been.
type history struct {
	Current int `json:"currentIndex"`
	Entries []struct {
		ID  int    `json:"id"`
		URL string `json:"url"`
		By  string `json:"transitionType"`
	} `json:"entries"`
}

func (p *page) history(ctx context.Context) (history, error) {
	ctx, cancel := context.WithTimeout(ctx, swapping)
	defer cancel()
	for {
		var got history
		err := p.Call(ctx, "Page.getNavigationHistory", nil, &got)
		var refusal *chromium.Error
		if !errors.As(err, &refusal) || !strings.Contains(refusal.Message, "active page") {
			return got, err
		}
		select {
		case <-ctx.Done():
			return got, err
		case <-time.After(20 * time.Millisecond):
		}
	}
}

// swapping is how long a pane may be without a page. Another site has another process, and while the
// browser goes from one to the other, it says that there is no active page.
const swapping = 2 * time.Second

// at returns the address of an entry, or nothing if there is none. The empty page that every pane
// begins with is none.
func (h history) at(i int) string {
	if i < 0 || i >= len(h.Entries) || h.Entries[i].URL == "about:blank" {
		return ""
	}
	return h.Entries[i].URL
}

// address returns where the pane was when it last said so.
func (w *whereabouts) address() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.last.Address
}

// located waits until it is known where a pane is, if it has just gone somewhere. The browser says that
// a page has come before anything can be read from it, so whoever has read something and then waits for
// this has the address that it came from, or a later one.
func (w *whereabouts) located() {
	for end := time.Now().Add(swapping); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		w.mu.Lock()
		busy := w.busy
		w.mu.Unlock()
		if !busy {
			return
		}
	}
}

// Places returns where the panes are, for a window that wasn't there yet when they said so.
func (s *Service) Places() []Place {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := []Place{}
	for id, page := range s.pages {
		page.where.mu.Lock()
		place := page.where.last
		page.where.mu.Unlock()
		if place.Pane == id { // Nothing is known of it before that.
			all = append(all, place)
		}
	}
	return all
}

// watch follows where a pane goes, whoever takes it there.
func (s *Service) watch(ctx context.Context, p *page) error {
	// ofPage says whether something is about the page itself, and what its load is called.
	ofPage := func(params json.RawMessage) (string, bool) {
		var event struct {
			ID    string `json:"frameId"`
			Frame struct {
				ID   string `json:"id"`
				Load string `json:"loaderId"`
			} `json:"frame"`
		}
		is := json.Unmarshal(params, &event) == nil && (event.ID == p.Frame() || event.Frame.ID == p.Frame())
		return event.Frame.Load, is
	}
	arrived := func(load string) {
		if p.where.turning.arrived(load) {
			s.forgetWay(p)
		}
	}
	for event, change := range map[string]func(load string){
		"Page.frameStartedLoading": func(string) { p.where.loading.Store(true) },
		"Page.frameStoppedLoading": func(string) {
			p.where.loading.Store(false)
			// One that is out of sight never comes to rest, because nothing is drawn of it.
			time.AfterFunc(calm, func() {
				ctx, cancel := context.WithTimeout(context.Background(), describing)
				defer cancel()
				s.measured(ctx, p)
			})
		},
		"Page.frameNavigated": func(load string) {
			p.where.crashed.Store(false)
			p.dealing.Store(nil)
			p.interrupted()
			s.withdraw(p, "files", "certificate") // It was the page before that wanted them.
			s.certificates.undoubted(p)
			arrived(load)
		},
		"Page.navigatedWithinDocument": func(string) { arrived("") },
	} {
		p.On(event, func(params json.RawMessage) {
			if load, is := ofPage(params); is {
				change(load)
				s.locate(p)
			}
		})
	}
	p.On("Inspector.targetCrashed", func(json.RawMessage) {
		p.where.crashed.Store(true)
		p.where.loading.Store(false)
		p.stopped.Store(false)
		s.withdraw(p, "alert", "confirm", "prompt", "leave", "sign-in", "files", "certificate")
		s.certificates.undoubted(p)
		s.locate(p)
	})
	return p.Call(ctx, "Inspector.enable", nil, nil)
}

// locate finds out where a pane is, and tells the window if that is news. It returns at once.
func (s *Service) locate(p *page) {
	w := &p.where
	w.mu.Lock()
	defer w.mu.Unlock()
	w.again = true
	if w.busy {
		return
	}
	w.busy = true
	go func() {
		for {
			w.mu.Lock()
			if !w.again {
				w.busy = false
				w.mu.Unlock()
				return
			}
			w.again = false
			if w.crashed.Load() {
				// It is where it was, and asking a page that has crashed can take for ever.
				if now := w.last; !now.Crashed {
					now.Crashed, now.Loading = true, false
					now.Turn++
					w.last = now
					s.say(func() { s.tell.Went(now) })
				}
				w.mu.Unlock()
				continue
			}
			w.mu.Unlock()

			ctx, cancel := context.WithTimeout(context.Background(), describing)
			been, err := p.history(ctx)
			cancel()
			if err != nil {
				continue // The browser has gone, or something else has happened.
			}
			if w.crashed.Load() {
				continue // It has since.
			}
			now := Place{
				Pane: p.id, Address: been.at(been.Current), Back: been.at(been.Current-1) != "", Forward: been.at(been.Current+1) != "",
				Loading: w.loading.Load(),
			}
			w.mu.Lock()
			now.Turn = w.last.Turn
			news := now != w.last
			if news {
				now.Turn++
			}
			w.last = now
			w.mu.Unlock()
			if news {
				s.say(func() { s.tell.Went(now) })
				s.keep()
			}
		}
	}()
}

// OpenOutside opens a pane's page in the browser that someone uses every day, where they are signed in
// and have their own extensions.
func (s *Service) OpenOutside(id int) error {
	page, err := s.page(id)
	if err != nil {
		return err
	}
	at := web(page.where.address())
	if at == nil {
		return errNotWeb
	}
	s.say(func() { s.tell.Linked(at.String()) })
	return nil
}

// Go takes the panes "back" or "forward", or has them "reload", load everything "fresh", or
// "stop" loading. Those that are synced go together, and one that is on its own goes alone. Those
// that sleep stay where they are.
func (s *Service) Go(ctx context.Context, where string) error {
	pages := s.awake()
	s.sync.mu.Lock()
	apart, used := s.sync.apart, s.sync.leader
	s.sync.mu.Unlock()
	if where == "reload" || where == "fresh" {
		s.loadAgain()
		s.certificates.askAgain()
	}
	failures := make(chan error, len(pages))
	count := 0
	for id, page := range pages {
		if len(pages) > 1 && (apart[used] && id != used || !apart[used] && apart[id]) {
			continue
		}
		count++
		go func() { failures <- page.travel(ctx, where) }()
	}
	var failed error
	for range count {
		failed = errors.Join(failed, <-failures)
	}
	return failed
}

// Revive loads the page of one pane again, and leaves the others as they are. It is for one that has
// crashed.
func (s *Service) Revive(ctx context.Context, id int) error {
	page, err := s.page(id)
	if err != nil {
		return err
	}
	return page.travel(ctx, "reload")
}

// Turn opens the address of another tab, as Open does. There is nothing to go back to after that: where
// the panes have been belongs to the tab that was left.
func (s *Service) Turn(ctx context.Context, to string) (string, error) {
	s.mu.Lock()
	for _, pane := range s.panes {
		if page := s.pages[pane.ID]; page != nil && (pane.Own == "" || !pane.Stays) { // One that stays isn't taken along.
			page.where.turning.begin()
		}
	}
	s.mu.Unlock()
	return s.Open(ctx, to)
}

// turning is a pane on its way to the page of another tab. The browser names each load when it is asked for
// it and again when its page has come, and these may be heard in either order. One within the page that is
// there has no name.
type turning struct {
	mu     sync.Mutex
	on     bool
	wanted *string  // What it was asked for. Nil until the browser has said.
	came   []string // What has come since.
}

func (t *turning) begin() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.on, t.wanted, t.came = true, nil, nil
}

// asked notes what a load is called. It says whether its page has come already, and then that is the end.
func (t *turning) asked(load string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.wanted = &load
	return t.there()
}

// arrived notes that the page of a load has come, and says whether it is the one that was asked for.
func (t *turning) arrived(load string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.on {
		t.came = append(t.came, load)
	}
	return t.there()
}

func (t *turning) there() bool {
	if !t.on || t.wanted == nil || !slices.Contains(t.came, *t.wanted) {
		return false
	}
	t.on, t.came = false, nil
	return true
}

// forgetWay drops where a pane has been, once the page of another tab has come. Before it has, the browser
// would keep the page that is still there. It returns at once.
func (s *Service) forgetWay(p *page) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), describing)
		defer cancel()
		if p.Call(ctx, "Page.resetNavigationHistory", nil, nil) == nil {
			s.locate(p)
		}
	}()
}

func (p *page) travel(ctx context.Context, where string) error {
	step := 0
	switch where {
	case "back":
		step = -1
	case "forward":
		step = 1
	case "reload":
		return p.reload(ctx, false)
	case "fresh":
		return p.reload(ctx, true)
	case "stop":
		return p.Call(ctx, "Page.stopLoading", nil, nil)
	default:
		return fmt.Errorf("a pane can't go %q", where)
	}
	been, err := p.history(ctx)
	if err != nil || been.at(been.Current+step) == "" {
		return err
	}
	p.hearOut(ctx)
	return p.Call(ctx, "Page.navigateToHistoryEntry", map[string]any{"entryId": been.Entries[been.Current+step].ID}, nil)
}

// failure says why a page didn't open, given the browser's name for it.
func failure(problem, address string) error {
	host := address
	if parsed, err := url.Parse(address); err == nil {
		host = parsed.Host
	}
	switch name := strings.TrimPrefix(problem, "net::"); {
	case name == "ERR_CONNECTION_REFUSED":
		return fmt.Errorf("nothing answers at %s. Is its server running", host)
	case name == "ERR_NAME_NOT_RESOLVED":
		return fmt.Errorf("there is no site called %s", host)
	case name == "ERR_INTERNET_DISCONNECTED":
		return errors.New("this computer isn't connected to the internet")
	case name == "ERR_CONNECTION_TIMED_OUT" || name == "ERR_TIMED_OUT":
		return fmt.Errorf("%s took too long to answer", host)
	case name == "ERR_SSL_PROTOCOL_ERROR":
		return fmt.Errorf("%s doesn't answer over https. Try http://%s", host, host)
	case strings.HasPrefix(name, "ERR_CERT_"):
		return fmt.Errorf("the certificate of %s isn't one that this computer trusts (%s)", host, name)
	}
	return fmt.Errorf("the page didn't open (%s)", problem)
}
