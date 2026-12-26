package panes

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"unicode/utf16"
)

// Ruled is a rule of the site's own CSS that has a say in what is picked.
type Ruled struct {
	Where        Where         `json:"where"`
	File         string        `json:"file"` // The name of its file, "the page" or "a script".
	Address      string        `json:"address"`
	Line         int           `json:"line"`   // From 1. Zero if it was made by a script.
	Around       []string      `json:"around"` // What it only holds in, such as "@media (min-width: 640px)", from the outside.
	Selector     string        `json:"selector"`
	Fixed        bool          `json:"fixed"` // It can't be changed here.
	Declarations []Declaration `json:"declarations"`
}

// Declaration is a line of a rule.
type Declaration struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	Off   bool   `json:"off"`
	Wrong bool   `json:"wrong"` // The browser doesn't understand it.
}

func (d Declaration) text() string { return d.Name + ": " + d.Value }

// Where is how a rule is found, in any pane and after the page has loaded again.
type Where struct {
	Site  string `json:"site"`
	Sheet string `json:"sheet"` // Its address, without what comes after a question mark.
	Head  string `json:"head"`  // The rule as it is written, up to its first line.
	Nth   int    `json:"nth"`   // How many like it come before.
}

// Changed is a rule that was changed in the inspector.
type Changed struct {
	ID       int      `json:"id"`
	File     string   `json:"file"`
	Line     int      `json:"line"`
	Around   []string `json:"around"`
	Selector string   `json:"selector"`
	Now      []string `json:"now"`     // The declarations that it has now, and hadn't.
	Gone     []string `json:"gone"`    // Those that it had, and hasn't now.
	Missing  []int    `json:"missing"` // The panes whose pages don't have the rule, of those that are awake.
	// "own" for a rule of the user's own, and "words" for what an element says. Then From and To are
	// the words, and Selector is what the element is called.
	Kind string `json:"kind,omitempty"`
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
}

// edits is what was changed. Nothing is written to a file of the site: it is put into the pages, and
// again each time one is loaded, in this launch and the next.
type edits struct {
	path string     // Of the file that keeps them.
	one  sync.Mutex // Held while a rule is changed or put back.

	mu   sync.Mutex
	last int
	all  []edit // Oldest first.
}

type edit struct {
	id       int
	rule     Ruled // As it was.
	from, to string
	now      []Declaration
	words    *wording // Set if it is what an element says, from and to are that.
	missing  map[int]bool
	carried  bool // It is from an earlier launch, and no page has been seen with its rule since.
}

// keptEdit is one as it is kept.
type keptEdit struct {
	Rule Ruled         `json:"rule"`
	From string        `json:"from"`
	To   string        `json:"to"`
	Now  []Declaration `json:"now"`
	Said *wording      `json:"said,omitempty"`
}

const mostEdits = 300

// read has what was changed be what an earlier launch left.
func (e *edits) read() {
	written, err := os.ReadFile(e.path)
	var all []keptEdit
	if err != nil || json.Unmarshal(written, &all) != nil {
		return
	}
	for _, one := range all {
		// What says where a rule is has to say all of it, or it could be found anywhere.
		if one.Rule.Where.Site == "" || strings.TrimSpace(one.Rule.Where.Head) == "" || one.From == one.To && one.Rule.Where.Sheet != ownSheet {
			continue
		}
		e.last++
		e.all = append(e.all, edit{id: e.last, rule: one.Rule, from: one.From, to: one.To, now: one.Now, words: one.Said, missing: map[int]bool{}, carried: true})
	}
}

// keep writes them down. Of very many, the latest are kept. one is held.
func (e *edits) keep() {
	e.mu.Lock()
	all := []keptEdit{}
	for _, one := range e.all[max(0, len(e.all)-mostEdits):] {
		all = append(all, keptEdit{one.rule, one.from, one.to, one.now, one.words})
	}
	e.mu.Unlock()
	if err := writeWhole(e.path, all); err != nil {
		log.Print("keeping the changes to the CSS failed")
	}
}

var (
	errNoRule   = errors.New("the page doesn't have that rule any more")
	errBadStyle = errors.New("the browser doesn't understand that line")
	errNoLine   = errors.New("the rule doesn't have that line any more")
	errUnpicked = errors.New("nothing is picked in that pane")
)

const mostLine = 5000

