package panes

import (
	"bytes"
	"context"
	"fmt"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSeeingAPageAsOthersDo(t *testing.T) {
	ctx, s, _ := running(t)
	const red = `<!doctype html><meta name="viewport" content="width=device-width"><body style="margin: 0; background: #f00">`
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		page := red
		if r.URL.Path == "/" { // The frame is from another site, and so runs apart from the page.
			page += `<div style="height: 200px"></div><iframe style="border: 0; display: block; width: 100%; height: 200px" src="` + strings.Replace(server.URL, "127.0.0.1", "localhost", 1) + `/frame"></iframe>`
		}
		_, _ = w.Write([]byte(page))
	}))
	defer server.Close()
	if _, err := s.Open(ctx, server.URL); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	seen := func(ctx context.Context, id int) string {
		data, err := s.Picture(ctx, id, "")
		if err != nil {
			return err.Error()
		}
		drawn, err := jpeg.Decode(bytes.NewReader(data))
		if err != nil {
			return err.Error()
		}
		looks := func(y int) string {
			r, g, b, _ := drawn.At(100, y).RGBA()
			switch {
			case r>>8 > 245 && g>>8 < 10 && b>>8 < 10:
				return "red"
			case max(r, g, b)-min(r, g, b) < 6<<8:
				return "grey"
			}
			return fmt.Sprint(r>>8, g>>8, b>>8)
		}
		return looks(100) + " and " + looks(300)
	}
	becomes := func(id int, want string) {
		t.Helper()
		eventually(ctx, t, fmt.Sprintf("pane %d is %s", id, want), func() bool { return seen(ctx, id) == want })
	}
	becomes(1, "red and red")
	if err := s.See(ctx, "grey"); err != nil {
		t.Fatal(err)
	}
	becomes(1, "grey and grey")
	becomes(6, "grey and grey")

	// It holds for pages and panes that come later.
	if _, err := s.Open(ctx, server.URL+"/?again"); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	becomes(1, "grey and grey")
	added, err := s.Add(ctx, Pane{Width: 500, Height: 500})
	if err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	becomes(added.ID, "grey and grey")

	if err := s.See(ctx, ""); err != nil {
		t.Fatal(err)
	}
	becomes(1, "red and red")
	becomes(added.ID, "red and red")
	for _, sight := range []string{"red", "green", "blue", "blur", "sun"} {
		if err := s.See(ctx, sight); err != nil {
			t.Errorf("%s: %v", sight, err)
		}
	}
	if s.See(ctx, "none") == nil {
		t.Error("there is a sight called none")
	}
}
