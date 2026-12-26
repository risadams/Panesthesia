package agent

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/risadams/panesthesia/internal/panes"
)

type answerIn struct {
	Note int    `json:"note" jsonschema:"the note's number"`
	Text string `json:"text" jsonschema:"the answer, in a few plain words, for the user"`
	Done bool   `json:"done,omitempty" jsonschema:"whether what the note asks for is done"`
}

// meaningTools are those with which the user shows the agent what is meant.
func (s *Service) meaningTools(server *mcp.Server) {
	yes, no := true, false
	mcp.AddTool(server, &mcp.Tool{
		Name: "picked", Annotations: &mcp.ToolAnnotations{Title: "See what is picked", ReadOnlyHint: true, OpenWorldHint: &yes},
		Description: "Tells what the user has picked in the inspector: the element, how large it is in each pane, and the page's own CSS rules for it with file and line. Call it when the user says \"this\" or \"the one I picked\".",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		return s.picked(ctx)
	})
	mcp.AddTool(server, &mcp.Tool{
		Name: "notes", Annotations: &mcp.ToolAnnotations{Title: "Read the notes", ReadOnlyHint: true, OpenWorldHint: &yes},
		Description: "Lists the notes that the user has left on elements of the pages, with what was answered and which are done.",
	}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, any, error) {
		id := s.begin("Read the notes")
		s.done(id, nil)
		return s.notes(), nil, nil
	})
	mcp.AddTool(server, &mcp.Tool{
		Name: "answer_note", Annotations: &mcp.ToolAnnotations{Title: "Answer a note", DestructiveHint: &no, OpenWorldHint: &no},
		Description: "Answers a note of the user's, and says whether what it asks for is done. The user sees the answer beside the note.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, in answerIn) (*mcp.CallToolResult, any, error) {
		return s.answerNote(in)
	})
}

func (s *Service) picked(ctx context.Context) (*mcp.CallToolResult, any, error) {
	all, _, err := s.pick(which{})
	if err == nil {
		all, err = s.waking(all)
	}
	if err != nil {
		return nil, nil, err
	}
	id := s.begin("Looked at what you picked")
	text := ""
	if err = s.leaveFor(ctx, all, false); err == nil {
		ctx, cancel := context.WithTimeout(ctx, taking)
		defer cancel()
		var ids []int
		for _, pane := range all {
			ids = append(ids, pane.ID)
		}
		var element panes.Element
		var words string
		var in []panes.PickedIn
		if element, words, in, err = s.panes.Picked(ctx, ids); err == nil {
			text = pickedText(all, element, words, in)
			err = s.still(all, look)
		}
		err = reasonOf(ctx, err)
	}
	s.done(id, err)
	if err != nil {
		return nil, nil, err
	}
	return say(fenced(text)), nil, nil
}

// shapeless says why a pane has nothing to show of an element, by the panes' names for it.
var shapeless = map[string]string{
	"missing": "it isn't there", "hidden": "it is there, and doesn't show", "frame": "it is in a frame of another site", "busy": "the page was too busy",
	"crashed": "the page has crashed", "asking": "the page waits for an answer",
}

func pickedText(all []panes.Pane, element panes.Element, words string, in []panes.PickedIn) string {
	var text strings.Builder
	text.WriteString(tidy(element.Name, 200))
	if words := tidy(words, 80); words != "" {
		fmt.Fprintf(&text, " “%s”", words)
	}
	if len(element.Path) > 0 {
		text.WriteString(", in " + tidy(strings.Join(element.Path, " > "), 500))
	}
	text.WriteString("\n\n")
	var rules []string // What applies, for the panes that have the same.
	by := map[string][]int{}
	var ids []int
	for _, one := range in {
		at := slices.IndexFunc(all, func(pane panes.Pane) bool { return pane.ID == one.Shape.Pane })
		if at < 0 {
			continue
		}
		ids = append(ids, one.Shape.Pane)
		text.WriteString(called(all[at]) + ": ")
		if one.Shape.Problem != "" {
			text.WriteString(shapeless[one.Shape.Problem] + "\n")
		} else {
			// Its box is in the pane's pixels, and a page that wasn't made for phones is shown smaller there.
			scale := one.Shape.Scale
			if scale <= 0 {
				scale = 1
			}
			round := func(value float64) float64 { return math.Round(value/scale*10) / 10 }
			fmt.Fprintf(&text, "%v by %v, margin %s, border %s, padding %s\n", round(one.Shape.Box.Width), round(one.Shape.Box.Height), sides(one.Shape.Margin), sides(one.Shape.Border), sides(one.Shape.Padding))
		}
		if len(one.Rules) == 0 {
			continue
		}
		var lines []string
		for _, rule := range one.Rules[:min(20, len(one.Rules))] {
			lines = append(lines, ruleText(rule))
		}
		if left := len(one.Rules) - 20; left > 0 {
			lines = append(lines, fmt.Sprintf("(and %d more)", left))
		}
		key := strings.Join(lines, "\n")
		if by[key] == nil {
			rules = append(rules, key)
		}
		by[key] = append(by[key], one.Shape.Pane)
	}
	for _, key := range rules {
		fmt.Fprintf(&text, "\nThe rules for it in %s, and the first wins:\n%s\n", among(by[key], ids), key)
	}
	return text.String()
}

