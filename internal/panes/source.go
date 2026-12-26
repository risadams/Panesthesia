package panes

import (
	"context"
	"errors"
	"sync"

	"github.com/risadams/panesthesia/internal/chromium"
)

// Source is a pane's page as its server sent it, and as it is now that its scripts have run. It can
// hold what is only for whoever is signed in, so it is only for the window.
type Source struct {
	Sent string `json:"sent"`
	Now  string `json:"now"`
	Cut  bool   `json:"cut"` // There was more of either than there is room for.
}

const mostSource = 3_000_000 // Characters of each.

var errNotSent = errors.New("this page came from the browser and not from its server. Load it again to see what the server sends")

// sent is what the server answered when a pane's page was asked for. The browser forgets that soon, and
// asking again could get something else. So it is taken as it comes.
type sent struct {
	mu     sync.Mutex
	loader string // The browser's name for that loading of the page.
	text   string
	there  bool
}

func (t *sent) begin(loader string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.loader, t.text, t.there = loader, "", false
}

func (t *sent) is(loader string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.loader == loader && loader != ""
}

// take asks the browser for it, once all of it has come.
func (t *sent) take(from *chromium.Page, loader string) {
	ctx, cancel := context.WithTimeout(context.Background(), patient)
	defer cancel()
	var got struct {
		Body  string `json:"body"`
		Bytes bool   `json:"base64Encoded"`
	}
	if err := from.Call(ctx, "Network.getResponseBody", map[string]any{"requestId": loader}, &got); err != nil || got.Bytes {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.loader == loader {
		t.text, t.there = got.Body, true
	}
}

// Source returns both for a pane.
func (s *Service) Source(ctx context.Context, id int) (Source, error) {
	page, err := s.page(id)
	if err != nil {
		return Source{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	var source Source
	if err := page.inWorld(ctx, "markup", &source.Now); err != nil {
		return Source{}, err
	}
	var tree struct {
		Tree struct {
			Frame struct {
				Loader string `json:"loaderId"`
			} `json:"frame"`
		} `json:"frameTree"`
	}
	if err := page.Call(ctx, "Page.getFrameTree", nil, &tree); err != nil {
		return Source{}, err
	}
	page.sent.mu.Lock()
	defer page.sent.mu.Unlock()
	if !page.sent.there || page.sent.loader != tree.Tree.Frame.Loader {
		return Source{}, errNotSent
	}
	source.Sent = page.sent.text
	for _, text := range []*string{&source.Sent, &source.Now} {
		if runes := []rune(*text); len(runes) > mostSource {
			*text, source.Cut = string(runes[:mostSource]), true
		}
	}
	return source, nil
}
