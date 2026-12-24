package panes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestAFieldIsGivenSamples(t *testing.T) {
	ctx, s, site := running(t)
	a := askerOf(s)
	for _, leader := range []int{1, 5} {
		openQuestions(ctx, t, s, site)
		for _, step := range []struct {
			field  string
			sample Sample
			want   string
		}{
			{"file", Sample{Kind: "right", Ending: "png"}, "sample.png"},
			{"file", Sample{Kind: "several", Ending: "webp"}, "sample.webp,sample 2.svg,sample 3.avif"},
			{"file", Sample{Kind: "wrong"}, "sample.txt"},
			{"one", Sample{Kind: "empty", Ending: "csv"}, "empty.csv"},
			{"one", Sample{Kind: "large", Ending: "csv", Size: 3}, "large 3 MB.csv"},
			{"folder", Sample{Kind: "right", Ending: "png"}, "sample folder/sample 2.jpg,sample folder/sample 3.gif,sample folder/sample.png"},
		} {
			before := a.count()
			pressNamed(ctx, t, s, leader, step.field)
			eventually(ctx, t, "asked for "+step.field, func() bool { return a.current().Kind == "files" && len(a.current().Panes) == len(reference) })
			q := a.current()
			if q.Files == nil || q.Files.Several != (step.field == "file") || q.Files.Folder != (step.field == "folder") || q.Site != strings.TrimPrefix(site, "http://") {
				t.Errorf("%s asked as %+v, %+v", step.field, q, q.Files)
			}
			if err := s.Answer(ctx, q.ID, Answer{OK: true, Sample: step.sample}); err != nil {
				t.Fatal(err)
			}
			for _, pane := range reference {
				eventually(ctx, t, fmt.Sprintf("pane %d has %s", pane.ID, step.want), func() bool {
					return ask(ctx, t, s, pane.ID, fmt.Sprintf("[...document.querySelector('[name=%s]').files].map(file => file.webkitRelativePath || file.name).sort((a, b) => a.endsWith('.webp') || b.endsWith('.webp') ? 0 : a < b ? -1 : 1).join()", step.field)) == fmt.Sprintf("%q", step.want)
				})
			}
			if got := a.count() - before; got != 1 {
				t.Errorf("%s was asked for %d times", step.field, got)
			}
			s.questions.clear()
		}
		if got := ask(ctx, t, s, leader, "document.querySelector('[name=one]').files[0].size"); got != fmt.Sprint(3<<20) {
			t.Errorf("a large one has %s bytes", got)
		}
	}
}

func TestSamplesAreWhatTheySay(t *testing.T) {
	ctx, s, site := running(t)
	openQuestions(ctx, t, s, site)
	page, err := s.page(5)
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range known {
		if one.make == nil {
			continue
		}
		content := one.make()
		var got string
		switch kind := one.kinds[0]; {
		case strings.HasPrefix(kind, "image/"):
			// As an <img> does, because createImageBitmap knows no SVG.
			evaluateLater(ctx, t, page, fmt.Sprintf(`new Promise(done => { const seen = new Image(); seen.onload = () => done('fine'); seen.onerror = () => done('broken'); seen.src = URL.createObjectURL(new Blob([new Uint8Array(%s)], { type: %q })) })`, numbers(content), kind), &got)
		case strings.HasPrefix(kind, "audio/"):
			evaluateLater(ctx, t, page, fmt.Sprintf(`new OfflineAudioContext(1, 1, 8000).decodeAudioData(new Uint8Array(%s).buffer).then(({ duration }) => duration === 0.5 ? 'fine' : 'it lasts ' + duration, String)`, numbers(content)), &got)
		default:
			continue
		}
		if got != "fine" {
			t.Errorf("%s: %s", one.Name, got)
		}
	}
	if seen, _, err := image.Decode(bytes.NewReader(known[0].make())); err != nil || seen.Bounds().Dx() != 1200 {
		t.Errorf("the PNG: %v", err)
	}
}

