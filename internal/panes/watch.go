package panes

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Watched is the folder whose changes load the panes again.
type Watched struct {
	Folder  string   `json:"folder"`  // Empty if none is watched.
	Changed []string `json:"changed"` // What changed last, in the folder's own terms. A few of them at most.
	More    int      `json:"more"`    // How many others did.
	Styles  bool     `json:"styles"`  // Whether only stylesheets were loaded again, in every pane.
	Problem string   `json:"problem"` // Why it is no longer watched, if that wasn't asked for.
}

// folderWatch is what goes on while a folder is watched. Its files are looked at again and again, because
// what a system says of changes by itself is another thing on each, and nothing at all for a folder
// on another computer.
type folderWatch struct {
	mu   sync.Mutex
	now  Watched
	stop context.CancelFunc // Nil if none is.
}

const (
	glance    = 300 * time.Millisecond // How long it rests between two looks, at least.
	restful   = 20                     // Or this many times as long as a look took.
	mostFiles = 20_000
	unsettled = 2 * time.Second // How long files may go on changing before the panes are loaded all the same.
)

// rebuilt is how long a folder may be gone before it is taken to be gone for good.
var rebuilt = 30 * time.Second

var errManyFiles = fmt.Errorf("there are more than %d files in that folder. Choose the one that only holds the site", mostFiles)

// stamp is what tells one version of a file from the next.
type stamp struct {
	at   time.Time
	size int64
}

// glanceAt returns every file of a folder that could be part of a site. What tools keep beside it isn't.
func glanceAt(ctx context.Context, folder string) (map[string]stamp, error) {
	found := map[string]stamp{}
	err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if path == folder {
			return err
		}
		if err != nil {
			return nil //nolint:nilerr // It has just gone, or isn't ours to read. The rest still counts.
		}
		name := entry.Name()
		if entry.IsDir() {
			if strings.HasPrefix(name, ".") || slices.Contains([]string{"node_modules", "bower_components", "__pycache__"}, name) {
				return fs.SkipDir
			}
			return nil
		}
		// Editors write beside a file before they replace it.
		if strings.HasPrefix(name, ".") || strings.HasSuffix(name, "~") || slices.Contains([]string{".swp", ".tmp", ".log"}, strings.ToLower(filepath.Ext(name))) {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return nil //nolint:nilerr // As above.
		}
		if len(found) >= mostFiles {
			return errManyFiles
		}
		found[path] = stamp{info.ModTime(), info.Size()}
		return nil
	})
	return found, err
}

// differing returns the files that aren't the same in both.
func differing(before, after map[string]stamp) []string {
	var files []string
	for path, was := range before {
		if now, there := after[path]; !there || !now.at.Equal(was.at) || now.size != was.size {
			files = append(files, path)
		}
	}
	for path := range after {
		if _, there := before[path]; !there {
			files = append(files, path)
		}
	}
	return files
}

// Watched returns the folder that is watched.
func (s *Service) Watched() Watched {
	s.folder.mu.Lock()
	defer s.folder.mu.Unlock()
	return s.folder.now
}

// Watch asks for the folder a site is made in, and loads the panes again whenever something in it
// changes. If none is chosen, everything stays as it was.
func (s *Service) Watch(ctx context.Context) (Watched, error) {
	chosen, err := s.tell.ChooseFolder()
	if err != nil || chosen == "" {
		return s.Watched(), err
	}
	return s.watchFolder(ctx, chosen)
}

// Unwatch ends it.
func (s *Service) Unwatch() {
	s.unwatch()
	s.keep()
}

func (s *Service) unwatch() {
	s.folder.mu.Lock()
	defer s.folder.mu.Unlock()
	if s.folder.stop != nil {
		s.folder.stop()
	}
	s.folder.stop, s.folder.now = nil, Watched{Changed: []string{}}
}

func (s *Service) watchFolder(ctx context.Context, folder string) (Watched, error) {
	folder = filepath.Clean(folder)
	if about, err := os.Stat(folder); err != nil || !about.IsDir() {
		return s.Watched(), fmt.Errorf("there is no folder at %s", folder)
	}
	before, err := glanceAt(ctx, folder)
	if err != nil {
		return s.Watched(), err
	}
	s.unwatch()
	defer s.keep()
	going, stop := context.WithCancel(context.Background())
	s.folder.mu.Lock()
	defer s.folder.mu.Unlock()
	s.folder.stop, s.folder.now = stop, Watched{Folder: folder, Changed: []string{}}
	go s.watching(going, folder, before)
	return s.folder.now, nil
}

func (s *Service) watching(ctx context.Context, folder string, before map[string]stamp) {
	changed := map[string]bool{}
	var since time.Time // When the first of them did.
	var lost time.Time  // Since when the folder isn't there.
	rest := glance
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(rest):
		}
		begun := time.Now()
		after, err := glanceAt(ctx, folder)
		if ctx.Err() != nil {
			return
		}
		// A build may remove the whole folder and make it anew.
		if err != nil && !errors.Is(err, errManyFiles) && (lost.IsZero() || begun.Sub(lost) < rebuilt) {
			if lost.IsZero() {
				lost = begun
			}
			continue
		}
		lost = time.Time{}
		if err != nil {
			problem := "the folder that was watched is gone"
			if errors.Is(err, errManyFiles) {
				problem = err.Error()
			}
			s.watched(ctx, func(now *Watched) { *now = Watched{Changed: []string{}, Problem: problem} })
			return
		}
		rest = max(glance, restful*time.Since(begun))
		news := differing(before, after)
		before = after
		if len(changed) == 0 {
			since = begun
		}
		for _, path := range news {
			changed[path] = true
		}
		// A build writes many files, one after the other.
		if len(changed) == 0 || len(news) > 0 && time.Since(since) < unsettled {
			continue
		}
		s.freshen(ctx, folder, slices.Sorted(maps.Keys(changed)))
		clear(changed)
	}
}

// watched changes what is known of it and tells the window, unless it has ended.
func (s *Service) watched(ctx context.Context, how func(*Watched)) {
	s.folder.mu.Lock()
	defer s.folder.mu.Unlock()
	if ctx.Err() != nil {
		return
	}
	how(&s.folder.now)
	now := s.folder.now
	s.say(func() { s.tell.Watched(now) })
}

// freshen loads again what has changed: the stylesheets alone if nothing else did, and otherwise
// the pages.
func (s *Service) freshen(ctx context.Context, folder string, files []string) {
	wanted := !slices.ContainsFunc(files, func(path string) bool { return !strings.EqualFold(filepath.Ext(path), ".css") })
	work, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	s.loadAgain()          // Those that sleep load it all once they wake.
	var loaded atomic.Bool // Whether any page was loaded whole.
	var each sync.WaitGroup
	for _, page := range s.awake() {
		each.Go(func() {
			restyled := false
			if wanted {
				if err := page.inWorld(work, "restyle", &restyled); err != nil {
					restyled = false
				}
			}
			if restyled {
				s.reedit(work, page)
				return
			}
			loaded.Store(true)
			// What the browser has kept of the site may be from before the change.
			_ = page.reload(work, true)
		})
	}
	each.Wait()
	s.watched(ctx, func(now *Watched) {
		const some = 3
		now.Changed, now.More, now.Styles = []string{}, max(0, len(files)-some), !loaded.Load()
		for _, path := range files[:min(some, len(files))] {
			if name, err := filepath.Rel(folder, path); err == nil {
				now.Changed = append(now.Changed, filepath.ToSlash(name))
			}
		}
	})
}
