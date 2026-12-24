package panes

import (
	"context"
	"encoding/binary"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// frames holds the newest picture of each pane. An older one that was never collected is
// dropped, so a slow window sees fewer pictures and never late ones.
type frames struct {
	mu     sync.Mutex
	last   uint32
	newest map[int]frame
	change chan struct{} // Closed, and replaced, when a picture arrives.
}

type frame struct {
	number uint32 // Counts up across all the panes.
	data   []byte // A JPEG from the browser's stream, or a PNG once the pane is still.
}

func newFrames() *frames {
	return &frames{newest: map[int]frame{}, change: make(chan struct{})}
}

func (f *frames) put(pane int, data []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.last++
	f.newest[pane] = frame{f.last, data}
	close(f.change)
	f.change = make(chan struct{})
}

// drop forgets a pane that was removed.
func (f *frames) drop(pane int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.newest, pane)
}

// since returns the pictures newer than the number given, as soon as there is one. It returns
// nothing if ctx ends first.
func (f *frames) since(ctx context.Context, number uint32) map[int]frame {
	for {
		f.mu.Lock()
		newer := map[int]frame{}
		for pane, frame := range f.newest {
			if frame.number > number {
				newer[pane] = frame
			}
		}
		change := f.change
		f.mu.Unlock()
		if len(newer) > 0 {
			return newer
		}
		select {
		case <-change:
		case <-ctx.Done():
			return nil
		}
	}
}

// patience is how long a request for pictures is held open when nothing changes.
const patience = 10 * time.Second

// ServeHTTP answers with every picture newer than the number in "after", and waits for one if
// there is none yet. The page asks again as soon as it has an answer, so pictures come no faster
// than it can take them. frontend/src/lib/frames.ts reads what this writes.
//
// Each picture is its pane, its number and its length, as 32-bit little-endian numbers, and then
// a JPEG or a PNG.
func (f *frames) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	after, err := strconv.ParseUint(r.URL.Query().Get("after"), 10, 32)
	if err != nil {
		http.Error(w, "after must be a number", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), patience)
	defer cancel()
	newer := f.since(ctx, uint32(after))
	size := 0
	for _, frame := range newer {
		size += 12 + len(frame.data)
	}
	body := make([]byte, 0, size)
	for pane, frame := range newer {
		body = binary.LittleEndian.AppendUint32(body, uint32(pane))
		body = binary.LittleEndian.AppendUint32(body, frame.number)
		body = binary.LittleEndian.AppendUint32(body, uint32(len(frame.data)))
		body = append(body, frame.data...)
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(body)
}
