package panes

import (
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"sync"
	"time"

	"github.com/risadams/panesthesia/internal/chromium"
)

// The browser that draws the panes makes the film as well, in an empty page of its own that no pane
// shows. So it is made the same way on every system, and no page knows of it.
//
//go:embed record.js
var recordScript string

const (
	filmWide, filmTall = 2560, 1600 // How large a film is at most.
	filmGap            = 16         // Between two panes in one.
	longest            = 10 * time.Minute
	eachPicture        = time.Second / 30
	atLeast            = 500 * time.Millisecond // How often a film goes on while nothing moves.
)

var (
	errRecording   = errors.New("the panes are being recorded already")
	errNoRecording = errors.New("there is no recording")
	errNoFilm      = errors.New("this browser can't make a film")
)

// recorder is what goes on while panes are recorded.
type recorder struct {
	path string // Of the film, until the user has said where it goes.

	mu   sync.Mutex
	film *film  // Nil while nothing is recorded.
	kind string // Of the film that is at the path, such as "mp4". Empty if there is none.
	name string // What it is called.
}

// film is one that is being made.
type film struct {
	page  *chromium.Page
	panes []*page
	kind  string
	name  string
	file  *os.File

	mu     sync.Mutex
	newest map[int][]byte // The pictures that aren't in it yet.
	came   chan struct{}
	stop   context.CancelFunc
	over   chan struct{} // Closed once it is whole, with err.
	err    error
}

// seat is where a pane is in a film.
type seat struct {
	ID     int `json:"id"`
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Record starts recording a pane, or every pane that is awake if none is named, which is zero. It goes on
// until StopRecording, or for ten minutes.
func (s *Service) Record(ctx context.Context, id int) error {
	r := &s.recorder
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.film != nil {
		return errRecording
	}
	s.mu.Lock()
	browser := s.browser
	s.mu.Unlock()
	if browser == nil {
		return errNotRunning
	}
	all, places := s.Each()
	made := &film{newest: map[int][]byte{}, came: make(chan struct{}, 1), over: make(chan struct{})}
	var panes []Pane
	for _, pane := range all {
		if (id != 0 && pane.ID != id) || (id == 0 && s.Sleeps(pane.ID)) {
			continue
		}
		if page, err := s.page(pane.ID); err == nil {
			panes, made.panes = append(panes, pane), append(made.panes, page)
		}
	}
	if len(panes) == 0 {
		return fmt.Errorf("there is no pane %d", id)
	}
	at, width, height := arranged(panes)
	made.name = pictureName(places[panes[0].ID].Address, Pane{Width: width, Height: height})
	if err := made.begin(ctx, browser, at, width, height); err != nil {
		made.drop()
		return err
	}
	r.discard()
	file, err := os.OpenFile(r.path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		made.drop()
		return err
	}
	made.file = file
	going, stop := context.WithTimeout(context.Background(), longest)
	made.stop = stop
	r.film = made
	go func() {
		made.err = made.run(going, browser)
		ended := going.Err()
		stop()
		close(made.over)
		if !errors.Is(ended, context.Canceled) {
			s.say(s.tell.Ended) // Nobody asked for it to.
		}
	}()
	for i, page := range made.panes {
		if err := page.film(ctx, at[i].Width, at[i].Height); err != nil {
			continue // It says so itself, by standing still.
		}
	}
	return nil
}

// arranged places panes in a film, in as many rows as shows them largest.
func arranged(panes []Pane) (at []seat, width, height int) {
	best := 0.0
	least, all := 0, filmGap
	for _, pane := range panes {
		least = max(least, pane.Width+2*filmGap)
		all += pane.Width + filmGap
	}
	if len(panes) == 1 {
		scale := min(1, float64(filmWide)/float64(panes[0].Width), float64(filmTall)/float64(panes[0].Height))
		one := seat{ID: panes[0].ID, Width: even(float64(panes[0].Width) * scale), Height: even(float64(panes[0].Height) * scale)}
		return []seat{one}, one.Width, one.Height
	}
	for room := least; ; room = min(all, room+100) {
		row := make([]seat, 0, len(panes))
		x, y, tall, wide := filmGap, filmGap, 0, 0
		for _, pane := range panes {
			if x > filmGap && x+pane.Width+filmGap > room {
				x, y, tall = filmGap, y+tall+filmGap, 0
			}
			row = append(row, seat{pane.ID, x, y, pane.Width, pane.Height})
			x += pane.Width + filmGap
			tall, wide = max(tall, pane.Height), max(wide, x)
		}
		y += tall + filmGap
		scale := min(1, float64(filmWide)/float64(wide), float64(filmTall)/float64(y))
		if scale > best {
			best, width, height, at = scale, even(float64(wide)*scale), even(float64(y)*scale), row
		}
		if room >= all {
			break
		}
	}
	for i, one := range at {
		scaled := func(size int) int { return int(math.Round(float64(size) * best)) }
		at[i] = seat{one.ID, scaled(one.X), scaled(one.Y), scaled(one.Width), scaled(one.Height)}
	}
	return at, width, height
}

// even is a size that every film can have.
func even(size float64) int { return max(2, int(math.Floor(size/2))*2) }

// film has a pane send pictures at least that large, even while it is out of sight. Zero ends that.
func (p *page) film(ctx context.Context, width, height int) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.filmed.Width, p.filmed.Height = width, height
	if err := p.halt(ctx); err != nil || p.asleep.Load() {
		return err
	}
	return p.start(ctx)
}

// taken has a new picture of a pane be in its film, if it is in one.
func (p *page) taken(picture []byte) {
	film := p.recorded.Load()
	if film == nil {
		return
	}
	film.mu.Lock()
	film.newest[p.id] = picture
	film.mu.Unlock()
	select {
	case film.came <- struct{}{}:
	default:
	}
}

