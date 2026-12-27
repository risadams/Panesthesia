package agent

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/risadams/panesthesia/internal/panes"
)

type pressIn struct {
	Pane     int    `json:"pane,omitempty" jsonschema:"the pane to press in, or none for the first"`
	Selector string `json:"selector" jsonschema:"a CSS selector. The first thing it finds that shows is pressed"`
}

type typeIn struct {
	Pane     int    `json:"pane,omitempty" jsonschema:"the pane to type in, or none for the first"`
	Selector string `json:"selector" jsonschema:"a CSS selector for a field, or a drop-down"`
	Text     string `json:"text" jsonschema:"what to type, in place of what is there. In a drop-down, the words of the option. A date is written 2026-12-24"`
	Enter    bool   `json:"enter,omitempty" jsonschema:"whether to press Enter after it"`
}

type scrollIn struct {
	Pane     int    `json:"pane,omitempty" jsonschema:"the pane to scroll, or none for the first"`
	Selector string `json:"selector,omitempty" jsonschema:"a CSS selector for what to bring into sight"`
	To       string `json:"to,omitempty" jsonschema:"without a selector: top, bottom, or down or up by what fits in the pane"`
}

type addIn struct {
	Width   int     `json:"width" jsonschema:"in CSS pixels"`
	Height  int     `json:"height" jsonschema:"in CSS pixels"`
	Touch   bool    `json:"touch,omitempty" jsonschema:"whether it has a touch screen, as a phone does"`
	Scheme  string  `json:"scheme,omitempty" jsonschema:"light or dark, or none for the system's"`
	Motion  string  `json:"motion,omitempty" jsonschema:"reduce, or none for the system's"`
	Density float64 `json:"density,omitempty" jsonschema:"how many of its screen's pixels make one CSS pixel, from 1 to 4. Most phones have 3"`
}

type removeIn struct {
	Pane int `json:"pane" jsonschema:"the number of a pane that you added"`
}

type networkIn struct {
	which
	Wrong bool `json:"wrong,omitempty" jsonschema:"whether to list only the requests that failed"`
}

const (
	// mostPanes is how many panes there can be for an agent to add another. Each one is a page that runs.
	mostPanes = 12
	mostLines = 100 // How much of the console, or of the network, is told at once.
	reacts    = 10 * time.Second
)

