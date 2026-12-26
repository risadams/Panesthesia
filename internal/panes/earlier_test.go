package panes

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"testing"
)

func painted(t *testing.T, width, height int, parts ...image.Rectangle) []byte {
	t.Helper()
	picture := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(picture, picture.Rect, image.White, image.Point{}, draw.Src)
	for _, part := range parts {
		draw.Draw(picture, part, image.NewUniform(color.RGBA{0, 128, 0, 255}), image.Point{}, draw.Src)
	}
	var file bytes.Buffer
	if err := png.Encode(&file, picture); err != nil {
		t.Fatal(err)
	}
	return file.Bytes()
}

func TestWhatDiffersBetweenTwoPictures(t *testing.T) {
	plain := painted(t, 400, 300)
	for name, test := range map[string]struct {
		now  []byte
		want []Box
	}{
		"nothing":            {plain, []Box{}},
		"one part":           {painted(t, 400, 300, image.Rect(10, 10, 30, 20)), []Box{{X: 8, Y: 8, Width: 24, Height: 16}}},
		"two that are near":  {painted(t, 400, 300, image.Rect(0, 0, 8, 8), image.Rect(24, 0, 32, 8)), []Box{{Width: 32, Height: 8}}},
		"two that are apart": {painted(t, 400, 300, image.Rect(0, 0, 8, 8), image.Rect(200, 200, 208, 208)), []Box{{Width: 8, Height: 8}, {X: 200, Y: 200, Width: 8, Height: 8}}},
		"a longer page":      {painted(t, 400, 340), []Box{{Y: 296, Width: 400, Height: 44}}},
	} {
		got, err := differences(plain, test.now)
		if err != nil || !reflect.DeepEqual(got.Boxes, test.want) || (got.Part > 0) != (len(test.want) > 0) {
			t.Errorf("%s: %+v (%v)", name, got, err)
		}
	}
}

func TestComparingAPageWithHowItWas(t *testing.T) {
	ctx, s, _ := running(t)
	if _, err := s.KeepEarlier(ctx); err == nil {
		t.Error("panes with no page were kept")
	}
	var later atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		colour := "#fff"
		if later.Load() {
			colour = "#080"
		}
		_, _ = fmt.Fprintf(w, `<!doctype html><meta name="viewport" content="width=device-width"><body style="margin:0"><p style="position:absolute;left:80px;top:1600px;width:40px;height:40px;margin:0;background:%s"></p><div style="height:2000px">Bread</div>`, colour)
	}))
	defer server.Close()
	if _, err := s.Open(ctx, server.URL); err != nil {
		t.Fatal(err)
	}
	for _, pane := range reference {
		ready(ctx, t, s, pane.ID, "/")
	}
	made, err := s.KeepEarlier(ctx)
	if err != nil || len(made.Sizes) != len(reference) || made.Address != server.URL+"/" || made.Bytes == 0 {
		t.Fatalf("kept %+v (%v)", made, err)
	}
	same, err := s.Compare(ctx, made.ID, 1)
	if err != nil || len(same.Boxes) != 0 || same.NowSize != (Size{reference[0].Width, 2000}) || same.Elsewhere {
		t.Errorf("a page that is as it was is %+v (%v)", same, err)
	}

	later.Store(true)
	if err := s.Go(ctx, "reload"); err != nil {
		t.Fatal(err)
	}
	eventually(ctx, t, "the page is another", func() bool {
		return ask(ctx, t, s, 1, "document.readyState + getComputedStyle(document.querySelector('p')).backgroundColor") == `"completergb(0, 136, 0)"`
	})
	other, err := s.Compare(ctx, made.ID, 1)
	if err != nil || !reflect.DeepEqual(other.Boxes, []Box{{X: 80, Y: 1600, Width: 40, Height: 40}}) {
		t.Errorf("the page differs by %+v (%v)", other, err)
	}
	for name, number := range map[string]uint64{"was": other.Was, "now": other.Now} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/frames?%s=%d", name, number), nil))
		picture, err := png.Decode(w.Body)
		if err != nil {
			t.Fatal(name, err)
		}
		if r, _, _, _ := picture.At(100, 1620).RGBA(); (r>>8 == 255) != (name == "was") {
			t.Errorf("%s is the other", name)
		}
	}

	wider := reference[0]
	wider.Width++
	if err := s.Change(ctx, wider); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Compare(ctx, made.ID, 1); err == nil {
		t.Error("a pane of another size was compared")
	}

	// Another launch has it, and it can be removed. Nothing but what is kept there can be.
	folder := filepath.Dir(s.earliers.folder)
	again := NewService(nil, folder, Tell{})
	if all, err := again.Earliers(); err != nil || !reflect.DeepEqual(all, []Earlier{made}) {
		t.Errorf("the next launch has %+v (%v)", all, err)
	}
	for _, id := range []string{"..", "../samples", "-1", "a"} {
		if err := again.RemoveEarlier(id); err == nil {
			t.Errorf("%q was removed", id)
		}
	}
	if err := again.RemoveEarlier(made.ID); err != nil {
		t.Fatal(err)
	}
	if all, err := again.Earliers(); err != nil || len(all) != 0 {
		t.Errorf("there is %+v left (%v)", all, err)
	}
	if left, _ := os.ReadDir(s.earliers.folder); len(left) != 0 {
		t.Errorf("there are %d folders left", len(left))
	}
}
