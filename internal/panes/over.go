package panes

import "context"

// Plate is a sheet of a page: an element that is drawn as one with all that is in it, which CSS calls a
// stacking context.
type Plate struct {
	Layer int    `json:"layer"` // Its number in the tree of elements.
	Name  string `json:"name"`  // As an Element's.
	Text  string `json:"text"`
	// The CSS that makes it a sheet, "page" for a page as a whole, or "top" for what is opened over all
	// of it. Empty if it isn't one, and only comes later or is placed.
	Why string `json:"why"`
	Z   string `json:"z"`   // Its z-index, if it has one.
	Box Box    `json:"box"` // What there is room to see of it, in the pane's pixels.
}

// Stacked is what a pane's page is made of, from the lowest sheet to the highest.
type Stacked struct {
	Problem string  `json:"problem"` // Why it couldn't be looked at, if it couldn't, as a Shape has it.
	Plates  []Sheet `json:"plates"`
	Left    int     `json:"left"` // How many there was no room for, all of them lower.
}

// Sheet is a plate with what is drawn in it.
type Sheet struct {
	Plate
	Within int   `json:"within"` // The number of the sheet it is on, or its own.
	Parts  []Box `json:"parts"`  // Where it draws anything itself.
}

// Covered is what lies over the element that is picked, in a pane.
type Covered struct {
	Problem string  `json:"problem"` // As a Shape has it.
	Sheets  []Plate `json:"sheets"`  // Those it is on, from the lowest.
	Own     bool    `json:"own"`     // Whether the last of those is the element itself.
	Over    []Cover `json:"over"`    // The highest first.
	Left    int     `json:"left"`
}

// Cover is something that lies over another.
type Cover struct {
	Plate
	Share float64 `json:"share"` // How much of the other is under it, from 0 to 1.
	Clear bool    `json:"clear"` // Whether it only takes presses, and nothing is to be seen of it.
}

const mostPlates = 80

// Stack returns the sheets of a pane's page that are in sight. Grown says when to ask again.
func (s *Service) Stack(ctx context.Context, id int) (Stacked, error) {
	found := Stacked{}
	err := s.lookInto(ctx, id, &found, &found.Problem, "stack", mostPlates)
	if found.Plates == nil {
		found.Plates = []Sheet{}
	}
	return found, err
}

// Over returns which sheet the element that is picked is on, and what lies over it, in a pane.
func (s *Service) Over(ctx context.Context, id int) (Covered, error) {
	found := Covered{}
	err := s.lookInto(ctx, id, &found, &found.Problem, "overPicked")
	if found.Sheets == nil {
		found.Sheets = []Plate{}
	}
	if found.Over == nil {
		found.Over = []Cover{}
	}
	return found, err
}

// lookInto has a function of page.js say something of a pane's page. Why it couldn't is put into problem.
func (s *Service) lookInto(ctx context.Context, id int, found any, problem *string, function string, given ...any) error {
	page, err := s.page(id)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	if err := page.inWorld(ctx, function, found, given...); err != nil {
		*problem = trouble(err)
	}
	return nil
}
