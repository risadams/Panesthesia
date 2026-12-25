package panes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/risadams/panesthesia/internal/chromium"
)

// clipboard fills the browser's own clipboard, from an empty page that no pane shows. Pasting then
// is the browser's work, so the page gets the same event as from any browser. Inserting the text
// instead would skip every page that handles pasting itself.
type clipboard struct {
	mu    sync.Mutex // Held from filling it until it has been pasted, so that two pastes never mix.
	page  *chromium.Page
	known *atomic.Value // The text that was in it when the app last knew.

	soon []*time.Timer // When it will be looked at. The Service's sayMu guards it.
}

func newClipboard(ctx context.Context, browser *chromium.Browser, known *atomic.Value) (*clipboard, error) {
	page, err := browser.NewPage(ctx)
	if err != nil {
		return nil, err
	}
	// The page that copies has to have focus.
	if err := page.Call(ctx, "Emulation.setFocusEmulationEnabled", map[string]any{"enabled": true}, nil); err != nil {
		return nil, err
	}
	return &clipboard{page: page, known: known}, nil
}

func (c *clipboard) fill(ctx context.Context, text string) error {
	quoted, err := json.Marshal(text)
	if err != nil {
		return err
	}
	var answer struct {
		Result struct {
			Value bool `json:"value"`
		} `json:"result"`
	}
	err = c.page.Call(ctx, "Runtime.evaluate", map[string]any{
		"userGesture": true, "returnByValue": true,
		"expression": fmt.Sprintf(`(() => {
			const text = %s
			const field = document.body.appendChild(document.createElement('textarea'))
			field.value = text
			field.select()
			const copied = document.execCommand('copy')
			field.remove()
			return copied
		})()`, quoted),
	}, &answer)
	if err == nil && !answer.Result.Value {
		err = errors.New("the browser didn't take the text to paste")
	}
	if err == nil {
		c.known.Store(text)
	}
	return err
}

// read returns the text in the browser's clipboard, and whether it is new.
func (c *clipboard) read(ctx context.Context) (text string, changed bool, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var answer struct {
		Result struct {
			Value string `json:"value"`
		} `json:"result"`
	}
	evaluate := func(script string) error {
		return c.page.Call(ctx, "Runtime.evaluate", map[string]any{"returnByValue": true, "expression": script}, &answer)
	}
	if err := evaluate(`document.body.appendChild(document.createElement('textarea')).focus()`); err != nil {
		return "", false, err
	}
	// No key does this, so the command goes by itself.
	err = c.page.Call(ctx, "Input.dispatchKeyEvent", map[string]any{"type": "rawKeyDown", "commands": []string{"paste"}}, nil)
	if err != nil {
		return "", false, err
	}
	err = evaluate(`(() => {
		const field = document.querySelector('textarea')
		const { value } = field
		field.remove()
		return value
	})()`)
	if err != nil {
		return "", false, err
	}
	text = answer.Result.Value
	return text, text != "" && c.known.Swap(text) != text, nil
}

// A page's own button copies without an event that says so, and some ask their server first. So
// after a press or a key the clipboard is looked at, a few times.
var looks = []time.Duration{60 * time.Millisecond, 400 * time.Millisecond, 1500 * time.Millisecond}

// lookForCopied passes on what a page copies by itself.
func (s *Service) lookForCopied() {
	s.mu.Lock()
	clipboard := s.clipboard
	s.mu.Unlock()
	if clipboard == nil {
		return
	}
	s.sayMu.Lock()
	defer s.sayMu.Unlock()
	for _, timer := range clipboard.soon {
		timer.Stop()
	}
	clipboard.soon = clipboard.soon[:0]
	for _, wait := range looks {
		clipboard.soon = append(clipboard.soon, time.AfterFunc(wait, func() {
			ctx, cancel := context.WithTimeout(context.Background(), describing)
			defer cancel()
			if text, changed, err := clipboard.read(ctx); err == nil && changed {
				s.say(func() { s.tell.Copied(text) })
			}
		}))
	}
}
