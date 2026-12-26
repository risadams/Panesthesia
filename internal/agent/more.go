package agent

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/risadams/panesthesia/internal/panes"
)

type fillIn struct {
	Pane int    `json:"pane,omitempty" jsonschema:"the pane to fill the form in, or none for the first"`
	With string `json:"with,omitempty" jsonschema:"right, awkward for what is right but long and odd, wrong for mistakes, or empty to take it all out. None is right"`
}

// setIn has a pointer where nothing given and nothing at all are two things.
type setIn struct {
	Pane     int      `json:"pane" jsonschema:"the pane's number"`
	Why      string   `json:"why" jsonschema:"what it is for, in a few plain words, for the user"`
	Width    *int     `json:"width,omitempty" jsonschema:"in CSS pixels"`
	Height   *int     `json:"height,omitempty" jsonschema:"in CSS pixels"`
	Touch    *bool    `json:"touch,omitempty" jsonschema:"whether it has a touch screen, as a phone does"`
	Density  *float64 `json:"density,omitempty" jsonschema:"how many of its screen's pixels make one CSS pixel, from 1 to 4"`
	Scheme   *string  `json:"scheme,omitempty" jsonschema:"light or dark, or empty for the system's"`
	Motion   *string  `json:"motion,omitempty" jsonschema:"reduce or no-preference, or empty for the system's"`
	Contrast *string  `json:"contrast,omitempty" jsonschema:"more or less, or empty for the system's"`
	Forced   *bool    `json:"forced,omitempty" jsonschema:"whether it has a few colours of its own in place of the page's"`
	Print    *bool    `json:"print,omitempty" jsonschema:"whether the page is laid out as it would be printed"`
	RTL      *bool    `json:"rtl,omitempty" jsonschema:"whether the page is laid out from right to left"`
	Language *string  `json:"language,omitempty" jsonschema:"such as ar-EG, or empty for the computer's"`
	Zone     *string  `json:"zone,omitempty" jsonschema:"a time zone such as Africa/Cairo, or empty for the computer's"`
	Network  *string  `json:"network,omitempty" jsonschema:"fair, slow, slower or none, or empty for the computer's own"`
	Slowed   *int     `json:"slowed,omitempty" jsonschema:"how many times slower its processor is, up to 20, or 0 for as it is"`
}

type waitIn struct {
	which
	Selector string `json:"selector,omitempty" jsonschema:"a CSS selector for what to wait for"`
	Text     string `json:"text,omitempty" jsonschema:"words to wait for, in what the selector finds, or anywhere without one"`
	Gone     bool   `json:"gone,omitempty" jsonschema:"whether to wait until it no longer shows"`
	Seconds  int    `json:"seconds,omitempty" jsonschema:"how long to wait at most, up to 45. None is 10"`
}

const (
	longestWait = 45
	usualWait   = 10
	followsMost = 40               // How many links are followed at once.
	following   = 4                // And of those, together.
	followingIn = 50 * time.Second // For all of them. taking is a little longer.
)

