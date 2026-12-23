package panes

import (
	"context"
	_ "embed"
	"encoding/json"
)

// world names the place page.js runs in, apart from the page's own scripts.
const world = "panesthesia"

//go:embed page.js
var pageScript string

// prepare puts page.js into every page the pane will open, and listens to what it reports.
func (s *Service) prepare(ctx context.Context, p *page) error {
	p.On("Runtime.bindingCalled", func(params json.RawMessage) {
		var call struct {
			Payload string `json:"payload"`
		}
		var report struct {
			Copied string `json:"copied"`
		}
		if json.Unmarshal(params, &call) != nil || json.Unmarshal([]byte(call.Payload), &report) != nil {
			return
		}
		if report.Copied != "" {
			go s.copied(report.Copied) // Nothing else is heard from the browser until this returns.
		}
	})
	// Without this the reports are never sent.
	if err := p.Call(ctx, "Runtime.enable", nil, nil); err != nil {
		return err
	}
	if err := p.Call(ctx, "Runtime.addBinding", map[string]any{"name": "report", "executionContextName": world}, nil); err != nil {
		return err
	}
	return p.Call(ctx, "Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": pageScript, "worldName": world}, nil)
}