// actingTools are the tools that do something, and those that tell how it went.
func (s *Service) actingTools(server *mcp.Server) {
	yes, no := true, false
	acts := func(title string) *mcp.ToolAnnotations {
		return &mcp.ToolAnnotations{Title: title, DestructiveHint: &yes, OpenWorldHint: &yes}
	}
	looks := func(title string) *mcp.ToolAnnotations {
		return &mcp.ToolAnnotations{Title: title, ReadOnlyHint: true, OpenWorldHint: &yes}
	}
	mcp.AddTool(server, &mcp.Tool{
		Name: "press", Annotations: acts("Press something"),
		Description: "Presses something on the page, as a mouse or a finger does. The panes that move together do the same, and you're told which couldn't. The user has to allow it once for each site. Never press what buys, sends or deletes something unless the user asked for that.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in pressIn) (*mcp.CallToolResult, any, error) {
		return s.act(ctx, in.Pane, "Pressed "+tidy(in.Selector, 100), func(ctx context.Context, id int, site string) (string, error) {
			got, err := s.panes.Press(ctx, id, site, in.Selector)
			return "Pressed " + spoken(got), err
		})
	})
	mcp.AddTool(server, &mcp.Tool{
		Name: "type", Annotations: acts("Type in a field"),
		Description: "Types in a field, in place of what is in it, or chooses in a drop-down or a picker. The panes that move together do the same. The user has to allow it once for each site. Never type a password, or anything else that is secret, unless the user gave it to you for this.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in typeIn) (*mcp.CallToolResult, any, error) {
		return s.act(ctx, in.Pane, "Typed in "+tidy(in.Selector, 100), func(ctx context.Context, id int, site string) (string, error) {
			got, err := s.panes.Type(ctx, id, site, in.Selector, in.Text, in.Enter)
			what := fmt.Sprintf("Typed “%s” in ", tidy(in.Text, 60))
			switch {
			case got.Kind == "secret":
				what = "Typed a password in "
			case got.Kind == "chosen":
				what = fmt.Sprintf("Chose “%s” in ", tidy(in.Text, 60))
			case in.Text == "":
				what = "Emptied "
			}
			what += spoken(got)
			if in.Enter {
				what += ", then pressed Enter"
			}
			return what, err
		})
	})
	mcp.AddTool(server, &mcp.Tool{
		Name: "scroll", Annotations: looks("Scroll the panes"),
		Description: "Scrolls the page in a pane. The panes that move together go along.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in scrollIn) (*mcp.CallToolResult, any, error) {
		return s.scroll(ctx, in)
	})
	mcp.AddTool(server, &mcp.Tool{
		Name: "add_pane", Annotations: &mcp.ToolAnnotations{Title: "Add a pane", DestructiveHint: &no, OpenWorldHint: &yes},
		Description: "Adds a pane of any size, on the page that the others are on.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in addIn) (*mcp.CallToolResult, any, error) {
		return s.add(ctx, in)
	})
	mcp.AddTool(server, &mcp.Tool{
		Name: "remove_pane", Annotations: &mcp.ToolAnnotations{Title: "Remove a pane", DestructiveHint: &no, OpenWorldHint: &no},
		Description: "Removes a pane that you added. The user's own stay.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in removeIn) (*mcp.CallToolResult, any, error) {
		return s.remove(ctx, in.Pane)
	})
	mcp.AddTool(server, &mcp.Tool{
		Name: "console", Annotations: looks("Read the console"),
		Description: "Lists what the pages have logged and what went wrong in their scripts since they loaded, and in which panes.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in which) (*mcp.CallToolResult, any, error) {
		return s.tell(ctx, in, "Read the console of ", s.console)
	})
	mcp.AddTool(server, &mcp.Tool{
		Name: "network", Annotations: looks("List the requests"),
		Description: "Lists what the pages have asked for since they loaded, and how it was answered. What comes after a ? in an address is left out, and headers and cookies are never told.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in networkIn) (*mcp.CallToolResult, any, error) {
		return s.tell(ctx, in.which, "Listed the requests of ", func(_ context.Context, ids []int) string { return s.network(ids, in.Wrong) })
	})
	mcp.AddTool(server, &mcp.Tool{
		Name: "check", Annotations: looks("Check the pages"),
		Description: "Looks for what is wrong with the pages: what makes them scroll sideways, faint text, things too small for a finger, fields and buttons without a name, pictures without an alt, headings that skip a level, roles and ARIA that are wrong, ids that lead nowhere, and a missing main part. For faint text it says the nearest colour that passes.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in which) (*mcp.CallToolResult, any, error) {
		return s.tell(ctx, in, "Checked ", s.check)
	})
}

// spoken names what was pressed or typed in, for the log.
func spoken(got panes.Handled) string {
	name := tidy(got.Name, 80)
	if words := tidy(got.Words, 80); words != "" {
		return fmt.Sprintf("%s “%s”", name, words)
	}
	return name
}

// one returns the pane that is asked for, or the first that is awake.
func (s *Service) one(id int) (panes.Pane, error) {
	in := which{}
	if id != 0 {
		in.Panes = []int{id}
	}
	picked, _, err := s.pick(in)
	if err == nil {
		picked, err = s.waking(picked)
	}
	if err != nil {
		return panes.Pane{}, err
	}
	return picked[0], nil
}

// act does something in a pane, once the user has allowed that on the site of every pane that does the
// same. It returns where the panes are after it.
func (s *Service) act(ctx context.Context, pane int, what string, how func(ctx context.Context, id int, site string) (string, error)) (*mcp.CallToolResult, any, error) {
	in, err := s.one(pane)
	if err != nil {
		return nil, nil, err
	}
	id := s.begin(what)
	said := what
	apart := map[int]string{}
	err = func() error {
		all, places := s.panes.Each()
		with := s.panes.With(in.ID)
		all = slices.DeleteFunc(all, func(pane panes.Pane) bool { return !slices.Contains(with, pane.ID) })
		if places[in.ID].Address == "" {
			return errors.New("nothing is open in that pane")
		}
		if err := s.leaveFor(ctx, all, true); err != nil {
			return err
		}
		// The user may have taken a while to answer, and the pages may have gone on meanwhile.
		if err := s.still(all, acts); err != nil {
			return err
		}
		_, places = s.panes.Each()
		s.remember()
		ctx, cancel := context.WithTimeout(ctx, taking)
		defer cancel()
		done, err := how(ctx, in.ID, panes.Site(places[in.ID].Address))
		if err != nil {
			return reasonOf(ctx, err)
		}
		said = done
		waiting, enough := context.WithTimeout(ctx, reacts)
		defer enough()
		apart = s.panes.Quiet(waiting)
		return reasonOf(ctx, nil)
	}()
	s.end(id, func(did *Did) { did.What = said })
	s.done(id, err)
	if err != nil {
		return nil, nil, err
	}
	var text strings.Builder
	text.WriteString(said + ".\n")
	all, _ := s.panes.Each()
	for _, pane := range all {
		if why := apart[pane.ID]; why != "" && pane.ID != in.ID {
			fmt.Fprintf(&text, "%s didn't do the same: %s.\n", called(pane), reasons[why])
		}
	}
	answer := say("Done. \"read\" or \"picture\" shows what came of it.\n" + fenced(text.String()+s.places()))
	if s.panes.Asking() {
		answer.Content = append(answer.Content, &mcp.TextContent{Text: "The page asks the user something, and waits for the answer."})
	}
	return answer, nil, nil
}

