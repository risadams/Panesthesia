package panes

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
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
	// what that came to, or "loaded" where a page was loaded and the lines before it were kept.
	Kind    string  `json:"kind"`
	Text    string  `json:"text"`    // All of it as words.
	Given   []Value `json:"given"`   // The same in parts, one after the other.
	Where   string  `json:"where"`   // The file and the line, such as "shop.js:14", if it is known.
	Address string  `json:"address"` // The same in full.
	Calls   []Call  `json:"calls"`   // What led there, the last call first, if that is worth saying.
	Group   string  `json:"group"`   // "open" or "closed" if other lines are in it.
	In      int     `json:"in"`      // The line of the group that this is in, or 0.
	Time    int64   `json:"time"`    // When it was first said, in milliseconds since 1970.
	Said    []Said  `json:"said"`    // By whom. The same words from several panes are one line.
}

// Said is how often a pane said a line.
type Said struct {
	Pane  int     `json:"pane"`
	Times int     `json:"times"`
	Text  string  `json:"text"`  // What this pane's says, if it isn't the line's own words.
	Given []Value `json:"given"` // The same in parts, or nothing if it is as the line has it.
	Held  []int   `json:"held"`  // For each part, what Inside takes to open it in this pane, or 0.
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
	keep   bool        // Whether lines stay when a page loads again.
	since  map[int]int // The last line of each pane's page before this one, if they stay.
	groups map[speaker][]int
	held   map[int]keptValue
	under  map[int][]int // What is held for each line.
	holds  int
}

// spoken is a line, and which run of a script it belongs to, if any.
type spoken struct {
	Line
	run     int
	outline string
}

// speaker is a page, or a frame or a worker in it. Each has groups of its own.
type speaker struct {
	pane int
	of   *chromium.Page
}

// keptValue is a value that a page keeps for the console, so that it can be opened.
type keptValue struct {
	pane, line int
	kind       string
	object     string
	of         *chromium.Page
}

// letGo tells the pages that these values aren't needed any more.
func letGo(all []keptValue) {
	for _, one := range all {
		_ = one.of.Send("Runtime.releaseObject", map[string]any{"objectId": one.object})
	}
}

const (
	mostLines  = 500
	mostSaid   = 4000                   // Characters in one line.
	chatty     = 150 * time.Millisecond // How often the window is told, at most.
	runningFor = 10 * time.Second       // How long a script may take.
)

// add puts what a pane said on a line, and returns the line. If another pane said the same and this
// one hasn't yet, it is that line, so that a page that says one thing twice has two lines in every
// pane. The same call may also have said it of things that differ, such as an object of the page,
// and that is one line too.
func (c *console) add(pane, run int, line Line) int {
	line.Text = short(line.Text)
	line.Time = cmp.Or(line.Time, time.Now().UnixMilli())
	if line.Calls == nil {
		line.Calls = []Call{}
	}
	if line.Given == nil {
		line.Given = []Value{words(line.Text, "")}
	}
	drawn := outline(line.Given)
	c.mu.Lock()
	id, gone := c.put(pane, run, line, drawn)
	c.mu.Unlock()
	letGo(gone)
	return id
}

// put does it, and returns what the line that had to go for it held.
func (c *console) put(pane, run int, line Line, drawn string) (int, []keptValue) {
	var gone []keptValue
	like := func(other spoken) bool {
		return other.run == run && other.Kind == line.Kind && other.In == line.In && other.Address == line.Address && other.Group == line.Group
	}
	same := func(other spoken) bool { return like(other) && other.Text == line.Text }
	by := func(other spoken) int {
		return slices.IndexFunc(other.Said, func(said Said) bool { return said.Pane == pane })
	}
	free := func(other spoken) bool { return other.ID > c.since[pane] && by(other) < 0 }
	at := -1
	if drawn == "" && line.Group == "" { // What can be opened may have changed since, so it isn't counted.
		at = slices.IndexFunc(c.lines, func(other spoken) bool { return other.ID == c.latest[pane] && same(other) })
	}
	if at < 0 {
		at = slices.IndexFunc(c.lines, func(other spoken) bool { return same(other) && free(other) })
	}
	if at < 0 {
		at = slices.IndexFunc(c.lines, func(other spoken) bool {
			return like(other) && free(other) && (line.Kind == "answer" || drawn != "" && other.outline == drawn)
		})
	}
	if at < 0 {
		c.last++
		line.ID = c.last
		line.Said = nil
		c.lines = append(c.lines, spoken{line, run, drawn})
		if len(c.lines) > mostLines {
			for _, id := range c.under[c.lines[0].ID] {
				if one, ok := c.held[id]; ok {
					gone = append(gone, one)
					delete(c.held, id)
				}
			}
			delete(c.under, c.lines[0].ID)
			c.lines = slices.Delete(c.lines, 0, 1)
		}
		at = len(c.lines) - 1
	}
	if c.latest == nil {
		c.latest, c.since, c.held, c.under = map[int]int{}, map[int]int{}, map[int]keptValue{}, map[int][]int{}
	}
	into := &c.lines[at]
	c.latest[pane] = into.ID
	if i := by(*into); i >= 0 {
		into.Said[i].Times++
		for _, value := range line.Given { // The first of them is the one that can be opened.
			if value.object != "" {
				gone = append(gone, keptValue{of: value.of, object: value.object})
			}
		}
		return into.ID, gone
	}
	mine := Said{Pane: pane, Times: 1, Held: []int{}}
	if line.Text != into.Text {
		mine.Text, mine.Given = line.Text, line.Given
	}
	for _, value := range line.Given {
		mine.Held = append(mine.Held, c.hold(pane, into.ID, value))
	}
	into.Said = append(into.Said, mine)
	return into.ID, gone
}

