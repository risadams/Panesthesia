package panes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/risadams/panesthesia/internal/chromium"
)

// Line is something that the pages said in the console, or that went wrong in them. All of it is
// the pages' words. It is only kept until they load again, and is never written anywhere.
type Line struct {
	ID int `json:"id"`
	// "error", "warning" or "log", or "run" for script that was run in the pages and "answer" for
	// what that came to.
	Kind    string `json:"kind"`
	Text    string `json:"text"`
	Where   string `json:"where"`   // The file and the line, such as "shop.js:14", if it is known.
	Address string `json:"address"` // The same in full.
	Said    []Said `json:"said"`    // By whom. The same words from several panes are one line.
}

// Said is how often a pane said a line.
type Said struct {
	Pane  int `json:"pane"`
	Times int `json:"times"`
}

// Errors is how many lines of the console are errors, and how many of those each pane said. A pane
// that said none isn't in it.
type Errors struct {
	Lines int         `json:"lines"`
	Panes map[int]int `json:"panes"`
}

// console is what the pages of every pane have said since they loaded.
type console struct {
	mu     sync.Mutex
	last   int
	runs   int
	lines  []spoken
	latest map[int]int // The line that each pane said last.
	due    bool        // Whether the window is about to be told.
}

// spoken is a line, and which run of a script it belongs to, if any.
type spoken struct {
	Line
	run int
}

const (
	mostLines  = 500
	mostSaid   = 4000                   // Characters in one line.
	chatty     = 150 * time.Millisecond // How often the window is told, at most.
	runningFor = 10 * time.Second       // How long a script may take.
)

// add puts what a pane said on a line. If another pane said the same and this one hasn't yet, it
// is that line, so that a page that says one thing twice has two lines in every pane.
func (c *console) add(pane, run int, line Line) {
	if text := []rune(line.Text); len(text) > mostSaid {
		line.Text = string(text[:mostSaid]) + "…"
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	same := func(other spoken) bool {
		return other.run == run && other.Kind == line.Kind && other.Text == line.Text && other.Address == line.Address
	}
	by := func(other spoken) int {
		return slices.IndexFunc(other.Said, func(said Said) bool { return said.Pane == pane })
	}
	at := slices.IndexFunc(c.lines, func(other spoken) bool { return other.ID == c.latest[pane] && same(other) })
	if at < 0 {
		at = slices.IndexFunc(c.lines, func(other spoken) bool { return same(other) && by(other) < 0 })
	}
	if at < 0 {
		c.last++
		line.ID = c.last
		c.lines = append(c.lines, spoken{line, run})
		if len(c.lines) > mostLines {
			c.lines = slices.Delete(c.lines, 0, 1)
		}
		at = len(c.lines) - 1
	}
	if c.latest == nil {
		c.latest = map[int]int{}
	}
	c.latest[pane] = c.lines[at].ID
	if i := by(c.lines[at]); i >= 0 {
		c.lines[at].Said[i].Times++
	} else {
		c.lines[at].Said = append(c.lines[at].Said, Said{pane, 1})
	}
}

// forget takes away what a pane said, and the lines that nobody else did.
func (c *console) forget(pane int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.latest, pane)
	for i := range c.lines {
		c.lines[i].Said = slices.DeleteFunc(c.lines[i].Said, func(said Said) bool { return said.Pane == pane })
	}
	c.lines = slices.DeleteFunc(c.lines, func(line spoken) bool { return len(line.Said) == 0 })
}

func (c *console) clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lines, c.latest = nil, nil
}

// Console returns what the pages have said, oldest first.
func (s *Service) Console() []Line {
	s.console.mu.Lock()
	defer s.console.mu.Unlock()
	all := []Line{}
	for _, line := range s.console.lines {
		line.Said = slices.Clone(line.Said)
		all = append(all, line.Line)
	}
	return all
}

// ClearConsole forgets it.
func (s *Service) ClearConsole() {
	s.console.clear()
	s.logged()
}

// logged tells the window that the console has changed. A page can say thousands of things a
// second, so it is told once for many.
func (s *Service) logged() {
	c := &s.console
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.due {
		return
	}
	c.due = true
	time.AfterFunc(chatty, func() {
		c.mu.Lock()
		c.due = false
		errs := Errors{Panes: map[int]int{}}
		for _, line := range c.lines {
			if line.Kind == "error" {
				errs.Lines++
				for _, said := range line.Said {
					errs.Panes[said.Pane]++
				}
			}
		}
		c.mu.Unlock()
		s.say(func() { s.tell.Logged(errs) })
	})
}

// spot is where in a script something happened. The browser counts lines from zero, and a file that
// wasn't found has none.
type spot struct {
	URL  string `json:"url"`
	Line *int   `json:"lineNumber"`
}

type stack struct {
	Frames []spot `json:"callFrames"`
}