// reasons says why a pane didn't follow, by the panes' names for it.
var reasons = map[string]string{
	"missing": "it isn't there, or there is no telling which one it is", "hidden": "it is there, and doesn't show", "covered": "something covers it",
	"crowded": "something else is too near for a finger", "frame": "it is in a frame of another site", "busy": "the page was too busy",
	"asking": "the page waits for an answer", "away": "it can't be brought into sight", "download": "it would download a file", "window": "it would open a window",
	"picker": "it asks for files where they are, which panes don't give", "undropped": "nothing there takes a dropped file",
}

func (s *Service) scroll(ctx context.Context, in scrollIn) (*mcp.CallToolResult, any, error) {
	if in.Selector == "" && !slices.Contains([]string{"top", "bottom", "down", "up"}, in.To) {
		return nil, nil, errors.New("give a selector, or one of top, bottom, down and up")
	}
	pane, err := s.one(in.Pane)
	if err != nil {
		return nil, nil, err
	}
	where := in.To
	if in.Selector != "" {
		where = "to " + tidy(in.Selector, 100)
	}
	id := s.begin("Scrolled " + where)
	if err = s.leaveFor(ctx, []panes.Pane{pane}, false); err == nil {
		ctx, cancel := context.WithTimeout(ctx, taking)
		defer cancel()
		err = reasonOf(ctx, s.panes.Scroll(ctx, pane.ID, in.Selector, in.To))
	}
	s.done(id, err)
	if err != nil {
		return nil, nil, err
	}
	return say("Scrolled."), nil, nil
}

func (s *Service) add(ctx context.Context, in addIn) (*mcp.CallToolResult, any, error) {
	all, _ := s.panes.Each()
	if len(all) >= mostPanes {
		return nil, nil, fmt.Errorf("there are %d panes already. Remove one that you added first", len(all))
	}
	if slices.ContainsFunc(all, func(pane panes.Pane) bool { return s.panes.Sleeps(pane.ID) }) {
		return nil, nil, errors.New("the user focuses on one pane. Wait until every pane is shown")
	}
	id := s.begin(fmt.Sprintf("Added a pane at %d by %d", in.Width, in.Height))
	pane, err := s.panes.Add(ctx, panes.Pane{Width: in.Width, Height: in.Height, Touch: in.Touch, Scheme: in.Scheme, Motion: in.Motion, Density: in.Density})
	if err = reasonOf(ctx, err); err == nil {
		s.mu.Lock()
		s.added[pane.ID] = true
		s.mu.Unlock()
		s.panes.Rearranged()
		waiting, enough := context.WithTimeout(ctx, reacts)
		defer enough()
		_ = s.panes.Quiet(waiting)
	}
	s.done(id, err)
	if err != nil {
		return nil, nil, err
	}
	return say(fmt.Sprintf("It is pane %d.\n%s", pane.ID, s.list())), nil, nil
}

func (s *Service) remove(ctx context.Context, pane int) (*mcp.CallToolResult, any, error) {
	s.mu.Lock()
	own := s.added[pane]
	s.mu.Unlock()
	if !own {
		return nil, nil, errors.New("you didn't add that pane, so it is the user's to remove")
	}
	id := s.begin(fmt.Sprintf("Removed pane %d, which it had added", pane))
	err := reasonOf(ctx, s.panes.Remove(ctx, pane))
	if err == nil {
		s.mu.Lock()
		delete(s.added, pane)
		s.mu.Unlock()
		s.panes.Rearranged()
	}
	s.done(id, err)
	if err != nil {
		return nil, nil, err
	}
	return say("It is gone.\n" + s.list()), nil, nil
}