// sheet is a stylesheet of a page.
type sheet struct {
	ID      string  `json:"styleSheetId"`
	Address string  `json:"sourceURL"`
	Origin  string  `json:"origin"`
	Made    bool    `json:"isConstructed"`
	Line    float64 `json:"startLine"`
}

// span is a part of a stylesheet. Its columns count as a script's do.
type span struct {
	StartLine   int `json:"startLine"`
	StartColumn int `json:"startColumn"`
	EndLine     int `json:"endLine"`
	EndColumn   int `json:"endColumn"`
}

// written is a rule's declarations, as the browser reads them.
type written struct {
	Sheet string `json:"styleSheetId"`
	Text  string `json:"cssText"`
	Range *span  `json:"range"`
	Lines []struct {
		Name      string `json:"name"`
		Value     string `json:"value"`
		Important bool   `json:"important"`
		Off       bool   `json:"disabled"`
		Parsed    *bool  `json:"parsedOk"`
		Range     *span  `json:"range"`
	} `json:"cssProperties"`
}

func (w written) declarations() []Declaration {
	all := []Declaration{}
	for _, line := range w.Lines {
		if line.Range == nil {
			continue // It is what another line comes to.
		}
		value := line.Value
		if line.Important && !strings.Contains(value, "!important") {
			value += " !important"
		}
		all = append(all, Declaration{line.Name, value, line.Off, line.Parsed != nil && !*line.Parsed})
	}
	return all
}

// place finds a line and column in a text.
func place(text string, line, column int) int {
	at := 0
	for ; line > 0; line-- {
		next := strings.IndexByte(text[at:], '\n')
		if next < 0 {
			return -1
		}
		at += next + 1
	}
	for _, char := range text[at:] {
		if column <= 0 {
			break
		}
		column -= utf16.RuneLen(char)
		at += len(string(char))
	}
	if column != 0 {
		return -1
	}
	return at
}

// lineAndColumn is the other way around.
func lineAndColumn(text string, at int) (int, int) {
	before := text[:at]
	return strings.Count(before, "\n"), len(utf16.Encode([]rune(before[strings.LastIndexByte(before, '\n')+1:])))
}

// bare is an address without what a server adds to have it loaded anew.
func bare(address string) string {
	parsed, err := url.Parse(address)
	if err != nil {
		return address
	}
	parsed.RawQuery, parsed.Fragment = "", ""
	return parsed.String()
}

// withSheets has the browser say what stylesheets a pane's page has, for as long as do takes.
func (p *page) withSheets(ctx context.Context, do func(sheets []sheet) error) error {
	if p.where.crashed.Load() {
		return errCrashed
	}
	if p.stopped.Load() {
		return errStopped
	}
	p.where.located() // A change is for one site, and the page may have just come.
	p.reading.Lock()
	defer p.reading.Unlock()
	p.sheetsMu.Lock()
	p.sheets = nil
	p.sheetsMu.Unlock()
	defer func() {
		_ = p.Send("CSS.disable", nil)
		_ = p.Send("DOM.disable", nil)
	}()
	for _, method := range []string{"DOM.enable", "CSS.enable"} {
		if err := p.Call(ctx, method, nil, nil); err != nil {
			return err
		}
	}
	p.sheetsMu.Lock()
	sheets := slices.Clone(p.sheets)
	p.sheetsMu.Unlock()
	return do(sheets)
}

// hearSheets notes the stylesheets that the browser tells of.
func (p *page) hearSheets() {
	p.On("CSS.styleSheetAdded", func(params json.RawMessage) {
		var added struct {
			Header sheet `json:"header"`
		}
		if json.Unmarshal(params, &added) == nil {
			p.sheetsMu.Lock()
			// While a page loads, the browser can tell of one twice.
			if !slices.ContainsFunc(p.sheets, func(one sheet) bool { return one.ID == added.Header.ID }) {
				p.sheets = append(p.sheets, added.Header)
			}
			p.sheetsMu.Unlock()
		}
	})
}

func (p *page) sheetText(ctx context.Context, id string) (string, error) {
	var got struct {
		Text string `json:"text"`
	}
	err := p.Call(ctx, "CSS.getStyleSheetText", map[string]any{"styleSheetId": id}, &got)
	return got.Text, err
}

