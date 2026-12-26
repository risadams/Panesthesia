package panes

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

// LeftNote is what was written about an element of a page, by the user and by an agent that answered.
// Nothing of it is put into the page.
type LeftNote struct {
	ID    int       `json:"id"`
	Site  string    `json:"site"`
	Path  string    `json:"path"`  // Of the page, on its site.
	Name  string    `json:"name"`  // The element's, as an Element's.
	In    []string  `json:"in"`    // What it is in, from the outside.
	Words string    `json:"words"` // The element's own, as they were.
	Said  []Remark  `json:"said"`  // Oldest first.
	Done  bool      `json:"done"`  // Whether an agent says that it is.
	At    time.Time `json:"at"`
}

// Remark is one thing that was said in a note.
type Remark struct {
	By   string `json:"by"` // What the agent is called. Empty is the user.
	Text string `json:"text"`
}

const (
	mostNotes   = 500
	mostRemarks = 100  // In one note.
	longestNote = 5000 // In letters.
)

var (
	errNoNote    = errors.New("there is no such note. It may have been removed")
	errEmptyNote = errors.New("write something first")
	errLongNote  = errors.New("a note can have up to 5000 letters")
	errFullNotes = errors.New("there are 500 notes already. Remove some first")
	errFullNote  = errors.New("that note has 100 answers already. Leave another")
	errNoteAway  = errors.New("the page that the note is about isn't open in this pane")
)

type leftNotes struct {
	path string

	mu   sync.Mutex // Held while the file is written.
	last int
	all  []keptNote
}

// keptNote is a note as it is kept, with how page.js finds its element.
type keptNote struct {
	LeftNote
	Wanted json.RawMessage `json:"wanted"`
}

func (n *leftNotes) read() {
	written, err := os.ReadFile(n.path)
	var all []keptNote
	if err != nil || json.Unmarshal(written, &all) != nil {
		return
	}
	for _, one := range all {
		if one.ID <= n.last || one.Site == "" || len(one.Said) == 0 || len(one.Wanted) == 0 {
			continue
		}
		n.last = one.ID
		n.all = append(n.all, one)
	}
}

// noting changes the notes, keeps them, and tells the window. If they can't be kept, nothing changes.
func (s *Service) noting(how func(all []keptNote) ([]keptNote, error)) error {
	n := &s.leftNotes
	n.mu.Lock()
	defer n.mu.Unlock()
	copied := slices.Clone(n.all)
	for i := range copied {
		copied[i].Said = slices.Clone(copied[i].Said)
	}
	all, err := how(copied)
	if err != nil {
		return err
	}
	if err := writeWhole(n.path, all); err != nil {
		log.Print("keeping the notes failed")
		return errors.New("the note couldn't be kept on this computer")
	}
	n.all = all
	now := n.list()
	s.say(func() { s.tell.Noted(now) })
	return nil
}

// list returns the notes as others see them. mu is held.
func (n *leftNotes) list() []LeftNote {
	all := []LeftNote{}
	for _, one := range n.all {
		all = append(all, one.LeftNote)
	}
	return all
}

// Notes returns every note, oldest first.
func (s *Service) Notes() []LeftNote {
	s.leftNotes.mu.Lock()
	defer s.leftNotes.mu.Unlock()
	return s.leftNotes.list()
}

func noteText(text string) (string, error) {
	text = strings.TrimSpace(text)
	switch {
	case text == "":
		return "", errEmptyNote
	case len([]rune(text)) > longestNote:
		return "", errLongNote
	}
	return text, nil
}

// pickedOne is what page.js says of what is picked.
type pickedOne struct {
	Problem string          `json:"problem"`
	Name    string          `json:"name"`
	In      []string        `json:"path"`
	Words   string          `json:"words"`
	Page    string          `json:"page"`
	Wanted  json.RawMessage `json:"wanted"`
}

func (p *page) thePicked(ctx context.Context) (pickedOne, error) {
	var got pickedOne
	if err := p.inWorld(ctx, "pickedNow", &got); err != nil {
		return got, err
	}
	if got.Problem != "" {
		return got, errUnpicked
	}
	return got, nil
}

