package panes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"sync"
	"time"

	"github.com/risadams/panesthesia/internal/chromium"
)

// tools is the browser's own DevTools, for one pane at a time. They are a page like any other, so
// they are drawn and used as a pane is. That page has the number 0, which no pane has.
//
// It can do anything to the pane, and it shows what an agent must never read. So no more than Show and
// Input are for it, and nothing that takes a pane's number finds it.
type tools struct {
	opening sync.Mutex // Held while they open, close or change.

	mu   sync.Mutex
	page *page
	of   int // The pane they are for.
}

func (t *tools) now() (*page, int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.page, t.of
}

// take returns them if they are open, and has them be closed from here on.
func (t *tools) take(only *page) *page {
	t.mu.Lock()
	defer t.mu.Unlock()
	if only != nil && t.page != only {
		return nil
	}
	was := t.page
	t.page, t.of = nil, 0
	return was
}

var errNoTools = errors.New("the browser's tools aren't open")

// settleTools makes DevTools fit for the window. Docked, they would leave room for a page that is
// elsewhere. The system would show their menus, where no picture has them. Their links would open a
// page that nobody sees.
const settleTools = `(async () => {
	const host = globalThis.InspectorFrontendHost
	if (!host?.openInNewTab || document.readyState !== 'complete') return false
	const { ContextMenu, DockController } = await import(new URL('ui/legacy/legacy.js', location.href))
	const dock = DockController.DockController.instance()
	ContextMenu.ContextMenu.useSoftMenu = true
	host.openInNewTab = (address) => panesthesiaLink(String(address))
	dock.setDockSide('undocked')
	dock.setDockSide = () => {}
	const { DebuggerModel, TargetManager } = await import(new URL('core/sdk/sdk.js', location.href))
	for (const [event, paused] of [['DebuggerPaused', 'yes'], ['DebuggerResumed', '']]) {
		TargetManager.TargetManager.instance().addModelListener(DebuggerModel.DebuggerModel, DebuggerModel.Events[event], () => panesthesiaPaused(paused))
	}
	return true
})()`

// Tools opens the browser's own DevTools for a pane, at the size given in CSS pixels. If they are open
// for another, that ends. Show and Input take 0 for them.
func (s *Service) Tools(ctx context.Context, id, width, height int, dark bool) error {
	s.tools.opening.Lock()
	defer s.tools.opening.Unlock()
	of, err := s.page(id)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	pane := Pane{Width: min(max(width, least), most), Height: min(max(height, least), most), Scheme: "light"}
	if dark {
		pane.Scheme = "dark"
	}
	if page, now := s.tools.now(); page != nil && now == id {
		if err := page.measure(ctx, pane); err != nil {
			return err
		}
		return page.colours(ctx, pane)
	}
	if err := s.closeTools(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	browser := s.browser
	s.mu.Unlock()
	if browser == nil {
		return errNotRunning
	}
	opened, err := browser.OpenTools(ctx, of.Page)
	if err != nil {
		return err
	}
	made := &page{Page: opened, pane: pane, keysDown: map[string]bool{}}
	s.draw(made)
	if err := s.equip(ctx, made, of); err != nil {
		return errors.Join(err, made.Close(ctx))
	}
	s.tools.mu.Lock()
	s.tools.page, s.tools.of = made, id
	s.tools.mu.Unlock()
	if of.gone.Load() { // It was removed meanwhile.
		return s.closeTools(ctx)
	}
	return nil
}

// equip gets DevTools ready to be used from the window, for the pane given.
func (s *Service) equip(ctx context.Context, p, of *page) error {
	p.On("Runtime.bindingCalled", func(params json.RawMessage) {
		var call struct {
			Name    string `json:"name"`
			Payload string `json:"payload"`
		}
		if json.Unmarshal(params, &call) != nil {
			return
		}
		switch call.Name {
		case "panesthesiaPaused":
			// At a breakpoint its page answers nothing until it goes on.
			of.stopped.Store(call.Payload != "")
			return
		case "panesthesiaLink":
			if to, err := url.Parse(call.Payload); err == nil && (to.Scheme == "http" || to.Scheme == "https") && to.Host != "" {
				s.say(func() { s.tell.Linked(to.String()) })
			}
			return
		}
		var report struct {
			Copied string `json:"copied"`
			Asked  *Ask   `json:"asked"`
			Tip    string `json:"tip"`
			Tipped bool   `json:"tipped"`
		}
		if json.Unmarshal([]byte(call.Payload), &report) != nil {
			return
		}
		if report.Copied != "" {
			s.known.Store(report.Copied)
			s.say(func() { s.tell.Copied(report.Copied) })
		}
		if report.Asked != nil {
			s.say(func() { s.tell.Asked(*report.Asked) })
		}
		if report.Tipped {
			s.say(func() { s.tell.Tipped(Tip{Text: report.Tip}) })
		}
	})
	p.On("Runtime.executionContextCreated", func(params json.RawMessage) { p.settleIn(params) })
	p.On("Inspector.detached", func(json.RawMessage) {
		if s.tools.take(p) != nil {
			p.settler.stop()
			s.frames.drop(0)
			s.say(func() { s.tell.Untooled() })
		}
	})
	for _, setting := range []setting{
		{"Page.enable", nil},
		{"Inspector.enable", nil},
		{"Runtime.enable", nil},
		{"Runtime.addBinding", map[string]any{"name": "report", "executionContextName": world}},
		{"Runtime.addBinding", map[string]any{"name": "panesthesiaLink"}},
		{"Runtime.addBinding", map[string]any{"name": "panesthesiaPaused"}},
		{"Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": pageScript, "worldName": world, "runImmediately": true}},
	} {
		if err := p.Call(ctx, setting.method, setting.params, nil); err != nil {
			return err
		}
	}
	if err := p.size(ctx, p.pane); err != nil {
		return err
	}
	if err := p.colours(ctx, p.pane); err != nil {
		return err
	}
	if err := p.attend(ctx, true); err != nil {
		return err
	}
	var fault string
	for {
		var ready struct {
			Result struct {
				Value       any    `json:"value"`
				Description string `json:"description"` // Of what went wrong, if something did.
			} `json:"result"`
		}
		// While they are still loading, there is nowhere to ask, or what is asked is lost.
		var refusal *chromium.Error
		once, cancel := context.WithTimeout(ctx, time.Second)
		err := p.Call(once, "Runtime.evaluate", map[string]any{"expression": settleTools, "awaitPromise": true, "returnByValue": true}, &ready)
		cancel()
		if err == nil && ready.Result.Value == true {
			return nil
		}
		if err != nil && !errors.As(err, &refusal) && !errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		if ready.Result.Description != "" {
			fault = ready.Result.Description
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("opening the browser's tools: %w (%s)", ctx.Err(), fault)
		case <-time.After(20 * time.Millisecond):
		}
	}
}