// Rules returns the rules of the site's own CSS that have a say in what is picked, as they are in
// one pane. The one that wins is first.
func (s *Service) Rules(ctx context.Context, id int) ([]Ruled, error) {
	page, err := s.page(id)
	if err != nil {
		return nil, err
	}
	all := []Ruled{}
	if s.Sleeps(id) {
		return all, nil
	}
	ctx, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	err = page.withSheets(ctx, func(sheets []sheet) error {
		found, err := s.ruling(ctx, page, sheets)
		for _, one := range found {
			all = append(all, one.Ruled)
		}
		return err
	})
	return all, err
}

type ruling struct {
	Ruled
	written
}

// ruling reads the rules for what is picked.
func (s *Service) ruling(ctx context.Context, p *page, sheets []sheet) ([]ruling, error) {
	p.worldMu.Lock()
	world := p.world
	p.worldMu.Unlock()
	var held struct {
		Result struct {
			Object string `json:"objectId"`
		} `json:"result"`
	}
	if err := p.Call(ctx, "Runtime.evaluate", map[string]any{
		"expression": "panesthesia.thePicked()", "uniqueContextId": world, "objectGroup": "picked",
	}, &held); err != nil {
		return nil, err
	}
	if held.Result.Object == "" {
		return nil, errUnpicked
	}
	defer func() { _ = p.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": "picked"}) }()
	// The browser only numbers what is in a document that it was asked for.
	if err := p.Call(ctx, "DOM.getDocument", map[string]any{"depth": 0}, nil); err != nil {
		return nil, err
	}
	var node struct {
		ID int `json:"nodeId"`
	}
	if err := p.Call(ctx, "DOM.requestNode", map[string]any{"objectId": held.Result.Object}, &node); err != nil {
		return nil, err
	}
	var got struct {
		Rules []struct {
			Rule struct {
				Origin   string `json:"origin"`
				Selector struct {
					Text string `json:"text"`
					All  []struct {
						Range *span `json:"range"`
					} `json:"selectors"`
				} `json:"selectorList"`
				Style   written `json:"style"`
				Nesting []any   `json:"nestingSelectors"`
				Medias  []struct {
					Text   string `json:"text"`
					Source string `json:"source"`
				} `json:"media"`
				Containers []struct {
					Text string `json:"text"`
					Name string `json:"name"`
				} `json:"containerQueries"`
				Supports []struct {
					Text string `json:"text"`
				} `json:"supports"`
			} `json:"rule"`
		} `json:"matchedCSSRules"`
	}
	if err := p.Call(ctx, "CSS.getMatchedStylesForNode", map[string]any{"nodeId": node.ID}, &got); err != nil {
		return nil, err
	}
	texts := map[string]string{}
	own := p.where.address()
	var all []ruling
	for _, matched := range slices.Backward(got.Rules) {
		rule := matched.Rule
		at := slices.IndexFunc(sheets, func(sheet sheet) bool { return sheet.ID == rule.Style.Sheet })
		if rule.Origin != "regular" || at < 0 || rule.Style.Range == nil {
			continue
		}
		from := sheets[at]
		one := ruling{Ruled{Selector: rule.Selector.Text, Address: from.Address, Around: []string{}, Declarations: rule.Style.declarations()}, rule.Style}
		if from.Address == "" {
			one.File = "a script"
		} else {
			one.File, one.Line = fileName(from.Address, own), int(from.Line)+rule.Style.Range.StartLine+1
		}
		for _, media := range rule.Medias {
			if media.Source == "mediaRule" {
				one.Around = append(one.Around, "@media "+media.Text)
			}
		}
		for _, container := range rule.Containers {
			one.Around = append(one.Around, "@container "+strings.TrimSpace(container.Name+" "+container.Text))
		}
		for _, supports := range rule.Supports {
			one.Around = append(one.Around, "@supports "+supports.Text)
		}
		slices.Reverse(one.Around) // The browser tells of the closest first.
		text, there := texts[from.ID]
		if !there {
			var err error
			if text, err = p.sheetText(ctx, from.ID); err != nil {
				return nil, err
			}
			texts[from.ID] = text
		}
		// One of the user's own is told as it was written, and not as the browser has it.
		if from.Made && len(rule.Selector.All) > 0 && rule.Selector.All[0].Range != nil {
			if at := place(text, rule.Selector.All[0].Range.StartLine, rule.Selector.All[0].Range.StartColumn); at >= 0 {
				if own, is := s.edits.ownOf(text[:at]); is {
					all = append(all, ruling{own, rule.Style})
					continue
				}
			}
		}
		// A rule in a rule has the other's lines around it, and isn't found by its own.
		one.Fixed = len(rule.Nesting) > 0 || strings.Contains(rule.Style.Text, "{")
		if len(rule.Selector.All) == 0 || rule.Selector.All[0].Range == nil {
			one.Fixed = true
		} else {
			first := rule.Selector.All[0].Range
			start, body := place(text, first.StartLine, first.StartColumn), place(text, rule.Style.Range.StartLine, rule.Style.Range.StartColumn)
			if start < 0 || body < start {
				one.Fixed = true
			} else {
				if one.Line > 0 {
					one.Line = int(from.Line) + first.StartLine + 1
				}
				one.Where = Where{Site(own), bare(from.Address), text[start:body], strings.Count(text[:start], text[start:body])}
			}
		}
		all = append(all, one)
	}
	return all, nil
}

// Change is what is done to a rule: a line is turned off or on, rewritten, taken out or added.
type Change struct {
	Line int    `json:"line"` // Which of the declarations, from 0, or -1 for a new one.
	Text string `json:"text"` // What it says from now on, such as "color: red". Empty takes it out.
	Off  bool   `json:"off"`
}

// Edit changes a rule for what is picked, in every pane whose page has it.
func (s *Service) Edit(ctx context.Context, id int, where Where, change Change) error {
	text := strings.TrimRight(strings.TrimSpace(strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "\f", " ").Replace(change.Text)), "; ")
	if len(text) > mostLine || strings.Contains(text, "*/") {
		return errBadStyle
	}
	leader, err := s.page(id)
	if err != nil {
		return err
	}
	s.edits.one.Lock()
	defer s.edits.one.Unlock()
	ctx, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	if where.Sheet == ownSheet {
		return s.editOwn(ctx, leader, where, change, text)
	}
	var rule Ruled
	var from, to string
	var now []Declaration
	if err := leader.withSheets(ctx, func(sheets []sheet) error {
		all, err := s.ruling(ctx, leader, sheets)
		if err != nil {
			return err
		}
		at := slices.IndexFunc(all, func(one ruling) bool { return one.Where == where && !one.Fixed })
		if at < 0 {
			return errNoRule
		}
		rule, from = all[at].Ruled, all[at].Text
		if to, err = all[at].with(change, text); err != nil {
			return err
		}
		now, err = leader.rewrite(ctx, all[at].Sheet, *all[at].Range, to)
		if err != nil {
			return errBadStyle
		}
		// The browser gives the lines that it read. What it left out would be lost unseen.
		lines := len(rule.Declarations)
		if change.Line < 0 {
			lines++
		}
		if text != "" && len(now) < lines {
			_, _ = leader.rewrite(ctx, all[at].Sheet, after(*all[at].Range, to), from)
			return errBadStyle
		}
		return nil
	}); err != nil {
		return err
	}

	s.edits.mu.Lock()
	at := slices.IndexFunc(s.edits.all, func(one edit) bool { return one.rule.Where == where })
	if at < 0 {
		s.edits.last++
		at = len(s.edits.all)
		s.edits.all = append(s.edits.all, edit{id: s.edits.last, rule: rule, from: from, missing: map[int]bool{}})
	}
	s.edits.all[at].to, s.edits.all[at].now = to, now
	if s.edits.all[at].from == to {
		s.edits.all = slices.Delete(s.edits.all, at, at+1) // It is what it was.
	}
	s.edits.mu.Unlock()
	s.edits.keep()
	s.each(func(p *page) {
		_ = p.withSheets(ctx, func(sheets []sheet) error {
			there, _ := p.swapIn(ctx, sheets, where, to, []string{from})
			s.edits.mark(where, p.id, there)
			return nil
		})
	})
	s.changed()
	return nil
}

