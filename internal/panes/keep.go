package panes

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

// soon is how long the panes may differ from what is kept of them. Dragging one's width changes it
// many times a second.
const soon = 500 * time.Millisecond

// kept is the file that holds the panes between two launches: their sizes, settings and order, and
// nothing of what was open in them.
type kept struct {
	path string

	mu    sync.Mutex  // Held while the file is written.
	timer *time.Timer // Set while there is something to write.
}

type keptPanes struct {
	Panes []Pane `json:"panes"`
}

// read returns the panes of the last launch, numbered from 1. If there are none to be had, or the
// file makes no sense, it returns false. A pane that makes no sense is left out.
func (k *kept) read() ([]Pane, bool) {
	written, err := os.ReadFile(k.path)
	if err != nil {
		return nil, false
	}
	var was keptPanes
	if json.Unmarshal(written, &was) != nil || was.Panes == nil {
		return nil, false
	}
	panes := []Pane{}
	for _, pane := range was.Panes {
		if pane.check() == nil {
			pane.ID = len(panes) + 1
			panes = append(panes, pane)
		}
	}
	return panes, len(panes) > 0 || len(was.Panes) == 0
}

// writeWhole puts something in a file whole, or leaves the file as it was.
func writeWhole(path string, what any) error {
	text, err := json.MarshalIndent(what, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(path+".new", text, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}

// keep has the panes written down soon, as they are by then.
func (s *Service) keep() {
	s.kept.mu.Lock()
	defer s.kept.mu.Unlock()
	if s.kept.timer == nil {
		s.kept.timer = time.AfterFunc(soon, s.keepNow)
	}
}

// keepNow writes the panes down if that is still to be done.
func (s *Service) keepNow() {
	s.kept.mu.Lock()
	defer s.kept.mu.Unlock()
	if s.kept.timer == nil {
		return
	}
	s.kept.timer.Stop()
	s.kept.timer = nil
	s.mu.Lock()
	panes := slices.Clone(s.panes)
	s.mu.Unlock()
	if panes == nil {
		panes = []Pane{} // None at all is worth keeping too.
	}
	if err := writeWhole(s.kept.path, keptPanes{panes}); err != nil {
		log.Printf("keeping the panes for the next launch: %v", err)
	}
}