// sides writes four sides as CSS does, in full.
func sides(all [4]float64) string {
	var each []string
	for _, side := range all {
		each = append(each, fmt.Sprint(math.Round(side*10)/10))
	}
	return strings.Join(each, " ")
}

func ruleText(rule panes.Ruled) string {
	var text strings.Builder
	text.WriteString(tidy(rule.File, 200))
	if rule.Line > 0 {
		fmt.Fprintf(&text, ":%d", rule.Line)
	}
	text.WriteString("  ")
	for _, around := range rule.Around {
		text.WriteString(tidy(around, 200) + " { ")
	}
	text.WriteString(tidy(rule.Selector, 300) + " { ")
	for _, line := range rule.Declarations {
		if !line.Off && !line.Wrong {
			text.WriteString(tidy(line.Name, 100) + ": " + tidy(line.Value, 300) + "; ")
		}
	}
	text.WriteString("}" + strings.Repeat(" }", len(rule.Around)))
	return text.String()
}

// notes tells what the user wrote as the user's words, and the rest as what a page may have had a hand in.
func (s *Service) notes() *mcp.CallToolResult {
	result := &mcp.CallToolResult{}
	add := func(text string) { result.Content = append(result.Content, &mcp.TextContent{Text: text}) }
	elsewhere := 0
	for _, note := range s.panes.Notes() {
		if !s.may(note.Site, look) {
			elsewhere++
			continue
		}
		about := tidy(note.Name, 200)
		if words := tidy(note.Words, 80); words != "" {
			about += fmt.Sprintf(" “%s”", words)
		}
		if len(note.In) > 0 {
			about += ", in " + tidy(strings.Join(note.In, " > "), 500)
		}
		state := "still to be done"
		if note.Done {
			state = "done"
		}
		about += fmt.Sprintf("\non %s%s", note.Site, tidy(note.Path, 300))
		var said []string
		for _, one := range note.Said {
			if one.By == "" {
				said = append(said, "The user wrote: "+one.Text)
			} else {
				about += fmt.Sprintf("\n%s answered: %s", tidy(one.By, 60), tidy(one.Text, 1000))
			}
		}
		add(fmt.Sprintf("Note %d, %s.\n%s\n%s", note.ID, state, strings.Join(said, "\n"), fenced(about)))
	}
	if elsewhere > 0 {
		add(fmt.Sprintf("There are %d more, on sites that aren't open or that the user hasn't allowed.", elsewhere))
	}
	if len(result.Content) == 0 {
		add("There are no notes. The user leaves them on what is picked in the inspector, under Build.")
	}
	return result
}

func (s *Service) answerNote(in answerIn) (*mcp.CallToolResult, any, error) {
	all := s.panes.Notes()
	at := slices.IndexFunc(all, func(note panes.LeftNote) bool { return note.ID == in.Note })
	if at < 0 || !s.may(all[at].Site, look) {
		return nil, nil, errors.New("there is no such note on a site that is open. \"notes\" lists those there are")
	}
	what := fmt.Sprintf("Answered note %d", in.Note)
	if in.Done {
		what = fmt.Sprintf("Said that note %d is done", in.Note)
	}
	id := s.begin(what)
	err := s.panes.AnswerNote(in.Note, s.State().Agent, in.Text, in.Done)
	s.done(id, err)
	if err != nil {
		return nil, nil, err
	}
	return say("The user sees it beside the note."), nil, nil
}