// moreTools are the tools for what the user would otherwise be asked to do.
func (s *Service) moreTools(server *mcp.Server) {
	yes, no := true, false
	looks := func(title string) *mcp.ToolAnnotations {
		return &mcp.ToolAnnotations{Title: title, ReadOnlyHint: true, OpenWorldHint: &yes}
	}
	mcp.AddTool(server, &mcp.Tool{
		Name: "fill", Annotations: &mcp.ToolAnnotations{Title: "Fill in a form", DestructiveHint: &yes, OpenWorldHint: &yes},
		Description: "Fills in the form that has focus, or the largest one, with test data, in the panes that move together. Nothing is sent. File fields are left as they are. The user has to allow it once for each site, as for typing.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in fillIn) (*mcp.CallToolResult, any, error) {
		return s.fill(ctx, in)
	})
	mcp.AddTool(server, &mcp.Tool{
		Name: "set_pane", Annotations: &mcp.ToolAnnotations{Title: "Change a pane's settings", DestructiveHint: &no, OpenWorldHint: &yes},
		Description: "Changes what a pane is: its size, touch, colour scheme, motion, language, network and so on. What you leave out stays. The page may load again. It returns a number, which \"undo\" takes, and the user can undo it too.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in setIn) (*mcp.CallToolResult, any, error) {
		return s.set(ctx, in)
	})
	mcp.AddTool(server, &mcp.Tool{
		Name: "wait", Annotations: looks("Wait for something"),
		Description: "Waits until something shows in the panes, or no longer does: an element, some words, or both. Use it after a press that loads something, in place of looking again and again.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in waitIn) (*mcp.CallToolResult, any, error) {
		return s.wait(ctx, in)
	})
	mcp.AddTool(server, &mcp.Tool{
		Name: "links", Annotations: looks("Follow the links"),
		Description: "Asks for the page behind each link, without the user's cookies, and lists those that lead nowhere. Only links to sites that you may look at are followed.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in which) (*mcp.CallToolResult, any, error) {
		return s.tell(ctx, in, "Followed the links of ", s.links)
	})
}

func (s *Service) fill(ctx context.Context, in fillIn) (*mcp.CallToolResult, any, error) {
	with := in.With
	if with == "" {
		with = "right"
	}
	names := map[string]string{"right": "with test data", "awkward": "with long and odd test data", "wrong": "with mistakes"}
	what := "Filled a form in " + names[with]
	if with == "empty" {
		what = "Emptied a form"
	} else if names[with] == "" {
		return nil, nil, errors.New("fill it with one of right, awkward, wrong and empty")
	}
	return s.act(ctx, in.Pane, what, func(ctx context.Context, id int, _ string) (string, error) {
		filled, err := s.panes.Fill(ctx, id, with)
		if err != nil {
			return "", err
		}
		text := fmt.Sprintf("%s: %d fields in %d panes", what, filled.Fields, filled.Panes)
		if len(filled.Refused) > 0 {
			var refused []string
			for _, name := range filled.Refused {
				refused = append(refused, tidy(name, 60))
			}
			text += ". The page doesn't accept " + strings.Join(refused, ", ")
		}
		if filled.Files > 0 {
			text += fmt.Sprintf(". Left alone, because they want a file: %d", filled.Files)
		}
		return text, nil
	})
}

// turned is one setting of a pane that the agent changed. Undoing it leaves alone what was changed since.
type turned struct {
	field    string // Of a panes.Pane.
	was, now any
}

func (s *Service) set(ctx context.Context, in setIn) (*mcp.CallToolResult, any, error) {
	if _, err := s.one(in.Pane); err != nil || in.Pane == 0 {
		return nil, nil, errors.Join(err, errors.New("name a pane that is awake. \"panes\" lists them"))
	}
	pane, there := s.panes.Pane(in.Pane)
	if !there {
		return nil, nil, errors.New("there is no such pane")
	}
	var changed []turned
	var says []string
	to, given := reflect.ValueOf(&pane).Elem(), reflect.ValueOf(in)
	for i := range given.NumField() {
		field := given.Type().Field(i)
		if field.Type.Kind() != reflect.Pointer || given.Field(i).IsNil() {
			continue
		}
		was, now := to.FieldByName(field.Name), given.Field(i).Elem()
		if was.Interface() == now.Interface() {
			continue
		}
		changed = append(changed, turned{field.Name, was.Interface(), now.Interface()})
		was.Set(now)
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		says = append(says, fmt.Sprintf("%s %s", name, setting(now.Interface())))
	}
	if len(changed) == 0 {
		return nil, nil, errors.New("the pane is like that already")
	}
	id := s.begin(fmt.Sprintf("Changed pane %d: %s", in.Pane, strings.Join(says, ", ")))
	err := func() error {
		// It shows the page in another way, which is no more than looking at it.
		if err := s.leaveFor(ctx, []panes.Pane{pane}, false); err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(ctx, taking)
		defer cancel()
		if err := s.panes.Change(ctx, pane); err != nil {
			return reasonOf(ctx, err)
		}
		s.panes.Rearranged()
		waiting, enough := context.WithTimeout(ctx, reacts)
		defer enough()
		s.panes.Settle(waiting)
		return nil
	}()
	if err != nil {
		s.done(id, err)
		return nil, nil, err
	}
	s.end(id, func(did *Did) {
		did.State, did.Why, did.pane, did.turned = "tried", tidy(in.Why, 200), in.Pane, changed
	})
	return say(fmt.Sprintf("This is change %d.\n%s", id, s.list())), nil, nil
}

