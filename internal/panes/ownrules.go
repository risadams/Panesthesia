package panes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Besides the rules that the site has, one of the user's own can be written, and the words of what is
// picked can be others. Both are changes like any other: undone, copied and kept as those are.

const (
	ownSheet  = "panesthesia:own"
	mostWords = 5000
)

var (
	errBadSelector = errors.New("the browser doesn't understand that selector")
	errBadWidths   = errors.New("the first width has to be the smaller one")
	errNoLines     = errors.New("write at least one line, such as color: red")
	errNoWords     = errors.New("what is picked has no words of its own, or has them in several parts. Pick the words themselves")

	// Before each rule in the sheet that page.js makes of them is one that finds nothing and says which
	// comes next. The browser doesn't keep a sheet's text as it was written.
	ownRule = regexp.MustCompile(`panesthesia-own-(\d+)\b`)
)

// wording says whose words were changed, and on which page.
type wording struct {
	Path   string          `json:"path"`
	Wanted json.RawMessage `json:"wanted"` // How page.js finds it.
}

func (e edit) own() bool { return e.rule.Where.Sheet == ownSheet }

// css is the rule on one line.
func (e edit) css() string {
	var text strings.Builder
	for _, around := range e.rule.Around {
		text.WriteString(around + " { ")
	}
	text.WriteString(e.rule.Selector + " { ")
	for _, line := range e.now {
		if !line.Off {
			text.WriteString(line.text() + "; ")
		}
	}
	text.WriteString("}" + strings.Repeat(" }", len(e.rule.Around)))
	return text.String()
}

// declared reads lines as they are typed, one after the other with a semicolon between them.
func declared(text string) ([]Declaration, error) {
	all := []Declaration{}
	var quote rune
	depth, from := 0, 0
	take := func(line string) error {
		if line = strings.TrimSpace(line); line == "" {
			return nil
		}
		name, value, there := strings.Cut(line, ":")
		name, value = strings.TrimSpace(name), strings.TrimSpace(value)
		if !there || name == "" || value == "" {
			return errBadStyle
		}
		all = append(all, Declaration{Name: name, Value: value})
		return nil
	}
	for at, char := range text {
		switch {
		case quote != 0:
			if char == quote && text[at-1] != '\\' {
				quote = 0
			}
		case char == '"' || char == '\'':
			quote = char
		case char == '(':
			depth++
		case char == ')':
			depth--
		case char == ';' && depth <= 0:
			if err := take(text[from:at]); err != nil {
				return nil, err
			}
			from = at + 1
		}
	}
	return all, take(text[from:])
}

// understood asks a page whether the browser takes a selector and the lines.
func (p *page) understood(ctx context.Context, selector string, lines []Declaration) error {
	var got struct {
		Selector bool `json:"selector"`
		Bad      int  `json:"bad"` // The first line that it doesn't take, or -1.
	}
	if err := p.inWorld(ctx, "tryRule", &got, selector, lines); err != nil {
		return err
	}
	if !got.Selector {
		return errBadSelector
	}
	if got.Bad >= 0 && got.Bad < len(lines) {
		return fmt.Errorf("the browser doesn't understand %q", lines[got.Bad].text())
	}
	return nil
}

// AddRule puts a rule of the user's own into every pane on the site that one of them is on. It holds
// from a width and up to another. Zero is no limit.
func (s *Service) AddRule(ctx context.Context, id int, selector string, from, to int, text string) error {
	oneLine := strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "\f", " ")
	selector, text = strings.TrimSpace(oneLine.Replace(selector)), oneLine.Replace(text)
	switch {
	case from > 0 && to > 0 && from > to:
		return errBadWidths
	case len(text) > mostLine || len(selector) > mostLine || strings.Contains(text, "*/"):
		return errBadStyle
	}
	lines, err := declared(text)
	if err != nil {
		return err
	}
	if len(lines) == 0 {
		return errNoLines
	}
	page, err := s.page(id)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	site, err := page.site(ctx)
	if err != nil {
		return errNoPage
	}
	if err := page.understood(ctx, selector, lines); err != nil {
		return err
	}
	var limits []string
	if from > 0 {
		limits = append(limits, fmt.Sprintf("(min-width: %dpx)", from))
	}
	if to > 0 {
		limits = append(limits, fmt.Sprintf("(max-width: %dpx)", to))
	}
	around := []string{}
	if len(limits) > 0 {
		around = append(around, "@media "+strings.Join(limits, " and "))
	}
	where := Where{Site: site, Sheet: ownSheet, Head: strings.Join(append(slices.Clone(around), selector), " ")}
	s.edits.one.Lock()
	defer s.edits.one.Unlock()
	s.edits.mu.Lock()
	at := slices.IndexFunc(s.edits.all, func(one edit) bool { return one.rule.Where == where })
	if at < 0 {
		s.edits.last++
		at = len(s.edits.all)
		s.edits.all = append(s.edits.all, edit{id: s.edits.last, rule: Ruled{Where: where, File: "yours", Around: around, Selector: selector, Declarations: []Declaration{}}, missing: map[int]bool{}})
	}
	s.edits.all[at].now = append(slices.Clone(s.edits.all[at].now), lines...)
	s.edits.mu.Unlock()
	s.apply(ctx)
	return nil
}

