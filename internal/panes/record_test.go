package panes

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHowPanesAreArrangedInAFilm(t *testing.T) {
	at, width, height := arranged(reference[:1])
	if len(at) != 1 || at[0].X != 0 || width != 390 || height != 844 {
		t.Errorf("one pane is at %+v in %d by %d", at, width, height)
	}
	at, width, height = arranged(reference)
	if width > filmWide || height > filmTall || width%2+height%2 != 0 || len(at) != len(reference) {
		t.Fatalf("they are at %+v in %d by %d", at, width, height)
	}
	for i, one := range at {
		if one.X < 0 || one.Y < 0 || one.X+one.Width > width || one.Y+one.Height > height {
			t.Errorf("%+v sticks out of %d by %d", one, width, height)
		}
		if shape, want := float64(one.Width)/float64(one.Height), float64(reference[i].Width)/float64(reference[i].Height); math.Abs(shape-want) > 0.05 {
			t.Errorf("%+v is of another shape", one)
		}
		for _, other := range at[:i] {
			if one.X < other.X+other.Width && other.X < one.X+one.Width && one.Y < other.Y+other.Height && other.Y < one.Y+one.Height {
				t.Errorf("%+v lies over %+v", one, other)
			}
		}
	}
}

// played plays a film in the browser that made it, and returns how large and how long it is, and the
// colours that are in the middle of it soon after the beginning and at the end.
func played(ctx context.Context, t *testing.T, s *Service, file string) (size [2]int, seconds float64, colours [2][3]int) {
	t.Helper()
	data, err := os.ReadFile(file) //nolint:gosec // The test's own.
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Size    [2]int
		Seconds float64
		Colours [2][3]int
		Problem string
	}
	var answer struct {
		Result struct{ Value json.RawMessage }
	}
	err = s.clipboard.page.Call(ctx, "Runtime.evaluate", map[string]any{"awaitPromise": true, "returnByValue": true, "expression": fmt.Sprintf(`(async () => {
		const film = document.createElement('video')
		film.muted = true
		const when = (event) => new Promise((done, fail) => { film.addEventListener(event, done, { once: true }); film.addEventListener('error', () => fail(film.error), { once: true }) })
		try {
			film.src = URL.createObjectURL(new Blob([Uint8Array.fromBase64('%s')], { type: 'video/%s' }))
			await when('loadeddata')
			const canvas = Object.assign(document.createElement('canvas'), { width: film.videoWidth, height: film.videoHeight })
			const context = canvas.getContext('2d')
			const colour = () => (context.drawImage(film, 0, 0), [...context.getImageData(canvas.width / 2, canvas.height / 2, 1, 1).data].slice(0, 3))
			const there = when('seeked')
			film.currentTime = Math.min(0.6, film.duration / 2)
			await there
			const first = colour()
			const over = when('ended')
			film.playbackRate = 4
			await film.play()
			await over
			return { size: [film.videoWidth, film.videoHeight], seconds: film.currentTime, colours: [first, colour()] }
		} catch (problem) {
			return { problem: String(problem?.message ?? problem) }
		}
	})()`, base64.StdEncoding.EncodeToString(data), strings.TrimPrefix(filepath.Ext(file), "."))}, &answer)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(answer.Result.Value, &got); err != nil || got.Problem != "" {
		t.Fatalf("the film can't be played: %v %s", err, got.Problem)
	}
	return got.Size, got.Seconds, got.Colours
}

func TestRecordingAPane(t *testing.T) {
	ctx, s, _ := running(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = fmt.Fprint(w, `<!doctype html><meta name="viewport" content="width=device-width"><body style="background:#f00">`)
	}))
	defer server.Close()
	if _, err := s.Open(ctx, server.URL); err != nil {
		t.Fatal(err)
	}
	for _, pane := range reference {
		ready(ctx, t, s, pane.ID, "/")
	}
	folder := t.TempDir()
	wanted := true
	var name string
	s.tell.Save = func(called string) (string, error) {
		name = called
		if !wanted {
			return "", nil
		}
		return filepath.Join(folder, called), nil
	}
	if err := s.StopRecording(ctx); err == nil {
		t.Error("a recording ended that never began")
	}

	// A pane that is drawn small, or is out of sight, is recorded at its own size all the same.
	if err := s.Record(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if err := s.Record(ctx, 2); err == nil {
		t.Error("two recordings at once")
	}
	time.Sleep(1200 * time.Millisecond)
	ask(ctx, t, s, 1, "document.body.style.background = '#00f'")
	time.Sleep(1200 * time.Millisecond)
	if err := s.StopRecording(ctx); err != nil {
		t.Fatal(err)
	}
	wanted = false
	if saved, err := s.SaveRecording(); saved || err != nil {
		t.Fatalf("with no wish to, it is saved: %v (%v)", saved, err)
	}
	wanted = true
	if saved, err := s.SaveRecording(); !saved || err != nil {
		t.Fatalf("it isn't saved (%v)", err)
	}
	if !strings.HasPrefix(name, "127.0.0.1 390x844.") {
		t.Errorf("it is called %q", name)
	}
	size, seconds, colours := played(ctx, t, s, filepath.Join(folder, name))
	red, blue := colours[0], colours[1]
	if size != [2]int{390, 844} || seconds < 1.5 || seconds > 8 || red[0] < 200 || red[2] > 60 || blue[2] < 200 || blue[0] > 60 {
		t.Errorf("the film is %v large and %v s long, from %v to %v", size, seconds, red, blue)
	}
	if _, err := os.Stat(s.recorder.path); err == nil {
		t.Error("the app kept the recording as well")
	}
	if _, err := s.SaveRecording(); err == nil {
		t.Error("it was saved twice")
	}

	// All of them, and the one that is thrown away is gone.
	if err := s.Record(ctx, 0); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Second)
	if err := s.StopRecording(ctx); err != nil {
		t.Fatal(err)
	}
	if saved, err := s.SaveRecording(); !saved || err != nil {
		t.Fatalf("it isn't saved (%v)", err)
	}
	_, wide, tall := arranged(reference)
	if size, _, _ := played(ctx, t, s, filepath.Join(folder, name)); size != [2]int{wide, tall} {
		t.Errorf("the film of all of them is %v large, not %d by %d", size, wide, tall)
	}
	if err := s.Record(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if err := s.StopRecording(ctx); err != nil {
		t.Fatal(err)
	}
	s.DropRecording()
	if _, err := os.Stat(s.recorder.path); err == nil {
		t.Error("a recording that was thrown away is still there")
	}
}