// colours has a page be light or dark.
func (p *page) colours(ctx context.Context, pane Pane) error {
	return p.Call(ctx, "Emulation.setEmulatedMedia", map[string]any{
		"features": []map[string]any{{"name": "prefers-color-scheme", "value": pane.Scheme}},
	}, nil)
}

// CloseTools closes the browser's own DevTools, if they are open. A page that was stopped at a
// breakpoint goes on.
func (s *Service) CloseTools(ctx context.Context) error {
	s.tools.opening.Lock()
	defer s.tools.opening.Unlock()
	ctx, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	return s.closeTools(ctx)
}

// closeTools does what CloseTools says. s.tools.opening is held.
func (s *Service) closeTools(ctx context.Context) error {
	_, id := s.tools.now()
	page := s.tools.take(nil)
	if page == nil {
		return nil
	}
	if of, err := s.page(id); err == nil {
		defer of.stopped.Store(false)
	}
	page.gone.Store(true)
	page.settler.stop()
	s.frames.drop(0)
	return page.Close(ctx)
}

// ShowTools says how large DevTools are on the screen, as Show does for a pane. They are as large as
// that, so nothing in them is shrunk.
func (s *Service) ShowTools(ctx context.Context, width, height int, density float64) error {
	page, _ := s.tools.now()
	if page == nil {
		return errNoTools
	}
	if width > 0 && height > 0 && density > 0 {
		css := func(pixels int) int { return min(max(int(math.Round(float64(pixels)/density)), least), most) }
		pane := page.shown()
		pane.Width, pane.Height = css(width), css(height)
		if err := page.measure(ctx, pane); err != nil {
			return err
		}
	}
	return page.show(ctx, width, height, density)
}

// shown returns the pane as it is now.
func (p *page) shown() Pane {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.pane
}

// UseTools passes on what was done in DevTools, in order.
func (s *Service) UseTools(ctx context.Context, events []Event) error {
	page, _ := s.tools.now()
	if page == nil {
		return errNoTools
	}
	page.settler.touch()
	for _, event := range events {
		if event.Kind == "choose" {
			s.choose(ctx, page, event.Text)
			continue
		}
		if err := s.do(ctx, page, event); err != nil {
			return err
		}
		if event.Kind == "release" || event.Kind == "keydown" || event.Kind == "keyup" {
			s.lookForCopied()
		}
	}
	return nil
}