// tell returns something about the panes that are asked for and awake, once the user has allowed it.
func (s *Service) tell(ctx context.Context, in which, what string, how func(context.Context, []int) string) (*mcp.CallToolResult, any, error) {
	picked, where, err := s.pick(in)
	if err == nil {
		picked, err = s.waking(picked)
	}
	if err != nil {
		return nil, nil, err
	}
	id := s.begin(what + where)
	text := ""
	if err = s.leaveFor(ctx, picked, false); err == nil {
		ctx, cancel := context.WithTimeout(ctx, taking)
		defer cancel()
		var ids []int
		for _, pane := range picked {
			ids = append(ids, pane.ID)
		}
		text = how(ctx, ids)
		if err = reasonOf(ctx, ctx.Err()); err == nil {
			err = s.still(picked, look)
		}
	}
	s.done(id, err)
	if err != nil {
		return nil, nil, err
	}
	return say(fenced(text)), nil, nil
}

// among names the panes of a list that were asked for, or returns nothing if none were.
func among(ids, asked []int) string {
	var names []string
	for _, id := range slices.Sorted(slices.Values(ids)) {
		if slices.Contains(asked, id) {
			names = append(names, fmt.Sprint(id))
		}
	}
	switch len(names) {
	case 0:
		return ""
	case 1:
		return "pane " + names[0]
	}
	return "panes " + strings.Join(names, ", ")
}

// latest returns the last lines there is room for, and says how many there were before.
func latest(lines []string, none string) string {
	if len(lines) == 0 {
		return none
	}
	if left := len(lines) - mostLines; left > 0 {
		return fmt.Sprintf("(There were %d before these.)\n%s", left, strings.Join(lines[left:], "\n"))
	}
	return strings.Join(lines, "\n")
}

func (s *Service) console(_ context.Context, asked []int) string {
	var lines []string
	for _, line := range s.panes.Console() {
		// The same line can say something else in another pane.
		var texts []string
		ids, times := map[string][]int{}, map[string]int{}
		for _, said := range line.Said {
			if !slices.Contains(asked, said.Pane) {
				continue
			}
			text := cmp.Or(said.Text, line.Text)
			if ids[text] == nil {
				texts = append(texts, text)
			}
			ids[text] = append(ids[text], said.Pane)
			times[text] = max(times[text], said.Times)
		}
		for _, said := range texts {
			text := fmt.Sprintf("%s in %s: %s", line.Kind, among(ids[said], asked), tidy(said, 500))
			if line.Where != "" {
				text += " (" + tidy(line.Where, 200) + ")"
			}
			if times[said] > 1 {
				text += fmt.Sprintf(", %d times", times[said])
			}
			lines = append(lines, text)
		}
	}
	return latest(lines, "The pages have said nothing.")
}

// bare is an address without what may be secret in it.
func bare(address string) string {
	parsed, err := url.Parse(address)
	if err != nil {
		return "an address that makes no sense"
	}
	if parsed.Host == "" {
		return parsed.Scheme + ":" // What follows is the content itself.
	}
	asked := parsed.RawQuery != ""
	parsed.RawQuery, parsed.Fragment, parsed.User = "", "", nil
	text := tidy(parsed.String(), 300)
	if asked {
		text += "?…"
	}
	return text
}

func (s *Service) network(asked []int, wrong bool) string {
	var lines []string
	for _, request := range s.panes.Requests() {
		// Panes that got the same are told of together.
		var answers []string
		by := map[string][]int{}
		for _, got := range request.By {
			failed := got.State == "failed" || got.Status >= 400
			if !slices.Contains(asked, got.Pane) || wrong && !failed {
				continue
			}
			answer := "waiting"
			switch {
			case got.Status > 0 && (got.State != "failed" || got.Status >= 400):
				answer = fmt.Sprint(got.Status)
			case got.State == "failed":
				answer = "failed, " + tidy(got.Why, 100)
			case got.State != "waiting":
				answer = "done"
			}
			if by[answer] == nil {
				answers = append(answers, answer)
			}
			by[answer] = append(by[answer], got.Pane)
		}
		if len(answers) == 0 {
			continue
		}
		for i, answer := range answers {
			answers[i] = answer + " in " + among(by[answer], asked)
		}
		lines = append(lines, fmt.Sprintf("%s %s (%s): %s", tidy(request.Method, 20), bare(request.Address), strings.ToLower(tidy(request.Kind, 30)), strings.Join(answers, "; ")))
	}
	if wrong {
		return latest(lines, "No request went wrong.")
	}
	return latest(lines, "The pages have asked for nothing.")
}