// setting says what a setting is now.
func setting(value any) string {
	switch value := value.(type) {
	case bool:
		if value {
			return "on"
		}
		return "off"
	case string:
		if value == "" {
			return "as the computer has it"
		}
		return tidy(value, 60)
	}
	return fmt.Sprint(value)
}

// unset puts a pane's settings back, but for those that are no longer as the agent made them.
func (s *Service) unset(ctx context.Context, id, pane int, changed []turned) error {
	now, there := s.panes.Pane(pane)
	if !there {
		return nil // It was removed, and its settings with it.
	}
	before := now
	to := reflect.ValueOf(&now).Elem()
	s.change(func() {
		for _, one := range changed {
			if to.FieldByName(one.field).Interface() == one.now {
				to.FieldByName(one.field).Set(reflect.ValueOf(one.was))
				continue
			}
			// If the agent changed it again later, undoing that leads back to before this.
			for i := range s.state.Did {
				if did := &s.state.Did[i]; did.ID > id && did.pane == pane && did.State != "undone" {
					if at := slices.IndexFunc(did.turned, func(later turned) bool { return later.field == one.field && later.was == one.now }); at >= 0 {
						did.turned = slices.Clone(did.turned)
						did.turned[at].was = one.was
						break
					}
				}
			}
		}
	})
	if now == before {
		return nil
	}
	if err := s.panes.Change(ctx, now); err != nil {
		return err
	}
	s.panes.Rearranged()
	return nil
}

func (s *Service) wait(ctx context.Context, in waitIn) (*mcp.CallToolResult, any, error) {
	if in.Selector == "" && in.Text == "" {
		return nil, nil, errors.New("give a selector, or words, or both")
	}
	picked, where, err := s.pick(in.which)
	if err == nil {
		picked, err = s.waking(picked)
	}
	if err != nil {
		return nil, nil, err
	}
	seconds := in.Seconds
	if seconds <= 0 {
		seconds = usualWait
	}
	seconds = min(seconds, longestWait)
	what := tidy(in.Selector, 100)
	if in.Text != "" {
		what = strings.TrimSpace(what + " “" + tidy(in.Text, 60) + "”")
	}
	if in.Gone {
		what += " to go"
	}
	id := s.begin(fmt.Sprintf("Waited for %s in %s", what, where))
	var text strings.Builder
	err = func() error {
		if err := s.leaveFor(ctx, picked, false); err != nil {
			return err
		}
		limited, cancel := context.WithTimeout(ctx, time.Duration(seconds)*time.Second)
		defer cancel()
		came := make([]error, len(picked))
		var all sync.WaitGroup
		for i, pane := range picked {
			all.Go(func() { came[i] = s.panes.Wait(limited, pane.ID, in.Selector, in.Text, in.Gone) })
		}
		all.Wait()
		if ctx.Err() != nil {
			return context.Cause(ctx)
		}
		if err := s.still(picked, look); err != nil {
			return err // Whether it is there is something of that page's as well.
		}
		missed := 0
		for i, pane := range picked {
			switch {
			case came[i] == nil && in.Gone:
				fmt.Fprintf(&text, "%s: it is gone\n", called(pane))
			case came[i] == nil:
				fmt.Fprintf(&text, "%s: it is there\n", called(pane))
			case errors.Is(came[i], context.DeadlineExceeded):
				missed++
				fmt.Fprintf(&text, "%s: not after %d seconds\n", called(pane), seconds)
			default:
				missed++
				fmt.Fprintf(&text, "%s: %v\n", called(pane), came[i])
			}
		}
		if missed == len(picked) {
			return errors.New("it never happened:\n" + strings.TrimSpace(text.String()))
		}
		return nil
	}()
	s.done(id, err)
	if err != nil {
		return nil, nil, err
	}
	return say(text.String()), nil, nil
}

