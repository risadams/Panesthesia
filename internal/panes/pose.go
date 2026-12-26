package panes

import (
	"context"
	"errors"
	"slices"
	"sync"

	"github.com/risadams/panesthesia/internal/chromium"
)

// poses is how what is picked is held, such as hovered, whatever the pointer does.
type poses struct {
	mu     sync.Mutex
	states []string
}

// posed is a second line to a pane's page. What is held over it is let go of when it ends, and so
// nothing else has to be put back.
type posed struct {
	mu     sync.Mutex // Held while one is made or ended.
	beside *chromium.Page
}

// What each of them has the element be, and what it is in. A pointer is over all of that.
var posing = map[string]struct{ self, around []string }{
	"hover":         {[]string{"hover"}, []string{"hover"}},
	"active":        {[]string{"active", "hover"}, []string{"active", "hover"}},
	"focus":         {[]string{"focus", "focus-within"}, []string{"focus-within"}},
	"focus-visible": {[]string{"focus", "focus-visible", "focus-within"}, []string{"focus-within"}},
	"visited":       {}, // Only links are.
}

var errNoPose = errors.New("an element can't be held that way")

// HoldAs holds what is picked in every pane: as "hover", "focus", "focus-visible", "active" or
// "visited", or several of them. None lets go of it, and so does picking something else.
func (s *Service) HoldAs(ctx context.Context, states []string) error {
	for _, state := range states {
		if _, there := posing[state]; !there {
			return errNoPose
		}
	}
	if wanted, _ := s.picking(); wanted == nil {
		return errUnpicked
	}
	s.poses.mu.Lock()
	s.poses.states = slices.Clone(states)
	s.poses.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	var mu sync.Mutex
	var first error
	s.each(func(p *page) {
		if err := s.pose(ctx, p); err != nil {
			mu.Lock()
			defer mu.Unlock()
			first = errors.Join(first, err)
		}
	})
	return first
}

// letGo ends it in every pane.
func (s *Service) letGo() {
	s.poses.mu.Lock()
	held := len(s.poses.states) > 0
	s.poses.states = nil
	s.poses.mu.Unlock()
	if !held {
		return
	}
	for _, id := range s.ids() {
		if page, err := s.page(id); err == nil {
			page.posed.mu.Lock()
			page.posed.end()
			page.posed.mu.Unlock()
		}
	}
}

func (p *posed) end() {
	if p.beside != nil {
		p.beside.Leave()
		p.beside = nil
	}
}

// repose holds it in a page that has loaded again, or has woken.
func (s *Service) repose(ctx context.Context, p *page) {
	s.poses.mu.Lock()
	held := len(s.poses.states) > 0
	s.poses.mu.Unlock()
	wanted, _ := s.picking()
	if !held || wanted == nil {
		return
	}
	p.shape(ctx, wanted, true, false) // The page has to have found it.
	_ = s.pose(ctx, p)
}

// pose has a pane's page hold it as it should be now.
func (s *Service) pose(ctx context.Context, p *page) error {
	p.posed.mu.Lock()
	defer p.posed.mu.Unlock()
	p.posed.end()
	s.poses.mu.Lock()
	states := s.poses.states
	s.poses.mu.Unlock()
	if len(states) == 0 || p.where.crashed.Load() || p.stopped.Load() {
		return nil
	}
	p.worldMu.Lock()
	world := p.world
	p.worldMu.Unlock()
	beside, err := p.Beside(ctx)
	if err != nil {
		return err
	}
	p.posed.beside = beside
	for _, method := range []string{"DOM.enable", "CSS.enable"} {
		if err := beside.Call(ctx, method, nil, nil); err != nil {
			return err
		}
	}
	if err := beside.Call(ctx, "DOM.getDocument", map[string]any{"depth": 0}, nil); err != nil {
		return err
	}
	type found struct {
		Result struct {
			Object string `json:"objectId"`
			Value  bool   `json:"value"`
		} `json:"result"`
	}
	var at found
	if err := beside.Call(ctx, "Runtime.evaluate", map[string]any{
		"expression": "panesthesia.thePicked()", "uniqueContextId": world, "objectGroup": "posed",
	}, &at); err != nil {
		return err
	}
	defer func() { _ = beside.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": "posed"}) }()
	call := func(function string, value bool) (found, error) {
		var got found
		err := beside.Call(ctx, "Runtime.callFunctionOn", map[string]any{
			"functionDeclaration": function, "objectId": at.Result.Object, "objectGroup": "posed", "returnByValue": value,
		}, &got)
		return got, err
	}
	for self := true; at.Result.Object != ""; self = false {
		var forced []string
		for _, state := range states {
			if state == "visited" {
				if link, err := call("function () { return this.matches(':any-link') }", true); err != nil {
					return err
				} else if link.Result.Value {
					forced = append(forced, state)
				}
				continue
			}
			if self {
				forced = append(forced, posing[state].self...)
			} else {
				forced = append(forced, posing[state].around...)
			}
		}
		slices.Sort(forced)
		if forced = slices.Compact(forced); len(forced) > 0 {
			var node struct {
				ID int `json:"nodeId"`
			}
			if err := beside.Call(ctx, "DOM.requestNode", map[string]any{"objectId": at.Result.Object}, &node); err != nil {
				return err
			}
			if err := beside.Call(ctx, "CSS.forcePseudoState", map[string]any{"nodeId": node.ID, "forcedPseudoClasses": forced}, nil); err != nil {
				return err
			}
		}
		// Out of a shadow root and out of a frame, too.
		if at, err = call("function () { return this.parentElement ?? this.getRootNode().host ?? this.ownerDocument.defaultView?.frameElement ?? null }", false); err != nil {
			return err
		}
	}
	return nil
}