// wrongs says what a finding means, by the panes' names for it. The first are the worst. What an
// attribute is about comes after its name.
var wrongs = []struct {
	kind string
	says func(a, b float64, what string) string
}{
	{"wide", func(a, b float64, _ string) string {
		return fmt.Sprintf("makes the page scroll sideways: it is %v wide, and there is room for %v", a, b)
	}},
	{"faint", func(a, b float64, what string) string {
		says := fmt.Sprintf("is too faint: its contrast is %v:1, and it needs %v:1", a, b)
		if what != "" {
			says += ", which " + what + " would have"
		}
		return says
	}},
	{"field", func(_, _ float64, _ string) string { return "is a field without a label" }},
	{"nameless", func(_, _ float64, _ string) string { return "has no name that a screen reader could say" }},
	{"picture", func(_, _ float64, _ string) string { return "is a picture without an alt" }},
	{"small", func(a, b float64, _ string) string { return fmt.Sprintf("is small for a finger: %v by %v", a, b) }},
	{"heading", func(a, b float64, _ string) string {
		if b == 0 {
			return fmt.Sprintf("is the first heading, and an h%v", a)
		}
		return fmt.Sprintf("is an h%v that comes after an h%v", a, b)
	}},
	{"empty", func(a, _ float64, _ string) string { return fmt.Sprintf("is an h%v without words", a) }},
	{"lang", func(_, _ float64, _ string) string { return "doesn't say what language the page is in" }},
	{"order", func(a, _ float64, _ string) string {
		return fmt.Sprintf("jumps the order of Tab, with a tabindex of %v", a)
	}},
	{"role", func(_, _ float64, what string) string {
		return fmt.Sprintf("has a role that doesn't exist: %q", tidy(what, 60))
	}},
	{"aria", func(_, _ float64, what string) string {
		return fmt.Sprintf("has an attribute that doesn't exist: %s", tidy(what, 60))
	}},
	{"unfit", func(_, _ float64, what string) string {
		name, role, _ := strings.Cut(what, " ")
		if role == "generic" {
			return fmt.Sprintf("has %s, which does nothing on an element without a role", name)
		}
		return fmt.Sprintf("has %s, which does nothing for its role, %s", name, role)
	}},
	{"needs", func(_, _ float64, what string) string {
		name, role, _ := strings.Cut(what, " ")
		return fmt.Sprintf("has the role %s, and that needs %s", role, name)
	}},
	{"lost", func(_, _ float64, what string) string {
		name, id, _ := strings.Cut(what, " ")
		return fmt.Sprintf("has %s=%q, and nothing on the page has that id", name, tidy(id, 60))
	}},
	{"main", func(a, _ float64, _ string) string {
		if a == 0 {
			return "has no main part, so nobody can skip to it"
		}
		return fmt.Sprintf("is one of %v main parts, and a page has one", a)
	}},
}

func (s *Service) check(ctx context.Context, asked []int) string {
	var text strings.Builder
	all := s.panes.Check(ctx)
	for _, wrong := range wrongs {
		var lines []string // Those of one kind, each once.
		by := map[string][]int{}
		for _, one := range all {
			if !slices.Contains(asked, one.Pane) {
				continue
			}
			for _, finding := range one.Findings {
				if finding.Kind != wrong.kind {
					continue
				}
				line := tidy(finding.Name, 100)
				if words := tidy(finding.Text, 80); words != "" {
					line += fmt.Sprintf(" “%s”", words)
				}
				line += " " + wrong.says(finding.A, finding.B, finding.What)
				if !finding.Bad {
					line += " (worth a look, and not a fault as such)"
				}
				if by[line] == nil {
					lines = append(lines, line)
				}
				if !slices.Contains(by[line], one.Pane) {
					by[line] = append(by[line], one.Pane)
				}
			}
		}
		const some = 25
		for _, line := range lines[:min(some, len(lines))] {
			fmt.Fprintf(&text, "%s, in %s\n", line, among(by[line], asked))
		}
		if left := len(lines) - some; left > 0 {
			fmt.Fprintf(&text, "(and %d more like these)\n", left)
		}
	}
	if text.Len() == 0 {
		text.WriteString("Nothing was found. That doesn't mean that nothing is wrong.\n")
	}
	for _, one := range all {
		if !slices.Contains(asked, one.Pane) {
			continue
		}
		if one.Problem != "" {
			fmt.Fprintf(&text, "Pane %d couldn't be looked at.\n", one.Pane)
		}
		var not []string // What wasn't looked at.
		if one.Unsure > 0 {
			not = append(not, fmt.Sprintf("texts over a picture or an effect: %d", one.Unsure))
		}
		if one.Apart > 0 {
			not = append(not, fmt.Sprintf("frames from other sites: %d", one.Apart))
		}
		if one.Left > 0 {
			not = append(not, fmt.Sprintf("findings there was no room for: %d", one.Left))
		}
		if len(not) > 0 {
			fmt.Fprintf(&text, "Pane %d, not judged: %s.\n", one.Pane, strings.Join(not, ", "))
		}
	}
	return text.String()
}