// with returns a rule's body after a change. It has as many lines as before, so that every rule
// below it stays on the line that the file has it on.
func (r ruling) with(change Change, text string) (string, error) {
	said := text + ";"
	if change.Off {
		said = "/* " + text + "; */"
	}
	if change.Line < 0 {
		body := strings.TrimRight(r.Text, " \t\r\n")
		tail := r.Text[len(body):]
		if body != "" && !strings.HasSuffix(body, ";") && !strings.HasSuffix(body, "*/") {
			body += ";"
		}
		return body + " " + said + cmp.Or(tail, " "), nil
	}
	seen := -1
	for _, line := range r.Lines {
		if line.Range == nil {
			continue
		}
		if seen++; seen != change.Line {
			continue
		}
		start, end := r.within(line.Range.StartLine, line.Range.StartColumn), r.within(line.Range.EndLine, line.Range.EndColumn)
		if start < 0 || end < start {
			return "", errNoLine
		}
		if text == "" {
			said = ""
		}
		tail := r.Text[start:end]
		tail = tail[len(strings.TrimRight(tail, " \t\r\n")):] // The last one has what follows it.
		lines := strings.Count(r.Text[start:end], "\n") - strings.Count(tail, "\n")
		return r.Text[:start] + said + strings.Repeat("\n", lines) + tail + r.Text[end:], nil
	}
	return "", errNoLine
}

