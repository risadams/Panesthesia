package panes

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sync"
	"time"
)

// Filled is what came of filling a form in.
type Filled struct {
	Fields  int      `json:"fields"`  // How many it has, in the pane that shows the most of them.
	Files   int      `json:"files"`   // How many want a file, which are left as they are.
	Panes   int      `json:"panes"`   // In how many panes it was.
	Refused []string `json:"refused"` // What the fields are called that still aren't right. These are the page's words.
}

// filling is how long a pane is given for it. A long form is drawn anew a few times.
const filling = 10 * time.Second

var (
	fillings  = []string{"right", "awkward", "wrong", "empty"}
	errNoForm = errors.New("there is no form on this page to fill in")
)

// Fill puts test data in the form that has focus in a pane, or in the largest one, and in the same form
// of the panes that follow. What it puts there is "right", "awkward", which is right but long and odd, or
// "wrong", and "empty" takes it all out. It presses nothing that sends the form.
func (s *Service) Fill(ctx context.Context, id int, kind string) (Filled, error) {
	filled := Filled{Refused: []string{}}
	if !slices.Contains(fillings, kind) {
		return filled, errors.New("there is no such way to fill a form in")
	}
	first, err := s.page(id)
	if err != nil {
		return filled, err
	}
	ctx, cancel := context.WithTimeout(ctx, filling)
	defer cancel()
	followed := s.sync.lead(id)
	var described struct {
		Form    json.RawMessage `json:"form"`
		Problem string          `json:"problem"`
	}
	if err := first.inWorld(ctx, "describeForm", &described); err != nil {
		return filled, err
	}
	if described.Problem != "" {
		return filled, errNoForm
	}
	day := time.Now().AddDate(0, 0, 7).Format(time.DateOnly)

	var mu sync.Mutex
	var failed error
	fill := func(page *page) {
		var got struct {
			Filled
			Problem string `json:"problem"`
		}
		page.settler.touch()
		err := page.inWorld(ctx, "fill", &got, described.Form, kind, day, page == first)
		page.settler.touch()
		if page != first {
			switch {
			case errors.Is(err, errStopped):
				got.Problem = "asking"
			case err != nil && !errors.Is(err, errCrashed): // Its Place says that.
				got.Problem = "missing"
			}
			s.note(page.id, got.Problem)
		}
		mu.Lock()
		defer mu.Unlock()
		if page == first {
			failed = err
			if err == nil && got.Problem != "" {
				failed = errNoForm
			}
		}
		if err != nil || got.Problem != "" {
			return
		}
		filled.Panes++
		filled.Fields, filled.Files = max(filled.Fields, got.Fields), max(filled.Files, got.Files)
		for _, name := range got.Refused {
			if !slices.Contains(filled.Refused, name) {
				filled.Refused = append(filled.Refused, name)
			}
		}
	}
	var all sync.WaitGroup
	for other, page := range s.awake() {
		if other == id || followed && s.sync.synced(other) {
			all.Go(func() { fill(page) })
		}
	}
	all.Wait()
	return filled, failed
}
