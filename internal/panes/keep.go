package panes

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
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

// kept is the file that holds the panes between two launches: their sizes, settings and order, the
// address that was open and the folder that was watched.
type kept struct {
	path string

	mu      sync.Mutex  // Held while the file is written.
	timer   *time.Timer // Set while there is something to write.
	over    bool        // Whether the app has quit. The panes still say where they are while they close.
	address string      // The last that was open, in this launch or the one before.
	folder  string      // The one that the last launch watched, until Resume.
	resumed bool
	missing string // The set that this launch was to begin with, if it is gone.
}

type keptPanes struct {
	Panes   []Pane `json:"panes"`
	Address string `json:"address"`
	Folder  string `json:"folder"`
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
	k.address, k.folder = openable(was.Address), was.Folder
	panes := []Pane{}
	for _, pane := range was.Panes {
		if pane.check() == nil {
			pane.ID = len(panes) + 1
			panes = append(panes, pane)
		}
	}
	return panes, len(panes) > 0 || len(was.Panes) == 0
}

// openable returns the address of a page as it is kept, or nothing if it isn't one to go back to. A name
// and a password in it aren't kept.
func openable(address string) string {
	parsed := web(address)
	if parsed == nil {
		return ""
	}
	parsed.User = nil
	return parsed.String()
}

// Resume opens the page that was open in the last launch, or that of the set that the app starts with, and watches the folder that was watched. It
// returns the address, which is empty if there was none. It does so once: a window that loads again
// finds everything as it is.
func (s *Service) Resume(ctx context.Context) (string, error) {
	s.kept.mu.Lock()
	first, address, folder, missing := !s.kept.resumed, s.kept.address, s.kept.folder, s.kept.missing
	s.kept.resumed = true
	s.kept.mu.Unlock()
	if !first {
		return "", nil
	}
	if wish := s.Wished(); wish.Address != "" && !wish.Ask {
		return "", nil // That is about to take its place.
	}
	watched := make(chan error, 1)
	go func() { // It may be on another computer, and the page doesn't wait for that.
		var err error
		if folder != "" {
			_, err = s.watchFolder(ctx, folder)
		}
		watched <- err
	}()
	var err error
	if address != "" {
		var full string
		full, err = s.Open(ctx, address)
		address = cmp.Or(full, address)
	} else if s.Options().Start != "panes" {
		err = s.openOwn(ctx)
	}
	gone := <-watched
	if missing != "" {
		gone = fmt.Errorf("the app was to start with the set %s, which isn't there any more", missing)
	}
	if err != nil && gone != nil {
		return address, fmt.Errorf("%w. Also, %w", err, gone)
	}
	return address, cmp.Or(err, gone)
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
	if s.kept.timer == nil && !s.kept.over {
		s.kept.timer = time.AfterFunc(soon, s.keepNow)
	}
}

// keepLast writes the panes down if that is still to be done, and nothing after that.
func (s *Service) keepLast() {
	s.keepNow()
	s.kept.mu.Lock()
	defer s.kept.mu.Unlock()
	s.kept.over = true
	if s.kept.timer != nil {
		s.kept.timer.Stop()
		s.kept.timer = nil
	}
}

// keepNow writes the panes down if that is still to be done.
func (s *Service) keepNow() {
	address, folder := openable(s.common()), s.Watched().Folder
	bare := s.Options().Start == "panes" // It isn't wanted, so it isn't written down either.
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
	if address != "" {
		s.kept.address = address
	}
	if bare {
		s.kept.address = ""
	}
	if s.kept.resumed || folder != "" {
		s.kept.folder = folder
	}
	if err := writeWhole(s.kept.path, keptPanes{panes, s.kept.address, s.kept.folder}); err != nil {
		log.Printf("keeping the panes for the next launch: %v", err)
	}
}