// within finds a place of the stylesheet in the rule's own text.
func (w written) within(line, column int) int {
	line -= w.Range.StartLine
	if line == 0 {
		column -= w.Range.StartColumn
	}
	if line < 0 || column < 0 {
		return -1
	}
	return place(w.Text, line, column)
}

// after is where a text ends up that took the place of another.
func after(from span, text string) span {
	line, column := lineAndColumn(text, len(text))
	from.EndLine = from.StartLine + line
	if line == 0 {
		column += from.StartColumn
	}
	from.EndColumn = column
	return from
}

// rewrite gives a rule another body, and returns what the browser makes of it.
func (p *page) rewrite(ctx context.Context, sheet string, at span, body string) ([]Declaration, error) {
	var got struct {
		Styles []written `json:"styles"`
	}
	if err := p.Call(ctx, "CSS.setStyleTexts", map[string]any{
		"edits": []map[string]any{{"styleSheetId": sheet, "range": at, "text": body}},
	}, &got); err != nil {
		return nil, err
	}
	if len(got.Styles) != 1 {
		return nil, errNoRule
	}
	return got.Styles[0].declarations(), nil
}

// swapIn gives the rule another body in this pane, if it has the rule with one of those it may have
// now. It reports whether the rule has it afterwards, and whether it had another before.
func (p *page) swapIn(ctx context.Context, sheets []sheet, where Where, to string, may []string) (done, other bool) {
	if Site(p.where.address()) != where.Site {
		return false, false
	}
	for _, sheet := range sheets {
		if sheet.Origin != "regular" || bare(sheet.Address) != where.Sheet {
			continue
		}
		text, err := p.sheetText(ctx, sheet.ID)
		if err != nil {
			continue
		}
		body, now := find(text, where, append([]string{to}, may...))
		if body < 0 {
			continue
		}
		if now != to {
			other = true
			var at span
			at.StartLine, at.StartColumn = lineAndColumn(text, body)
			if _, err := p.rewrite(ctx, sheet.ID, after(at, now), to); err != nil {
				continue
			}
		}
		done = true // A page can have the same file twice.
	}
	return done, other
}

// find looks for a rule with one of the bodies in a stylesheet, and returns where its body starts
// and which it is. It is the one with as many like it before, or else the only one.
func find(text string, where Where, bodies []string) (int, string) {
	found, only := -1, ""
	nth := 0
	for from := 0; ; {
		next := strings.Index(text[from:], where.Head)
		if next < 0 {
			break
		}
		from += next + len(where.Head)
		for _, body := range bodies {
			if !strings.HasPrefix(text[from:], body+"}") {
				continue
			}
			if nth == where.Nth {
				return from, body
			}
			if found >= 0 {
				found = -2
			} else if found == -1 {
				found, only = from, body
			}
			break
		}
		nth++
	}
	if found < 0 {
		return -1, ""
	}
	return found, only
}

// each does something with every pane that is awake.
func (s *Service) each(do func(p *page)) {
	var all sync.WaitGroup
	for _, page := range s.awake() {
		all.Go(func() { do(page) })
	}
	all.Wait()
}

