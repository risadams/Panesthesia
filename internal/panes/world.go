package panes

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
)

// world names the place page.js runs in, apart from the page's own scripts.
const world = "panesthesia"

//go:embed page.js
var pageScript string

var (
	errNoWorld = errors.New("no page has opened in the pane")
	errStopped = errors.New("the page waits for an answer")
	errCrashed = errors.New("the page has crashed")
)

// inWorld calls a function of page.js in the pane's page, and reads what it returns, or promises,
// into result.
func (p *page) inWorld(ctx context.Context, function string, result any, arguments ...any) error {
	p.worldMu.Lock()
	place := p.world
	p.worldMu.Unlock()
	if place == "" {
		return errNoWorld
	}
	if p.where.crashed.Load() {
		return errCrashed
	}
	if p.stopped.Load() {
		return errStopped
	}
	quoted, err := json.Marshal(append([]any{}, arguments...)) // Never null.
	if err != nil {
		return err
	}
	var answer struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
		Fault *struct {
			Exception struct {
				Description string `json:"description"`
			} `json:"exception"`
		} `json:"exceptionDetails"`
	}
	err = p.Call(ctx, "Runtime.evaluate", map[string]any{
		"expression":      fmt.Sprintf("panesthesia.%s(...%s)", function, quoted),
		"uniqueContextId": place, "returnByValue": true, "awaitPromise": true,
	}, &answer)
	if err != nil {
		return err
	}
	if answer.Fault != nil {
		return fmt.Errorf("page.js: %s: %s", function, answer.Fault.Exception.Description)
	}
	return json.Unmarshal(answer.Result.Value, result)
}

// settleIn notes where page.js runs once that is there, and says whether it is new.
func (p *page) settleIn(params json.RawMessage) bool {
	var made struct {
		Context struct {
			Name   string `json:"name"`
			ID     string `json:"uniqueId"`
			Number int    `json:"id"`
			Of     struct {
				Frame string `json:"frameId"`
			} `json:"auxData"`
		} `json:"context"`
	}
	if json.Unmarshal(params, &made) != nil || made.Context.Name != world || made.Context.Of.Frame != p.Frame() {
		return false
	}
	p.worldMu.Lock()
	defer p.worldMu.Unlock()
	p.world, p.worldNumber = made.Context.ID, made.Context.Number
	return true
}

// prepare puts page.js into every page the pane will open, and listens to what it reports.
func (s *Service) prepare(ctx context.Context, p *page) error {
	p.hearSheets()
	p.On("Runtime.bindingCalled", func(params json.RawMessage) {
		var call struct {
			Payload string `json:"payload"`
		}
		var report struct {
			Copied   string          `json:"copied"`
			Scrolled json.RawMessage `json:"scrolled"`
			Asked    *Ask            `json:"asked"`
			Opened   bool            `json:"opened"` // Something is open in a frame.
			Tip      string          `json:"tip"`
			Tipped   bool            `json:"tipped"`
			Refused  bool            `json:"refused"` // The page wants a name and a password.
			Grown    bool            `json:"grown"`   // The tree of its elements is another.
			Styled   bool            `json:"styled"`  // The page has its stylesheets.
			Worded   []int           `json:"worded"`  // Which changed words it has, if those are others than before.
			Typing   *bool           `json:"typing"`  // A field that takes text was pressed, or left.
		}
		if json.Unmarshal(params, &call) != nil || json.Unmarshal([]byte(call.Payload), &report) != nil {
			return
		}
		if report.Copied != "" {
			s.known.Store(report.Copied)
		}
		// Panes that follow copy too, and theirs may differ.
		if report.Copied != "" && s.sync.leads(p.id) {
			s.say(func() { s.tell.Copied(report.Copied) })
		}
		if report.Asked != nil {
			s.asked(p, *report.Asked)
		}
		if report.Styled || report.Grown {
			s.say(func() { s.tell.Grown(p.id) })
			s.remark(p, true)
		}
		if report.Styled {
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), patient)
				defer cancel()
				s.reedit(ctx, p)
				s.repose(ctx, p)
			}()
		}
		if report.Worded != nil {
			s.edits.has(p.id, report.Worded, false)
			s.changed()
		}
		if report.Refused {
			s.signIn(p)
		}
		if report.Typing != nil {
			go s.typing(p, *report.Typing)
		}
		if report.Opened {
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), describing)
				defer cancel()
				var done bool
				_ = p.inWorld(ctx, "lookForOpened", &done)
			}()
		}
		if report.Tipped && s.sync.leads(p.id) {
			s.say(func() { s.tell.Tipped(Tip{p.id, report.Tip}) })
		}
		if len(report.Scrolled) > 0 && s.sync.follows(p.id) {
			s.follow(action{leader: p, event: Event{Kind: "scroll"}, target: report.Scrolled, scroller: scroller(report.Scrolled)})
		}
	})
	// Each page that opens has a new world. Frames have one too, and the page's own reaches into
	// those that it may.
	p.On("Runtime.executionContextCreated", func(params json.RawMessage) {
		if !p.settleIn(params) {
			return
		}
		s.arrived(p)
		s.lower(p)
		p.tellAgain()
		tried, adorned := s.styles.has(p.id), s.edits.adorned()
		if tried || adorned {
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), describing)
				defer cancel()
				if adorned {
					s.adorn(ctx, p)
				}
				if tried {
					_, _ = s.dress(ctx, p, 0)
				}
			}()
		}
		s.asked(p, Ask{}) // What an earlier page asked for is gone with it.
		if s.sync.leads(p.id) {
			s.say(func() { s.tell.Tipped(Tip{Pane: p.id}) })
		}
	})
	// The page has gone, and what it said goes with it.
	p.On("Runtime.executionContextsCleared", func(json.RawMessage) {
		s.console.loaded(p.id)
		s.logged()
	})
	// Without this none of these events are sent.
	if err := p.Call(ctx, "Runtime.enable", nil, nil); err != nil {
		return err
	}
	if err := p.Call(ctx, "Log.enable", nil, nil); err != nil {
		return err
	}
	if err := p.Call(ctx, watching.method, watching.params, nil); err != nil {
		return err
	}
	if err := p.Call(ctx, "Runtime.addBinding", map[string]any{"name": "report", "executionContextName": world}, nil); err != nil {
		return err
	}
	return p.Call(ctx, "Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": pageScript, "worldName": world}, nil)
}