// editOwn is Edit for one of those. edits.one is held.
func (s *Service) editOwn(ctx context.Context, p *page, where Where, change Change, text string) error {
	s.edits.mu.Lock()
	at := slices.IndexFunc(s.edits.all, func(one edit) bool { return one.rule.Where == where })
	var now []Declaration
	var selector string
	if at >= 0 {
		now, selector = slices.Clone(s.edits.all[at].now), s.edits.all[at].rule.Selector
	}
	s.edits.mu.Unlock()
	if at < 0 {
		return errNoRule
	}
	if change.Line >= len(now) {
		return errNoLine
	}
	lines, err := declared(text)
	if err != nil {
		return err
	}
	if err := p.understood(ctx, selector, lines); err != nil {
		return err
	}
	for i := range lines {
		lines[i].Off = change.Off
	}
	if change.Line < 0 {
		now = append(now, lines...)
	} else {
		now = slices.Replace(now, change.Line, change.Line+1, lines...)
	}
	s.edits.mu.Lock()
	s.edits.all[at].now = now // Only whoever holds one adds or removes any.
	s.edits.mu.Unlock()
	s.apply(ctx)
	return nil
}

// apply gives every pane what isn't the site's own, as it should be now, and keeps it. edits.one is
// held.
func (s *Service) apply(ctx context.Context) {
	s.edits.keep()
	s.each(func(p *page) { s.adorn(ctx, p) })
	s.changed()
}

// adorn gives a pane's page the rules and the words that are the user's own.
func (s *Service) adorn(ctx context.Context, p *page) {
	p.dressing.Lock()
	defer p.dressing.Unlock()
	type item struct {
		ID     int             `json:"id"`
		Site   string          `json:"site"`
		CSS    string          `json:"css,omitempty"`
		Path   string          `json:"path,omitempty"`
		Wanted json.RawMessage `json:"wanted,omitempty"`
		From   string          `json:"from"`
		To     string          `json:"to"`
	}
	rules, words := []item{}, []item{}
	s.edits.mu.Lock()
	for _, one := range s.edits.all {
		switch {
		case one.words != nil:
			words = append(words, item{ID: one.id, Site: one.rule.Where.Site, Path: one.words.Path, Wanted: one.words.Wanted, From: one.from, To: one.to})
		case one.own():
			rules = append(rules, item{ID: one.id, Site: one.rule.Where.Site, CSS: one.css()})
		}
	}
	s.edits.mu.Unlock()
	var there []int
	if err := p.inWorld(ctx, "adorn", &there, rules, words); err != nil {
		return // It is given them when it loads again.
	}
	s.edits.has(p.id, there, true)
}

// has says which of them a pane's page has now: of the words, and of the rules if those are meant too.
func (e *edits) has(pane int, there []int, rules bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, one := range e.all {
		if one.words == nil && (!rules || !one.own()) {
			continue
		}
		if slices.Contains(there, one.id) {
			delete(one.missing, pane)
		} else {
			one.missing[pane] = true
		}
	}
}

// adorned reports whether there is anything of that.
func (e *edits) adorned() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return slices.ContainsFunc(e.all, func(one edit) bool { return one.words != nil || one.own() })
}

// ownOf has a rule that a page got from here be told as it was written. before is all that its sheet has
// before it.
func (e *edits) ownOf(before string) (Ruled, bool) {
	all := ownRule.FindAllStringSubmatch(before, -1)
	if len(all) == 0 {
		return Ruled{}, false
	}
	id, _ := strconv.Atoi(all[len(all)-1][1])
	e.mu.Lock()
	defer e.mu.Unlock()
	at := slices.IndexFunc(e.all, func(one edit) bool { return one.id == id && one.own() })
	if at < 0 {
		return Ruled{}, false
	}
	rule := e.all[at].rule
	rule.Declarations = slices.Clone(e.all[at].now)
	return rule, true
}

// phrase is what page.js says of the words of what is picked.
type phrase struct {
	Text    string          `json:"text"`
	Problem string          `json:"problem"`
	ID      int             `json:"id"` // Of the change, if they were changed already.
	Name    string          `json:"name"`
	Path    string          `json:"path"`
	Wanted  json.RawMessage `json:"wanted"`
}

func (s *Service) said(ctx context.Context, id int) (*page, phrase, error) {
	var got phrase
	page, err := s.page(id)
	if err != nil {
		return nil, got, err
	}
	if err := page.inWorld(ctx, "wordsOfPicked", &got); err != nil {
		return nil, got, err
	}
	if got.Problem != "" {
		return nil, got, errNoWords
	}
	return page, got, nil
}

// Words returns those of what is picked, as they are in one pane.
func (s *Service) Words(ctx context.Context, id int) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, describing)
	defer cancel()
	_, got, err := s.said(ctx, id)
	return got.Text, err
}

// Reword gives what is picked other words, in every pane that has it. They are only ever words, and
// never made into elements.
func (s *Service) Reword(ctx context.Context, id int, text string) error {
	if len(text) > mostWords {
		return errTooLong
	}
	ctx, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	page, got, err := s.said(ctx, id)
	if err != nil {
		return err
	}
	site, err := page.site(ctx)
	if err != nil {
		return errNoPage
	}
	text = strings.TrimSpace(text)
	s.edits.one.Lock()
	defer s.edits.one.Unlock()
	s.edits.mu.Lock()
	at := slices.IndexFunc(s.edits.all, func(one edit) bool { return one.words != nil && one.id == got.ID })
	if at < 0 {
		s.edits.last++
		at = len(s.edits.all)
		s.edits.all = append(s.edits.all, edit{
			id: s.edits.last, rule: Ruled{Where: Where{Site: site, Head: got.Name}, File: "the words", Around: []string{}, Selector: got.Name},
			from: got.Text, words: &wording{got.Path, got.Wanted}, missing: map[int]bool{},
		})
	}
	s.edits.all[at].to = text
	if s.edits.all[at].from == text {
		s.edits.all = slices.Delete(slices.Clone(s.edits.all), at, at+1) // They are what they were.
	}
	s.edits.mu.Unlock()
	s.apply(ctx)
	return nil
}
