package panes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"github.com/risadams/panesthesia/internal/chromium"
)

// clipboard fills the browser's own clipboard, from an empty page that no pane shows. Pasting then
// is the browser's work, so the page gets the same event as from any browser. Inserting the text
// instead would skip every page that handles pasting itself.
type clipboard struct {
	mu   sync.Mutex // Held from filling it until it has been pasted, so that two pastes never mix.
	page *chromium.Page
}

func newClipboard(ctx context.Context, browser *chromium.Browser) (*clipboard, error) {
	page, err := browser.NewPage(ctx)
	if err != nil {
		return nil, err
	}
	// The page that copies has to have focus.
	if err := page.Call(ctx, "Emulation.setFocusEmulationEnabled", map[string]any{"enabled": true}, nil); err != nil {
		return nil, err
	}
	return &clipboard{page: page}, nil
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
			const field = document.body.appendChild(document.createElement('textarea'))
			field.value = %s
			field.select()
			const copied = document.execCommand('copy')
			field.remove()
			return copied
		})()`, quoted),
	}, &answer)
	if err == nil && !answer.Result.Value {
		err = errors.New("the browser didn't take the text to paste")
	}
	return err
}
