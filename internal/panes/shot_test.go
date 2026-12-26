package panes

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestAPictureToCopy(t *testing.T) {
	ctx, s, _ := running(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = fmt.Fprint(w, `<!doctype html><meta name="viewport" content="width=device-width"><body style="margin:0;background:#fff"><div id="a" style="margin:20px 10px;width:100px;height:50px;background:#080"></div>
			<div id="long" style="width:60px;height:3000px;background:linear-gradient(#080 50%,#008 50%)"></div>`)
	}))
	defer server.Close()
	if _, err := s.Open(ctx, server.URL); err != nil {
		t.Fatal(err)
	}
	ready(ctx, t, s, 1, "/")
	shoot := func(element bool, density float64) (Shot, image.Image) {
		t.Helper()
		shot, err := s.Shoot(ctx, 1, element, density)
		if err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/frames?shot=%d", shot.Number), nil))
		if w.Header().Get("Content-Type") != "image/png" {
			t.Errorf("it is sent as %q", w.Header().Get("Content-Type"))
		}
		picture, err := png.Decode(w.Body)
		if err != nil {
			t.Fatal(err)
		}
		return shot, picture
	}
	green := func(picture image.Image, x, y int) bool {
		r, g, b, _ := picture.At(x, y).RGBA()
		return r>>8 < 10 && g>>8 > 120 && b>>8 < 10
	}

	pane := s.panes[0]
	if _, err := s.Shoot(ctx, 1, true, 1); err == nil {
		t.Error("an element was pictured, and none is picked")
	}
	shot, picture := shoot(false, 2)
	if shot.Width != pane.Width || shot.Height != pane.Height || picture.Bounds().Dx() != 2*pane.Width || picture.Bounds().Dy() != 2*pane.Height || !green(picture, 24, 44) || green(picture, 16, 36) {
		t.Errorf("what is in sight is %+v, and %v large", shot, picture.Bounds())
	}
	if _, err := s.Point(ctx, 1, 50, 40, true); err != nil {
		t.Fatal(err)
	}
	shot, picture = shoot(true, 1)
	if shot.Width != 100 || shot.Height != 50 || picture.Bounds().Dx() != 100 || !green(picture, 0, 0) || !green(picture, 99, 49) {
		t.Errorf("the element is %+v, and %v large", shot, picture.Bounds())
	}
	if _, err := s.Point(ctx, 1, 30, 200, true); err != nil {
		t.Fatal(err)
	}
	if shot, picture = shoot(true, 1); shot.Height != 3000 || !green(picture, 30, 1400) || green(picture, 30, 2900) {
		t.Errorf("an element longer than its pane is %+v", shot)
	}
}

func TestSavingAMarkedPicture(t *testing.T) {
	to := filepath.Join(t.TempDir(), "marked.png")
	var named string
	s := NewService(nil, t.TempDir(), Tell{Save: func(name string) (string, error) {
		named = name
		return to, nil
	}})
	var file bytes.Buffer
	if err := png.Encode(&file, image.NewGray(image.Rect(0, 0, 30, 20))); err != nil {
		t.Fatal(err)
	}
	if saved, err := s.SaveShot(1, file.Bytes()); err != nil || !saved || named != "page 30x20.png" {
		t.Errorf("saved %v as %q (%v)", saved, named, err)
	}
	if kept, err := os.ReadFile(to); err != nil || !bytes.Equal(kept, file.Bytes()) {
		t.Errorf("the file has %d bytes (%v)", len(kept), err)
	}
	if _, err := s.SaveShot(1, []byte("MZ")); err == nil {
		t.Error("something else than a picture was saved")
	}
	s.tell.Save = func(string) (string, error) { return "", nil }
	if saved, err := s.SaveShot(1, file.Bytes()); saved || err != nil {
		t.Errorf("with no wish to, it says %v (%v)", saved, err)
	}
}