func evaluateLater(ctx context.Context, t *testing.T, page *page, script string, into any) {
	t.Helper()
	var got struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
	}
	if err := page.Call(ctx, "Runtime.evaluate", map[string]any{"expression": script, "returnByValue": true, "awaitPromise": true}, &got); err != nil {
		t.Fatal(err)
	}
	_ = json.Unmarshal(got.Result.Value, into)
}

func numbers(content []byte) string {
	return strings.ReplaceAll(fmt.Sprintf("%d", content), " ", ",")
}

func TestASampleIsDropped(t *testing.T) {
	ctx, s, site := running(t)
	a := askerOf(s)
	for _, leader := range []int{1, 5} {
		openQuestions(ctx, t, s, site)
		var at struct{ X, Y float64 }
		evaluate(ctx, t, s, leader, `(({ left, top }) => ({ x: left + 30, y: top + 10 }))(document.querySelector('[name=drop]').getBoundingClientRect())`, &at)
		shrunk := s.pages[leader].told.shrunk()
		if err := s.Drop(ctx, leader, at.X*shrunk, at.Y*shrunk); err != nil {
			t.Fatal(err)
		}
		eventually(ctx, t, "asked", func() bool { return a.current().Kind == "files" })
		q := a.current()
		if q.Files == nil || !q.Files.Drop || q.Files.Wrong != "" {
			t.Fatalf("asked %+v", q)
		}
		if err := s.Answer(ctx, q.ID, Answer{OK: true, Sample: Sample{Kind: "right", Ending: "txt"}}); err != nil {
			t.Fatal(err)
		}
		for _, pane := range reference {
			eventually(ctx, t, fmt.Sprintf("pane %d has it from pane %d", pane.ID, leader), func() bool { return ask(ctx, t, s, pane.ID, "String(got)") == `"over,sample.txt"` })
			page, _ := s.page(pane.ID)
			var words string
			evaluateLater(ctx, t, page, "dropped[0].text()", &words)
			if !strings.HasPrefix(words, "This is a sample.") {
				t.Errorf("pane %d can read %q", pane.ID, words)
			}
		}
		s.questions.clear()
	}

	// Beside it, the page takes none.
	said := collect(s)
	var at struct{ X, Y float64 }
	evaluate(ctx, t, s, 5, `(({ left, top }) => ({ x: left + 5, y: top + 5 }))(document.querySelector('[name=alert]').getBoundingClientRect())`, &at)
	if err := s.Drop(ctx, 5, at.X*s.pages[5].told.shrunk(), at.Y*s.pages[5].told.shrunk()); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "asked", func() bool { return a.current().Kind == "files" })
	if err := s.Answer(ctx, a.current().ID, Answer{OK: true, Sample: Sample{Kind: "empty", Ending: "txt"}}); err != nil {
		t.Fatal(err)
	}
	for _, pane := range reference {
		eventually(ctx, t, fmt.Sprintf("pane %d says so", pane.ID), func() bool { return said.of(pane.ID) == "undropped" })
	}
}

func TestWhatPanesDoNotDoWithFiles(t *testing.T) {
	ctx, s, site := running(t)
	var notes = make(chan Note, 99)
	s.tell.Followed = func(note Note) { notes <- note }
	openQuestions(ctx, t, s, site)
	for name, want := range map[string]Note{"picker": {5, "picker", ""}, "download": {5, "download", "report.txt"}} {
		pressNamed(ctx, t, s, 5, name)
		for {
			select {
			case got := <-notes:
				if got != want {
					continue
				}
			case <-ctx.Done():
				t.Fatalf("it never said %+v", want)
			}
			break
		}
	}
	if got := ask(ctx, t, s, 5, "String(got)"); got != `"AbortError"` {
		t.Errorf("the page was told %s", got)
	}
}