// hold remembers a value of a line, and returns what it can be asked for by.
func (c *console) hold(pane, line int, value Value) int {
	if value.object == "" {
		return 0
	}
	c.holds++
	c.held[c.holds] = keptValue{pane, line, value.Kind, value.object, value.of}
	c.under[line] = append(c.under[line], c.holds)
	return c.holds
}

func (c *console) drop(which func(keptValue) bool) []keptValue {
	var gone []keptValue
	for id, one := range c.held {
		if which(one) {
			gone = append(gone, one)
			delete(c.held, id)
		}
	}
	return gone
}

// forget takes away what a pane said, and the lines that nobody else did.
func (c *console) forget(pane int) {
	c.mu.Lock()
	gone := c.take(pane)
	c.mu.Unlock()
	letGo(gone)
}

func (c *console) take(pane int) []keptValue {
	delete(c.latest, pane)
	delete(c.since, pane)
	c.ungroup(pane)
	for i := range c.lines {
		line := &c.lines[i]
		line.Said = slices.DeleteFunc(line.Said, func(said Said) bool { return said.Pane == pane })
		// The line's own words may have been that pane's alone.
		if len(line.Said) > 0 && !slices.ContainsFunc(line.Said, func(said Said) bool { return said.Given == nil }) {
			line.Text, line.Given = line.Said[0].Text, line.Said[0].Given
			for j := range line.Said {
				if line.Said[j].Text == line.Text {
					line.Said[j].Text, line.Said[j].Given = "", nil
				}
			}
		}
	}
	c.lines = slices.DeleteFunc(c.lines, func(line spoken) bool {
		if len(line.Said) == 0 {
			delete(c.under, line.ID)
		}
		return len(line.Said) == 0
	})
	return c.drop(func(one keptValue) bool { return one.pane == pane })
}

func (c *console) ungroup(pane int) {
	for of := range c.groups {
		if of.pane == pane {
			delete(c.groups, of)
		}
	}
}

// loaded is told that a pane has another page. What the last one said goes, unless it is to be kept,
// and then nothing in it can be opened any more.
func (c *console) loaded(pane int) {
	c.mu.Lock()
	gone := c.reload(pane)
	c.mu.Unlock()
	letGo(gone)
}

func (c *console) reload(pane int) []keptValue {
	if !c.keep {
		c.take(pane) // The page that held it all has gone.
		return nil
	}
	last, dead := 0, false
	for i := range c.lines {
		for j, said := range c.lines[i].Said {
			if said.Pane != pane {
				continue
			}
			last, dead = c.lines[i].ID, c.lines[i].Kind == "loaded"
			c.lines[i].Said[j].Held = make([]int, len(said.Held))
		}
	}
	c.drop(func(one keptValue) bool { return one.pane == pane })
	c.ungroup(pane)
	if last == 0 || dead { // It said nothing since.
		return nil
	}
	delete(c.latest, pane)
	c.since[pane] = last
	_, gone := c.put(pane, 0, Line{Kind: "loaded", Text: "A page was loaded", Given: []Value{words("A page was loaded", "")}, Calls: []Call{}, Time: time.Now().UnixMilli()}, "")
	return gone
}

func (c *console) clear() {
	c.mu.Lock()
	gone := c.drop(func(keptValue) bool { return true })
	c.lines, c.latest, c.since, c.groups, c.held, c.under = nil, nil, nil, nil, nil, nil
	c.mu.Unlock()
	letGo(gone)
}

// within returns the group that something a page says now is in.
func (c *console) within(of speaker) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	if all := c.groups[of]; len(all) > 0 {
		return all[len(all)-1]
	}
	return 0
}

func (c *console) begin(of speaker, line int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.groups == nil {
		c.groups = map[speaker][]int{}
	}
	c.groups[of] = append(c.groups[of], line)
}