func (at spot) place() (where, address string) {
	if at.URL == "" {
		return "", ""
	}
	line := ""
	if at.Line != nil {
		line = ":" + strconv.Itoa(*at.Line+1)
	}
	return fileName(at.URL, "") + line, at.URL + line
}

// hear listens to what a page says, or a frame or a worker in it. Whoever calls it enables Runtime
// and Log after that.
func (s *Service) hear(p *page, of *chromium.Page) {
	add := func(kind, text string, at spot) {
		where, address := at.place()
		s.console.add(p.id, 0, Line{Kind: kind, Text: text, Where: where, Address: address})
		s.logged()
	}
	first := func(trace *stack) spot {
		if trace == nil || len(trace.Frames) == 0 {
			return spot{}
		}
		return trace.Frames[0]
	}
	of.On("Runtime.consoleAPICalled", func(params json.RawMessage) {
		var called struct {
			Kind  string   `json:"type"`
			Given []object `json:"args"`
			Trace *stack   `json:"stackTrace"`
		}
		if json.Unmarshal(params, &called) != nil {
			return
		}
		kind, text := "log", sentence(called.Given)
		switch called.Kind {
		case "error":
			kind = "error"
		case "assert":
			kind, text = "error", strings.TrimSpace("Assertion failed: "+text)
		case "warning":
			kind = "warning"
		case "endGroup":
			return
		case "clear":
			s.console.forget(p.id)
			s.logged()
			return
		}
		add(kind, text, first(called.Trace))
	})
	of.On("Runtime.exceptionThrown", func(params json.RawMessage) {
		var thrown struct {
			Details fault `json:"exceptionDetails"`
		}
		if json.Unmarshal(params, &thrown) != nil {
			return
		}
		at := first(thrown.Details.Trace)
		if at.URL == "" {
			at = thrown.Details.spot
		}
		add("error", thrown.Details.words(), at)
	})
	// What the browser says itself, such as that a file wasn't found.
	of.On("Log.entryAdded", func(params json.RawMessage) {
		var added struct {
			Entry struct {
				spot
				Level string `json:"level"`
				Text  string `json:"text"`
				Trace *stack `json:"stackTrace"`
			} `json:"entry"`
		}
		if json.Unmarshal(params, &added) != nil || added.Entry.Level == "verbose" || strings.Contains(added.Entry.Text, "ERR_BLOCKED_BY_CLIENT") { // The client is the app, which was told to (strain.go).
			return
		}
		kind := map[string]string{"error": "error", "warning": "warning"}[added.Entry.Level]
		if kind == "" {
			kind = "log"
		}
		at := added.Entry.spot
		if at.URL == "" {
			at = first(added.Entry.Trace)
		}
		add(kind, added.Entry.Text, at)
	})
}

// Run runs a line of script in the page of every pane that is awake, as the browser's own console
// does. What each comes to is in the console.
func (s *Service) Run(ctx context.Context, script string) error {
	if strings.TrimSpace(script) == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, runningFor)
	defer cancel()
	s.console.mu.Lock()
	s.console.runs++
	run := s.console.runs
	s.console.mu.Unlock()
	pages := s.awake()
	for id := range pages {
		s.console.add(id, run, Line{Kind: "run", Text: script})
	}
	s.logged()
	var all sync.WaitGroup
	for id, page := range pages {
		all.Go(func() {
			line := Line{Kind: "answer"}
			var err error
			if line.Text, err = page.run(ctx, script); err != nil {
				line.Kind, line.Text = "error", err.Error()
			}
			if _, err := s.page(id); err == nil { // It may have been removed meanwhile.
				s.console.add(id, run, line)
				s.logged()
			}
		})
	}
	all.Wait()
	return nil
}

func (p *page) run(ctx context.Context, script string) (string, error) {
	if p.where.crashed.Load() {
		return "", errCrashed
	}
	if p.stopped.Load() {
		return "", errStopped
	}
	var answer struct {
		Result object `json:"result"`
		Fault  *fault `json:"exceptionDetails"`
	}
	err := p.Call(ctx, "Runtime.evaluate", map[string]any{
		"expression": script, "objectGroup": "run", "generatePreview": true, "includeCommandLineAPI": true,
		"userGesture": true, "awaitPromise": true, "replMode": true, "timeout": runningFor.Milliseconds(),
	}, &answer)
	var refusal *chromium.Error
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "", fmt.Errorf("it took longer than %d seconds", int(runningFor.Seconds()))
	case errors.As(err, &refusal): // Such as when the script took the page somewhere else.
		return "", errors.New(refusal.Message)
	case err != nil:
		return "", err
	}
	_ = p.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": "run"})
	if answer.Fault != nil {
		return "", errors.New(answer.Fault.words())
	}
	return answer.Result.words(true), nil
}