// What the browser begins to download before it is refused is in a folder of the app's own.
func TestARefusedDownloadIsNeverAmongTheUsersFiles(t *testing.T) {
	ctx, s, site := running(t)
	said := collect(s)
	openQuestions(ctx, t, s, site)
	folder := filepath.Join(s.profile, "Refused downloads")
	seen := make(chan string, 1)
	go func() {
		for ctx.Err() == nil {
			if found, _ := os.ReadDir(folder); len(found) > 0 {
				seen <- found[0].Name()
				return
			}
			time.Sleep(time.Millisecond)
		}
	}()
	for {
		pressNamed(ctx, t, s, 5, "download")
		eventually(ctx, t, "it says so", func() bool { return said.of(5) == "download" })
		select {
		case <-seen:
			_ = s.ServiceShutdown()
			if left, err := os.ReadDir(folder); err == nil {
				t.Errorf("%d are left", len(left))
			}
			return
		case <-time.After(500 * time.Millisecond): // It was too quick to be seen.
		}
		if ctx.Err() != nil {
			t.Fatal("it was never there, so it is somewhere else")
		}
	}
}

func TestPlainNames(t *testing.T) {
	for name, want := range map[string]string{
		"report.txt": "report.txt", "a\u202egnp.exe\n": "agnp.exe", strings.Repeat("é", 99): strings.Repeat("é", 80) + "…", "": "",
	} {
		if got := plainName(name); got != want {
			t.Errorf("%q becomes %q", name, got)
		}
	}
}

func TestWhatAFieldTakes(t *testing.T) {
	for accept, want := range map[string]string{
		"":                                 "png jpg gif webp svg pdf txt csv json xml md docx, not ",
		"image/*,.pdf":                     "png jpg gif webp svg avif heic pdf, not txt",
		".PDF , .pdf":                      "pdf, not txt",
		"image/jpeg":                       "jpg, not txt",
		".jpeg":                            "jpg, not txt",
		".sketch":                          "sketch, not txt",
		"text/plain":                       "txt, not png",
		"model/unheard-of":                 "png jpg gif webp svg pdf txt csv json xml md docx, not ",
		"../../x,.a/b,.%00,.averylongone1": "png jpg gif webp svg pdf txt csv json xml md docx, not ",
	} {
		wants := wantsFor(accept)
		var endings []string
		for _, one := range wants.Types {
			endings = append(endings, one.Ending)
		}
		if got := strings.Join(endings, " ") + ", not " + wants.Wrong; got != want {
			t.Errorf("%q takes %s", accept, got)
		}
	}
}

func TestSamplesOnDisk(t *testing.T) {
	made := samples{folder: filepath.Join(t.TempDir(), "samples")}
	left := filepath.Join(made.folder, "7", "left.txt")
	if err := os.MkdirAll(filepath.Dir(left), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(left, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	made.clear() // It may belong to an app that is running still.
	if _, err := os.Stat(left); err != nil {
		t.Error("what another left was removed before any was made")
	}
	every := wantsFor("")
	for kind, size := range map[string]int64{"right": 42, "empty": 0, "large": 2 << 20, "awkward": 42} {
		paths, err := made.make(every, Sample{Kind: kind, Ending: "txt", Size: 2})
		if err != nil || len(paths) != 1 {
			t.Fatalf("%s: %v, %v", kind, paths, err)
		}
		about, err := os.Stat(paths[0])
		if err != nil || kind != "right" && kind != "awkward" && about.Size() != size || !utf8.ValidString(about.Name()) || about.Size() == 0 && kind != "empty" {
			t.Errorf("%s: %v, %v", kind, about, err)
		}
		again, _ := made.make(every, Sample{Kind: kind, Ending: "txt", Size: 2})
		if !slices.Equal(again, paths) {
			t.Errorf("%s was made twice", kind)
		}
	}
	if _, err := os.Stat(left); err == nil {
		t.Error("what was left over is there still")
	}
	for _, wrong := range []Sample{
		{Kind: "wrong"}, {Kind: "several", Ending: "png"}, {Kind: "large", Ending: "png"}, {Kind: "large", Ending: "png", Size: mostMegabytes + 1},
		{Kind: "right", Ending: "../x"}, {Kind: "right"}, {Kind: "real", Ending: "png"},
	} {
		if paths, err := made.make(every, wrong); err == nil {
			t.Errorf("%+v gives %v", wrong, paths)
		}
	}
	made.clear()
	if _, err := os.Stat(made.folder); err == nil {
		t.Error("they are there still")
	}
}
