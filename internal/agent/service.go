// Package agent lets a coding agent that the user already runs work in the panes. It connects
// from outside, over MCP, and only while the user has turned that on (ADR 0005).
package agent

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/risadams/panesthesia/internal/panes"
)

// State is all that the window shows of the agent.
type State struct {
	On bool `json:"on"`
	// What connects Claude Code. It holds a token, which is good until the agent is stopped.
	Command string `json:"command"`
	Address string `json:"address"` // For any other agent, with
	Token   string `json:"token"`   // this as a bearer token.
	Agent   string `json:"agent"`   // What the agent says it is called. Empty until one has connected.
	Wants   *Want  `json:"wants"`   // What it asks leave for, if anything.
	Sites   []Site `json:"sites"`   // Where it may do what, by name.
	Did     []Did  `json:"did"`     // Oldest first.
}

// Site is a site that the agent may look at.
type Site struct {
	Site string `json:"site"`
	Acts bool   `json:"acts"` // Whether it may press and type there as well.
}

// Want is a site that the agent asks leave to open, or to press and type in.
type Want struct {
	ID      int    `json:"id"`
	Site    string `json:"site"`
	Address string `json:"address"`
	Acts    bool   `json:"acts"`
}

// Did is something that the agent did.
type Did struct {
	ID   int    `json:"id"`
	At   int64  `json:"at"` // In milliseconds since 1970, as the window counts.
	What string `json:"what"`
	// "doing", "done" or "failed". A change is "tried", and then "kept" or "undone".
	State   string `json:"state"`
	Problem string `json:"problem"` // Why it failed.
	Why     string `json:"why"`     // What the agent says a change is for.
	CSS     string `json:"css"`     // The change itself.
	style   int    // The panes' number for it. Zero if it isn't CSS.
	pane    int    // The pane whose settings it changed, if it isn't.
	turned  []turned
	going   bool // It is being undone.
}

// The window keeps this much of what was done. Changes that can still be undone are always kept.
const most = 200

// leave is what the agent may do on a site.
type leave int

const (
	none leave = iota // It was taken back.
	look
	acts
)

// Service is the agent as the window uses it.
type Service struct {
	panes *panes.Service
	news  chan struct{} // Holds something while there is a change to tell the window of.

	mu      sync.Mutex
	state   State
	last    int
	server  *server          // Nil while it is off.
	allowed map[string]leave // By site. One that isn't in it was never spoken of.
	acted   bool             // Whether it has pressed or typed anything.
	added   map[int]bool     // The panes that it added.
	answer  chan bool        // Where the answer to state.Wants goes.
	asking  sync.Mutex       // Held while it asks, so that it asks one thing at a time.
}

// NewService returns the agent, turned off. It calls tell whenever anything about it changes.
func NewService(panes *panes.Service, tell func(State)) *Service {
	s := &Service{panes: panes, state: State{Did: []Did{}, Sites: []Site{}}, news: make(chan struct{}, 1)}
	// The window is told from here, so that nothing waits for it with the lock held.
	go func() {
		for range s.news {
			tell(s.State())
		}
	}()
	return s
}

// State returns how it is now.
func (s *Service) State() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	state := s.state
	state.Did = slices.Clone(state.Did)
	state.Sites = []Site{}
	for site, may := range s.allowed {
		if may > none {
			state.Sites = append(state.Sites, Site{site, may == acts})
		}
	}
	slices.SortFunc(state.Sites, func(one, other Site) int { return strings.Compare(one.Site, other.Site) })
	if state.Wants != nil {
		want := *state.Wants
		state.Wants = &want
	}
	return state
}

// change changes the state, and tells the window.
func (s *Service) change(how func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	how()
	s.changed()
}

// changed has the window told how things are, soon. It is told once of several changes in a row.
func (s *Service) changed() {
	select {
	case s.news <- struct{}{}:
	default:
	}
}