func (c *console) end(of speaker) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if all := c.groups[of]; len(all) > 0 {
		c.groups[of] = all[:len(all)-1]
	}
}

// KeepLines sets whether what a page said stays when the pane loads another.
func (s *Service) KeepLines(keep bool) {
	s.console.mu.Lock()
	defer s.console.mu.Unlock()
	s.console.keep = keep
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
	Name string `json:"functionName"`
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
	me := speaker{p.id, of}
	add := func(line Line, at spot) int {
		line.Where, line.Address = at.place()
		line.In = s.console.within(me)
		id := s.console.add(p.id, 0, line)
		s.logged()
		return id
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
			Time  float64  `json:"timestamp"`
		}
		if json.Unmarshal(params, &called) != nil {
			return
		}
		line := Line{Kind: "log", Text: sentence(called.Given), Given: inParts(called.Given, of), Time: int64(called.Time)}
		led := func() {
			if line.Calls = callsOf(called.Given); len(line.Calls) == 0 {
				line.Calls = called.Trace.calls()
			}
		}
		switch called.Kind {
		case "error":
			line.Kind = "error"
			led()
		case "assert":
			line.Kind, line.Text = "error", strings.TrimSpace("Assertion failed: "+line.Text)
			line.Given = append([]Value{words("Assertion failed: ", "")}, line.Given...)
			led()
		case "warning":
			line.Kind = "warning"
			led()
		case "trace":
			if line.Text == "" {
				line.Text, line.Given = "Trace", nil
			}
			led()
		case "table":
			if made, ok := table(called.Given, of); ok {
				line.Given = []Value{made}
			}
		case "startGroup", "startGroupCollapsed":
			line.Group = "open"
			if called.Kind == "startGroupCollapsed" {
				line.Group = "closed"
			}
			if line.Text == "" {
				line.Text, line.Given = "Group", nil
			}
			s.console.begin(me, add(line, first(called.Trace)))
			return
		case "endGroup":
			s.console.end(me)
			return
		case "clear":
			s.console.forget(p.id)
			s.logged()
			return
		}
		add(line, first(called.Trace))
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
		line := Line{Kind: "error", Text: thrown.Details.words()}
		if thrown.Details.Exception != nil {
			line.Calls = callsOf([]object{*thrown.Details.Exception})
		}
		if len(line.Calls) == 0 {
			line.Calls = thrown.Details.Trace.calls()
		}
		add(line, at)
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
		add(Line{Kind: kind, Text: added.Entry.Text}, at)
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
			if answer, err := page.run(ctx, script); err != nil {
				line.Kind, line.Text = "error", err.Error()
			} else {
				line.Text, line.Given = answer.words(true), []Value{answer.value(page.Page)}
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

func (p *page) run(ctx context.Context, script string) (object, error) {
	if p.where.crashed.Load() {
		return object{}, errCrashed
	}
	if p.stopped.Load() {
		return object{}, errStopped
	}
	// The group's name has it kept as $_ too, for the next script.
	answer, err := workOut(ctx, p.Page, script, map[string]any{
		"objectGroup": "console", "userGesture": true, "awaitPromise": true, "replMode": true, "timeout": runningFor.Milliseconds(),
	})
	var refusal *chromium.Error
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return object{}, fmt.Errorf("it took longer than %d seconds", int(runningFor.Seconds()))
	case errors.As(err, &refusal): // Such as when the script took the page somewhere else.
		return object{}, errors.New(refusal.Message)
	case err != nil:
		return object{}, err
	case answer.Fault != nil:
		return object{}, errors.New(answer.Fault.words())
	}
	return answer.Result, nil
}

// evaluated is what a script came to, or what went wrong in it.
type evaluated struct {
	Result object `json:"result"`
	Fault  *fault `json:"exceptionDetails"`
}

func (a evaluated) misspelt() bool {
	return a.Fault != nil && a.Fault.Exception != nil && a.Fault.Exception.Class == "SyntaxError"
}

// workOut runs a script as the browser's own console does. What is in braces is an object if it can
// be one, and otherwise a block. One that can't be read hasn't done anything yet.
func workOut(ctx context.Context, of *chromium.Page, script string, how map[string]any) (evaluated, error) {
	how = maps.Clone(how)
	how["generatePreview"], how["includeCommandLineAPI"] = true, true
	if text := strings.TrimSpace(script); strings.HasPrefix(text, "{") && strings.HasSuffix(text, "}") {
		var answer evaluated
		how["expression"] = "(" + text + "\n)"
		if err := of.Call(ctx, "Runtime.evaluate", how, &answer); err != nil || !answer.misspelt() {
			return answer, err
		}
	}
	var answer evaluated
	how["expression"] = script
	err := of.Call(ctx, "Runtime.evaluate", how, &answer)
	return answer, err
}