// reedit puts what was changed into a pane's page, which has just loaded or woken.
func (s *Service) reedit(ctx context.Context, p *page) {
	s.edits.mu.Lock()
	all := slices.Clone(s.edits.all)
	s.edits.mu.Unlock()
	if len(all) == 0 {
		return
	}
	if s.edits.adorned() {
		s.adorn(ctx, p)
	}
	all = slices.DeleteFunc(all, func(one edit) bool { return one.words != nil || one.own() })
	caught := false
	_ = p.withSheets(ctx, func(sheets []sheet) error {
		for _, one := range all {
			there, other := p.swapIn(ctx, sheets, one.rule.Where, one.to, []string{one.from})
			if (there || other) && s.edits.arrive(one.rule.Where, other) {
				caught = true
			}
			s.edits.mark(one.rule.Where, p.id, there)
		}
		return nil
	})
	if caught {
		s.edits.one.Lock()
		s.edits.keep()
		s.edits.one.Unlock()
	}
	s.changed() // Always, because another site has others.
}

// arrive notes that a page has a rule that an earlier launch changed. If it is the first to, and didn't
// have the rule as it was, the site's own file has the change by now. Then it is no longer one, which
// arrive reports.
func (e *edits) arrive(where Where, asItWas bool) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	at := slices.IndexFunc(e.all, func(one edit) bool { return one.rule.Where == where && one.carried })
	if at < 0 {
		return false
	}
	if asItWas {
		e.all[at].carried = false
		return false
	}
	e.all = slices.Delete(slices.Clone(e.all), at, at+1)
	return true
}

// mark notes whether a pane's page has a rule that was changed.
func (e *edits) mark(where Where, pane int, there bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, one := range e.all {
		if one.rule.Where != where {
			continue
		}
		if there {
			delete(one.missing, pane)
		} else {
			one.missing[pane] = true
		}
	}
}

// changed tells the window that there is something new to what was changed.
func (s *Service) changed() {
	s.say(func() { s.tell.Changed(len(s.Changes())) })
}

// here returns the sites that the panes are on.
func (s *Service) here() map[string]bool {
	sites := map[string]bool{}
	for _, page := range s.awake() {
		sites[Site(page.where.address())] = true
	}
	return sites
}

// Changes returns what was changed of the sites that the panes are on, oldest first.
func (s *Service) Changes() []Changed {
	awake, here := s.awake(), s.here()
	ids := s.ids()
	s.edits.mu.Lock()
	defer s.edits.mu.Unlock()
	all := []Changed{}
	for _, one := range s.edits.all {
		if !here[one.rule.Where.Site] {
			continue
		}
		changed := Changed{
			ID: one.id, File: one.rule.File, Line: one.rule.Line, Around: one.rule.Around, Selector: one.rule.Selector,
			Now: without(one.now, one.rule.Declarations), Gone: without(one.rule.Declarations, one.now), Missing: []int{},
		}
		if one.words != nil {
			changed.Kind, changed.From, changed.To = "words", one.from, one.to
		} else if one.own() {
			changed.Kind = "own"
		}
		for _, id := range ids {
			if one.missing[id] && awake[id] != nil {
				changed.Missing = append(changed.Missing, id)
			}
		}
		all = append(all, changed)
	}
	return all
}

// without returns the lines that count in one and not in the other.
func without(some, others []Declaration) []string {
	left := []string{}
	for _, line := range some {
		if !line.Off && !slices.ContainsFunc(others, func(other Declaration) bool { return !other.Off && other.text() == line.text() }) {
			left = append(left, line.text())
		}
	}
	return left
}

// Revert puts a rule back as it was in the site's own CSS. 0 does it to all that Changes returns.
func (s *Service) Revert(ctx context.Context, id int) error {
	s.edits.one.Lock()
	defer s.edits.one.Unlock()
	here := s.here()
	s.edits.mu.Lock()
	var gone []edit
	s.edits.all = slices.DeleteFunc(slices.Clone(s.edits.all), func(one edit) bool {
		if id == 0 && here[one.rule.Where.Site] || one.id == id {
			gone = append(gone, one)
			return true
		}
		return false
	})
	s.edits.mu.Unlock()
	if len(gone) == 0 && id != 0 {
		return errNoStyle
	}
	s.edits.keep()
	ctx, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	s.each(func(p *page) {
		s.adorn(ctx, p)
		_ = p.withSheets(ctx, func(sheets []sheet) error {
			for _, one := range gone {
				if one.words != nil || one.own() {
					continue
				}
				p.swapIn(ctx, sheets, one.rule.Where, one.from, []string{one.to})
			}
			return nil
		})
	})
	s.changed()
	return nil
}