// TurnOn lets an agent connect.
func (s *Service) TurnOn() error {
	s.mu.Lock()
	on := s.server != nil
	s.mu.Unlock()
	if on {
		return nil
	}
	server, err := s.serve()
	if err != nil {
		return err
	}
	s.change(func() {
		s.server, s.allowed, s.acted, s.added = server, map[string]leave{}, false, map[int]bool{}
		s.state.On, s.state.Agent = true, ""
		s.state.Address, s.state.Token = server.address, server.token
		s.state.Command = fmt.Sprintf(`claude mcp add --transport http panesthesia %s --header "Authorization: Bearer %s"`, server.address, server.token)
	})
	return nil
}

// Stop ends the connection at once, with anything that is still going on. What the agent changed
// stays until it is undone.
func (s *Service) Stop() {
	s.mu.Lock()
	server := s.server
	s.server = nil
	s.mu.Unlock()
	if server == nil {
		return
	}
	server.close()
	s.change(func() {
		s.state.On, s.state.Agent, s.state.Wants, s.allowed = false, "", nil, nil
		s.state.Command, s.state.Address, s.state.Token = "", "", ""
	})
}

// ServiceShutdown stops it when the app quits.
func (s *Service) ServiceShutdown() error {
	s.Stop()
	return nil
}

// Allow answers what the agent asks leave for. A site is allowed until the agent is stopped.
func (s *Service) Allow(want int, allowed bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state.Wants == nil || s.state.Wants.ID != want {
		return
	}
	s.answer <- allowed // There is room for one, and only one is ever given.
	s.state.Wants = nil
	s.changed()
}

// TakeBack has the agent ask again before it does anything on a site, or reads it.
func (s *Service) TakeBack(site string) {
	s.change(func() {
		if _, known := s.allowed[site]; known {
			s.allowed[site] = none
		}
	})
}

// Keep says that a change is wanted. It stays in the panes either way, and the agent is told.
func (s *Service) Keep(id int) {
	s.change(func() {
		if did := s.did(id); did != nil && did.State == "tried" && !did.going {
			did.State = "kept"
		}
	})
}

var errNoChange = errors.New("there is no such change, or it was kept or undone already")

// Undo takes a change out of the panes.
func (s *Service) Undo(ctx context.Context, id int) error {
	return s.undo(ctx, id, "tried", "kept")
}

func (s *Service) undo(ctx context.Context, id int, from ...string) error {
	var change *Did
	s.change(func() {
		if did := s.did(id); did != nil && !did.going && slices.Contains(from, did.State) {
			did.going = true
			copied := *did
			change = &copied
		}
	})
	if change == nil {
		return errNoChange
	}
	if change.pane != 0 {
		err := s.unset(ctx, id, change.pane, change.turned)
		s.end(id, func(did *Did) {
			did.going = false
			if err == nil {
				did.State = "undone"
			}
		})
		return err
	}
	// It is out of the pages before anyone is told that it is.
	err := s.panes.Undress(ctx, change.style)
	s.end(id, func(did *Did) { did.State = "undone" })
	return err
}

func (s *Service) did(id int) *Did {
	at := slices.IndexFunc(s.state.Did, func(did Did) bool { return did.ID == id })
	if at < 0 {
		return nil
	}
	return &s.state.Did[at]
}

// begin puts something in the log, and returns its number.
func (s *Service) begin(what string) int {
	id := 0
	s.change(func() {
		s.last++
		id = s.last
		s.state.Did = append(s.state.Did, Did{ID: id, At: time.Now().UnixMilli(), What: what, State: "doing"})
		for i := 0; len(s.state.Did) > most && i < len(s.state.Did); {
			if state := s.state.Did[i].State; state == "tried" || state == "kept" {
				i++
				continue
			}
			s.state.Did = slices.Delete(s.state.Did, i, i+1)
		}
	})
	return id
}

// end says how something in the log ended.
func (s *Service) end(id int, how func(*Did)) {
	s.change(func() {
		if did := s.did(id); did != nil {
			how(did)
		}
	})
}

// How long the agent waits for leave before it is told that nobody answered.
const patience = 2 * time.Minute

var (
	errRefused = errors.New("the user didn't allow that site")
	errNobody  = errors.New("nobody answered. The user has to allow that site in Panesthesia first")
	errStopped = errors.New("the user stopped the agent")
)