func (f *film) begin(ctx context.Context, browser *chromium.Browser, at []seat, width, height int) error {
	page, err := browser.NewPage(ctx)
	if err != nil {
		return err
	}
	f.page = page
	if err := page.Call(ctx, "Emulation.setFocusEmulationEnabled", map[string]any{"enabled": true}, nil); err != nil {
		return err
	}
	given, err := json.Marshal(at)
	if err != nil {
		return err
	}
	if err := f.ask(ctx, fmt.Sprintf("%s(%s, %d, %d)", recordScript, given, width, height), &f.kind); err != nil {
		return err
	}
	if f.kind == "" {
		return errNoFilm
	}
	for _, page := range f.panes {
		page.recorded.Store(f)
	}
	return nil
}

// ask runs a script in the film's page and waits for what comes of it.
func (f *film) ask(ctx context.Context, script string, into any) error {
	var answer struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
		Fault *struct{} `json:"exceptionDetails"`
	}
	if err := f.page.Call(ctx, "Runtime.evaluate", map[string]any{"expression": script, "awaitPromise": true, "returnByValue": true}, &answer); err != nil {
		return err
	}
	if answer.Fault != nil {
		return errNoFilm
	}
	return json.Unmarshal(answer.Result.Value, into)
}

// run puts pictures in the film until ctx is done, and then ends it.
func (f *film) run(ctx context.Context, browser *chromium.Browser) (err error) {
	defer func() { err = errors.Join(err, f.file.Close()) }()
	defer f.drop()
	idle := time.NewTicker(atLeast)
	defer idle.Stop()
	for {
		select {
		case <-ctx.Done():
			last, cancel := context.WithTimeout(context.Background(), picturing)
			defer cancel()
			return f.write(last, "film.end()")
		case <-browser.Done():
			return nil // What is in the file so far can be watched.
		case <-f.came:
		case <-idle.C:
		}
		f.mu.Lock()
		pictures := map[string]string{}
		for id, data := range f.newest {
			pictures[fmt.Sprint(id)] = base64.StdEncoding.EncodeToString(data)
		}
		clear(f.newest)
		f.mu.Unlock()
		given, err := json.Marshal(pictures)
		if err != nil {
			return err
		}
		began := time.Now()
		if err := f.write(context.WithoutCancel(ctx), fmt.Sprintf("film.take(%s)", given)); err != nil {
			select {
			case <-browser.Done():
				return nil
			default:
				return err
			}
		}
		time.Sleep(eachPicture - time.Since(began))
	}
}

// write runs a script that returns the next part of the film, and puts that in its file.
func (f *film) write(ctx context.Context, script string) error {
	ctx, cancel := context.WithTimeout(ctx, picturing)
	defer cancel()
	var part []byte
	if err := f.ask(ctx, script, &part); err != nil {
		return err
	}
	_, err := f.file.Write(part)
	return err
}

// drop lets go of the panes and closes the film's page.
func (f *film) drop() {
	ctx, cancel := context.WithTimeout(context.Background(), describing)
	defer cancel()
	for _, page := range f.panes {
		if page.recorded.CompareAndSwap(f, nil) {
			_ = page.film(ctx, 0, 0)
		}
	}
	if f.page != nil {
		_ = f.page.Close(ctx)
	}
}

// StopRecording ends the recording. It is kept until SaveRecording or DropRecording, or the next one.
func (s *Service) StopRecording(ctx context.Context) error {
	r := &s.recorder
	r.mu.Lock()
	defer r.mu.Unlock()
	film := r.film
	if film == nil {
		return errNoRecording
	}
	film.stop()
	select {
	case <-film.over:
	case <-ctx.Done():
		return ctx.Err()
	}
	r.film = nil
	if film.err != nil {
		r.discard()
		return film.err
	}
	if size, err := os.Stat(r.path); err != nil || size.Size() == 0 {
		r.discard()
		return errNoRecording
	}
	r.kind, r.name = film.kind, film.name
	return nil
}

// SaveRecording saves the recording wherever the user wants it. If there is no wish to it returns false,
// and the recording is still there to be saved.
func (s *Service) SaveRecording() (bool, error) {
	r := &s.recorder
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.kind == "" {
		return false, errNoRecording
	}
	to, err := s.tell.Save(r.name[:len(r.name)-len(".png")] + "." + r.kind)
	if err != nil || to == "" {
		return false, err
	}
	if err := copied(r.path, to); err != nil {
		return false, err
	}
	r.discard()
	return true, nil
}

// copied copies a file. Where it goes can be another disk, so it can't be moved.
func copied(from, to string) error {
	source, err := os.Open(from) //nolint:gosec // It is the app's own file.
	if err != nil {
		return err
	}
	defer func() { _ = source.Close() }()
	file, err := os.Create(to) //nolint:gosec // It is the user's own file, like any other.
	if err != nil {
		return err
	}
	_, err = io.Copy(file, source)
	return errors.Join(err, file.Close())
}

// DropRecording throws the recording away.
func (s *Service) DropRecording() {
	s.recorder.mu.Lock()
	defer s.recorder.mu.Unlock()
	if s.recorder.film == nil {
		s.recorder.discard()
	}
}

// discard removes the film that is at the path. r.mu is held.
func (r *recorder) discard() {
	r.kind, r.name = "", ""
	_ = os.Remove(r.path)
}

// quit ends a recording without a word, because the app is closing.
func (r *recorder) quit() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.film != nil {
		r.film.stop()
		<-r.film.over
		r.film = nil
	}
	r.discard()
}
