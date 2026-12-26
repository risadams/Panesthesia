package panes

import (
	"context"
	"sync"
)

// Checked is what a look at a pane's page found.
type Checked struct {
	Pane     int       `json:"pane"`
	Problem  string    `json:"problem"`  // Why it couldn't be looked at, if it couldn't, as a Shape has it.
	Findings []Finding `json:"findings"` // In the order of the page, but for faint text, which comes last.
	Headings []Heading `json:"headings"`
	Unsure   int       `json:"unsure"` // How many texts have something behind them that can't be measured.
	Apart    int       `json:"apart"`  // How many frames from other sites weren't looked at.
	Left     int       `json:"left"`   // How much there was no room for.
}

// Finding is one thing that is wrong with a page, or may be.
type Finding struct {
	// "faint", with how much it stands out and how much it should. "small", with its width and height.
	// "wide", with its width and the room there is. "heading", with its level and that of the one before.
	// "order", with its place in the order of Tab. "main", with how many main parts there are. "role",
	// "aria", "unfit", "needs" and "lost" are about roles, ARIA and ids. "empty", "picture", "field",
	// "nameless" and "lang".
	Kind  string  `json:"kind"`
	Layer int     `json:"layer"` // Its number in the tree of elements.
	Name  string  `json:"name"`  // As an Element's.
	Text  string  `json:"text"`
	A     float64 `json:"a"`
	B     float64 `json:"b"`
	Bad   bool    `json:"bad"` // Whether it is wrong, and not only worth a look.
	// The nearest colour that would pass for "faint", if there is one. The role there is none of, or the
	// attribute, and then the role or the id that it is about.
	What string `json:"what,omitempty"`
}

// Heading is one of a page's headings.
type Heading struct {
	Layer int    `json:"layer"`
	Level int    `json:"level"`
	Text  string `json:"text"`
	Skips bool   `json:"skips"` // Whether it is more than one level below the one before.
}

// Strictly has text need the stricter contrast, which is 7:1, or 4.5:1 if it is large (WCAG 1.4.6).
func (s *Service) Strictly(on bool) error {
	if s.strict.Swap(on) == on {
		return nil
	}
	for _, page := range s.awake() {
		s.remark(page, false)
	}
	return nil
}

// Check looks at the page of every pane that is awake. Grown says when to look again.
func (s *Service) Check(ctx context.Context) []Checked {
	ctx, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	awake := s.awake()
	all := map[int]Checked{}
	var mu sync.Mutex
	var each sync.WaitGroup
	for id, page := range awake {
		each.Go(func() {
			page.mu.Lock()
			touch := page.pane.Touch
			page.mu.Unlock()
			checked := Checked{Findings: []Finding{}, Headings: []Heading{}}
			if err := page.inWorld(ctx, "check", &checked, touch, s.strict.Load()); err != nil {
				checked.Problem = trouble(err)
			}
			checked.Pane = id
			mu.Lock()
			defer mu.Unlock()
			all[id] = checked
		})
	}
	each.Wait()
	found := []Checked{}
	for _, id := range s.ids() {
		if checked, there := all[id]; there {
			found = append(found, checked)
		}
	}
	return found
}
