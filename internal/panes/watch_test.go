package panes

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestWhichFilesAreASites(t *testing.T) {
	folder := t.TempDir()
	for _, name := range []string{"index.html", "css/shop.css", "node_modules/a/index.js", ".git/HEAD", ".env", "css/shop.css~", "x.tmp", "deep/er/logo.svg"} {
		path := filepath.Join(folder, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	before, err := glanceAt(context.Background(), folder)
	names := []string{}
	for path := range before {
		name, _ := filepath.Rel(folder, path)
		names = append(names, filepath.ToSlash(name))
	}
	slices.Sort(names)
	if want := []string{"css/shop.css", "deep/er/logo.svg", "index.html"}; err != nil || !slices.Equal(names, want) {
		t.Errorf("found %v, %v", names, err)
	}
	if err := os.WriteFile(filepath.Join(folder, "index.html"), []byte("another"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(folder, "css", "shop.css")); err != nil {
		t.Fatal(err)
	}
	after, _ := glanceAt(context.Background(), folder)
	if got := differing(before, after); len(got) != 2 {
		t.Errorf("%v changed", got)
	}
}

func TestThePanesLoadWhenFilesChange(t *testing.T) {
	ctx, s, _ := running(t)
	folder := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(folder, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("shop.css", "h1 { color: rgb(1, 1, 1) }")
	write("index.html", `<!doctype html><link rel="stylesheet" href="shop.css"><h1>One</h1><div style="height: 3000px"></div>`)
	files := http.FileServer(http.Dir(folder))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "max-age=3600") // The browser would rather not ask again.
		files.ServeHTTP(w, r)
	}))
	defer server.Close()
	told := make(chan Watched, 10)
	s.tell.Watched = func(watched Watched) { told <- watched }
	next := func() string {
		t.Helper()
		select {
		case got := <-told:
			return fmt.Sprintf("%s and %d more, styles %v %s", strings.Join(got.Changed, " "), got.More, got.Styles, got.Problem)
		case <-time.After(15 * time.Second):
			t.Fatal("nothing was told")
			return ""
		}
	}
	if _, err := s.Open(ctx, server.URL); err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)

	chosen := []string{}
	s.tell.ChooseFiles = func(files Files) ([]string, error) {
		if !files.Folder {
			t.Error("a file was asked for")
		}
		return chosen, nil
	}
	if got, err := s.Watch(ctx); err != nil || got.Folder != "" {
		t.Errorf("with none chosen: %+v, %v", got, err)
	}
	chosen = []string{folder}
	if got, err := s.Watch(ctx); err != nil || got.Folder != folder {
		t.Fatalf("%+v, %v", got, err)
	}

	looks := "[document.querySelector('h1').textContent, getComputedStyle(document.querySelector('h1')).color, String(window.stayed), scrollY, document.querySelectorAll('link').length].join()"
	for _, id := range []int{1, 5} {
		ask(ctx, t, s, id, "window.stayed = true; scrollTo(0, 700)")
	}
	write("shop.css", "h1 { color: rgb(2, 2, 2) }")
	if got := next(); got != "shop.css and 0 more, styles true " {
		t.Errorf("of a stylesheet: %s", got)
	}
	for _, id := range []int{1, 5} {
		if got := ask(ctx, t, s, id, looks); got != `"One,rgb(2, 2, 2),true,700,1"` {
			t.Errorf("pane %d has %s", id, got)
		}
	}

	write("index.html", `<!doctype html><link rel="stylesheet" href="shop.css"><h1>Two</h1>`)
	write("shop.css", "h1 { color: rgb(3, 3, 3) }")
	if got := next(); got != "index.html shop.css and 0 more, styles false " {
		t.Errorf("of both: %s", got)
	}
	s.Settle(ctx)
	eventually(ctx, t, "the page is another", func() bool { return ask(ctx, t, s, 5, looks) == `"Two,rgb(3, 3, 3),undefined,0,1"` })

	// CSS that brings in more of it can't be changed alone.
	write("more.css", "h1 { color: rgb(4, 4, 4) }")
	write("shop.css", "@import 'more.css';")
	next()
	s.Settle(ctx)
	eventually(ctx, t, "it has the CSS that is brought in", func() bool { return ask(ctx, t, s, 5, looks) == `"Two,rgb(4, 4, 4),undefined,0,1"` })
	write("more.css", "h1 { color: rgb(5, 5, 5) }")
	if got := next(); got != "more.css and 0 more, styles false " {
		t.Errorf("of what is brought in: %s", got)
	}
	s.Settle(ctx)
	eventually(ctx, t, "it has the new one", func() bool { return ask(ctx, t, s, 5, looks) == `"Two,rgb(5, 5, 5),undefined,0,1"` })

	s.Unwatch()
	write("shop.css", "h1 { color: rgb(6, 6, 6) }")
	select {
	case got := <-told:
		t.Errorf("after it ended %+v was told", got)
	case <-time.After(3 * glance):
	}
	if _, err := s.watchFolder(ctx, filepath.Join(folder, "none")); err == nil {
		t.Error("a folder that isn't there is watched")
	}
}