// may says whether the agent has leave for something on a site. It may look at one that a pane is on
// already, until it has pressed or typed something. From then on a page may be where it is because of
// the agent, and not because the user went there.
func (s *Service) may(site string, wanted leave) bool {
	_, places := s.panes.Each()
	s.mu.Lock()
	defer s.mu.Unlock()
	if has, known := s.allowed[site]; known {
		return has >= wanted
	}
	if wanted > look || s.acted {
		return false
	}
	for _, place := range places {
		if panes.Site(place.Address) == site {
			return true
		}
	}
	return false
}

// remember notes that the agent is about to press or type something. Where the panes are by now is where
// the user has them.
func (s *Service) remember() {
	_, places := s.panes.Each()
	s.change(func() {
		if s.acted || s.allowed == nil {
			return
		}
		s.acted = true
		for _, place := range places {
			site := panes.Site(place.Address)
			if _, known := s.allowed[site]; !known && site != "" {
				s.allowed[site] = look
			}
		}
	})
}

// leaveFor returns once the agent may look at the pages of some panes, or press and type in them.
func (s *Service) leaveFor(ctx context.Context, picked []panes.Pane, act bool) error {
	wanted := look
	if act {
		wanted = acts
	}
	_, places := s.panes.Each()
	for _, pane := range picked {
		if address := places[pane.ID].Address; panes.Site(address) != "" {
			if err := s.leave(ctx, address, wanted); err != nil {
				return err
			}
		}
	}
	return nil
}

var errElsewhere = errors.New("a page went to another site meanwhile, which the user hasn't allowed. Try again to ask")

// still says that some panes are where the agent has leave for something, now that it is about to do it
// or has just done it.
func (s *Service) still(picked []panes.Pane, wanted leave) error {
	_, places := s.panes.Each()
	for _, pane := range picked {
		if site := panes.Site(places[pane.ID].Address); site != "" && !s.may(site, wanted) {
			return errElsewhere
		}
	}
	return nil
}

// leave returns once the agent has leave for something on the site of an address, and asks the user if
// it hasn't.
func (s *Service) leave(ctx context.Context, address string, wanted leave) error {
	site := panes.Site(address)
	if s.may(site, wanted) {
		return nil
	}
	s.asking.Lock()
	defer s.asking.Unlock()
	if s.may(site, wanted) { // It was allowed while this waited its turn.
		return nil
	}
	answer := make(chan bool, 1)
	want := 0
	s.change(func() {
		if ctx.Err() != nil {
			return // Stopped, and what is asked now would stay on screen.
		}
		s.last++
		want = s.last
		s.answer = answer
		s.state.Wants = &Want{ID: want, Site: spelled(tidy(site, 200)), Address: tidy(address, 500), Acts: wanted == acts}
	})
	defer s.change(func() {
		if s.state.Wants != nil && s.state.Wants.ID == want {
			s.state.Wants = nil
		}
	})
	timeout := time.NewTimer(patience)
	defer timeout.Stop()
	select {
	case <-ctx.Done():
		return context.Cause(ctx)
	case <-timeout.C:
		return errNobody
	case yes := <-answer:
		if !yes {
			return errRefused
		}
	}
	s.change(func() {
		if s.allowed != nil { // It is while the agent is stopped.
			s.allowed[site] = max(s.allowed[site], wanted)
		}
	})
	return nil
}

// spelled spells out a site whose name has letters beyond a to z. Some look exactly like those, and
// make one site's name pass for another's.
func spelled(site string) string {
	ascii := strings.Trim(strconv.QuoteToASCII(site), `"`)
	if ascii == site {
		return site
	}
	return site + ", which is spelled " + ascii + ","
}

// tidy makes one line of text from outside that the window can show. Characters that don't show,
// or that turn the text around them, could make it look like something else.
func tidy(text string, longest int) string {
	text = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case !unicode.IsPrint(r):
			return -1
		}
		return r
	}, text)
	text = strings.Join(strings.Fields(text), " ")
	if letters := []rune(text); len(letters) > longest {
		text = string(letters[:longest]) + "…"
	}
	return text
}