// LeaveNote leaves a note on what is picked in a pane.
func (s *Service) LeaveNote(ctx context.Context, id int, text string) error {
	text, err := noteText(text)
	if err != nil {
		return err
	}
	page, err := s.page(id)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, describing)
	defer cancel()
	got, err := page.thePicked(ctx)
	if err != nil {
		return err
	}
	site, err := page.site(ctx)
	if err != nil {
		return errNoPage
	}
	return s.noting(func(all []keptNote) ([]keptNote, error) {
		if len(all) >= mostNotes {
			return nil, errFullNotes
		}
		s.leftNotes.last++
		return append(all, keptNote{LeftNote{
			ID: s.leftNotes.last, Site: site, Path: got.Page, Name: got.Name, In: got.In, Words: got.Words, Said: []Remark{{Text: text}}, At: time.Now(),
		}, got.Wanted}), nil
	})
}

// addRemark adds to a note. What the user adds says that it isn't done after all.
func (s *Service) addRemark(id int, by, text string, done bool) error {
	text, err := noteText(text)
	if err != nil {
		return err
	}
	return s.noting(func(all []keptNote) ([]keptNote, error) {
		at := slices.IndexFunc(all, func(one keptNote) bool { return one.ID == id })
		switch {
		case at < 0:
			return nil, errNoNote
		case len(all[at].Said) >= mostRemarks:
			return nil, errFullNote
		}
		all[at].Said = append(all[at].Said, Remark{by, text})
		all[at].Done = done
		return all, nil
	})
}

// AddToNote adds something of the user's to a note.
func (s *Service) AddToNote(id int, text string) error { return s.addRemark(id, "", text, false) }

// AnswerNote adds an agent's answer to a note, and whether what it asks for is done.
//
//wails:ignore
func (s *Service) AnswerNote(id int, by, text string, done bool) error {
	if by == "" {
		by = "An agent" // Never the user.
	}
	return s.addRemark(id, by, text, done)
}

// RemoveNote removes a note.
func (s *Service) RemoveNote(id int) error {
	return s.noting(func(all []keptNote) ([]keptNote, error) {
		at := slices.IndexFunc(all, func(one keptNote) bool { return one.ID == id })
		if at < 0 {
			return nil, errNoNote
		}
		return slices.Delete(all, at, at+1), nil
	})
}

// PickNoted picks the element that a note is about, in a pane that has its page open and then in the
// others, as Point does.
func (s *Service) PickNoted(ctx context.Context, id, note int) (Element, error) {
	leader, err := s.page(id)
	if err != nil {
		return Element{}, err
	}
	s.leftNotes.mu.Lock()
	at := slices.IndexFunc(s.leftNotes.all, func(one keptNote) bool { return one.ID == note })
	var one keptNote
	if at >= 0 {
		one = s.leftNotes.all[at]
	}
	s.leftNotes.mu.Unlock()
	if at < 0 {
		return Element{}, errNoNote
	}
	if web(leader.where.address()) == nil {
		return Element{}, errNoteAway
	}
	found, err := s.point(ctx, leader, true, "pointNoted", one.Site, one.Path, one.Wanted)
	if err == nil && len(found.Shapes) == 1 && found.Shapes[0].Problem == "away" {
		return Element{}, errNoteAway
	}
	return found, err
}

// PickedIn is what is picked, in one pane.
type PickedIn struct {
	Shape Shape
	Rules []Ruled // Those that have a say in it, the one that wins first.
}

// Picked returns the element that is picked, if one is, and what it is in some of the panes.
//
//wails:ignore
func (s *Service) Picked(ctx context.Context, ids []int) (element Element, words string, in []PickedIn, err error) {
	wanted, _ := s.picking()
	if wanted == nil {
		return element, "", nil, errors.New("nothing is picked. The user picks something with the inspector, under Build")
	}
	for _, id := range ids {
		page, err := s.page(id)
		if err != nil {
			continue // It was removed meanwhile.
		}
		one := PickedIn{Shape: page.shape(ctx, wanted, true, false)}
		if one.Shape.Problem == "" || one.Shape.Problem == "hidden" {
			if got, err := page.thePicked(ctx); err == nil && element.Name == "" {
				element.Name, element.Path, words = got.Name, got.In, got.Words
			}
			one.Rules, _ = s.Rules(ctx, id) // Without them, the rest is still worth telling.
		}
		in = append(in, one)
	}
	if ctx.Err() != nil {
		return element, "", nil, ctx.Err()
	}
	if element.Name == "" {
		return element, "", nil, errors.New("what was picked isn't on the page any more")
	}
	return element, words, in, nil
}