func (s *Service) links(ctx context.Context, asked []int) string {
	type goes struct {
		link panes.Link
		in   []int
	}
	var all []*goes
	by := map[string]*goes{}
	for _, one := range s.panes.Links(ctx) {
		if !slices.Contains(asked, one.Pane) {
			continue
		}
		for _, link := range one.Links {
			key := link.Problem + " " + link.Address
			if by[key] == nil {
				by[key] = &goes{link: link}
				all = append(all, by[key])
			}
			by[key].in = append(by[key].in, one.Pane)
		}
	}
	var text strings.Builder
	about := func(one *goes) string {
		name := tidy(one.link.Name, 100)
		if words := tidy(one.link.Text, 80); words != "" {
			name += fmt.Sprintf(" “%s”", words)
		}
		return name + ", in " + among(one.in, asked)
	}
	var tried []*goes
	elsewhere, left := map[string]int{}, 0
	for _, one := range all {
		site := panes.Site(one.link.Address)
		switch {
		case one.link.Problem == "part":
			fmt.Fprintf(&text, "%s leads to a part of the page that isn't there\n", about(one))
		case one.link.Problem != "":
			fmt.Fprintf(&text, "%s leads to %q, which is no address\n", about(one), tidy(one.link.Address, 200))
		// An address can carry what was read, so none is asked for that the agent couldn't open.
		case !s.may(site, look):
			elsewhere[site]++
		case len(tried) == followsMost:
			left++
		default:
			tried = append(tried, one)
		}
	}
	came := make([]string, len(tried))
	limited, cancel := context.WithTimeout(ctx, followingIn)
	defer cancel()
	room := make(chan struct{}, following)
	var each sync.WaitGroup
	for i, one := range tried {
		each.Go(func() {
			room <- struct{}{}
			defer func() { <-room }()
			got, err := s.panes.Follow(limited, one.link.Address)
			switch {
			case err != nil:
				came[i] = "wasn't followed, because there was no time left"
			case got.Problem != "":
				came[i] = unfollowed[got.Problem]
			case got.Status >= 400:
				came[i] = fmt.Sprintf("answers with %d", got.Status)
			}
		})
	}
	each.Wait()
	fine := 0
	for i, one := range tried {
		if came[i] == "" {
			fine++
			continue
		}
		fmt.Fprintf(&text, "%s: %s %s\n", about(one), bare(one.link.Address), came[i])
	}
	fmt.Fprintf(&text, "Links that lead somewhere: %d.\n", fine)
	if left > 0 {
		fmt.Fprintf(&text, "Links there was no room for: %d.\n", left)
	}
	for _, site := range sorted(elsewhere) {
		fmt.Fprintf(&text, "Not followed, because the user hasn't allowed %s: %d.\n", spelled(tidy(site, 200)), elsewhere[site])
	}
	return text.String()
}

// unfollowed says what became of a link, by the panes' names for it.
var unfollowed = map[string]string{
	"nowhere": "is on a site that doesn't exist", "certificate": "has a certificate that isn't to be trusted", "slow": "didn't answer in time", "unreachable": "can't be reached",
}

func sorted(all map[string]int) []string {
	var names []string
	for name := range all {
		names = append(names, name)
	}
	slices.Sort(names)
	return names[:min(20, len(names))]
}
