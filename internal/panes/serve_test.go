package panes

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/risadams/panesthesia/internal/chromium"
)

// folderOf makes a folder of files, given as names and contents by turns.
func folderOf(t *testing.T, files ...string) string {
	t.Helper()
	folder := t.TempDir()
	for i := 0; i+1 < len(files); i += 2 {
		put(t, filepath.Join(folder, files[i]), files[i+1])
	}
	return folder
}

func put(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestAFolderIsOpened(t *testing.T) {
	ctx, s, _ := running(t)
	site := filepath.Join(folderOf(t,
		"site/index.html", `<link rel="stylesheet" href="/look.css"><p>Bread</p><a href="about">About</a>`,
		"site/look.css", "p { color: rgb(1, 2, 3) }",
		"site/about.html", "<p>About us</p>"), "site")
	s.tell.ChooseFolder = func() (string, error) { return site, nil }
	at, err := s.OpenFolder(ctx)
	if err != nil || !strings.HasPrefix(at, "http://127.0.0.1:") {
		t.Fatalf("%q, %v", at, err)
	}
	seen := func(want string) {
		t.Helper()
		for _, pane := range reference {
			eventually(ctx, t, fmt.Sprintf("pane %d shows %s", pane.ID, want), func() bool {
				return ask(ctx, t, s, pane.ID, "(p => p ? p.textContent + ' ' + getComputedStyle(p).color : '')(document.querySelector('p'))") == fmt.Sprintf("%q", want)
			})
		}
	}
	seen("Bread rgb(1, 2, 3)")
	if got := s.Watched().Folder; got != site {
		t.Errorf("it watches %q", got)
	}
	put(t, filepath.Join(site, "look.css"), "p { color: rgb(30, 20, 10) }")
	seen("Bread rgb(30, 20, 10)")

	// A build removes the folder, and makes it anew.
	if err := os.RemoveAll(site); err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * glance)
	put(t, filepath.Join(site, "index.html"), "<p>Rye</p>")
	seen("Rye rgb(0, 0, 0)")

	// A page is opened by its path as well, and a page that has gone is said to be.
	put(t, filepath.Join(site, "about.html"), "<p>About us</p>")
	if at, err = s.Open(ctx, `"`+filepath.Join(site, "about.html")+`"`); err != nil || !strings.HasSuffix(at, "/about.html") {
		t.Errorf("%q, %v", at, err)
	}
	seen("About us rgb(0, 0, 0)")
	s.Settle(ctx)
	if _, err := s.Open(ctx, filepath.Join(site, "none.html")); err == nil || !strings.Contains(err.Error(), "there is no none.html") {
		t.Error(err)
	}

	// The next launch has it at the same address, though nothing has it running.
	if err := s.ServiceShutdown(); err != nil {
		t.Fatal(err)
	}
	next := NewService(chromium.Find, filepath.Dir(s.kept.path), s.tell)
	t.Cleanup(func() { _ = next.ServiceShutdown() })
	if _, err := next.Panes(ctx); err != nil {
		t.Fatal(err)
	}
	if again, err := next.Resume(ctx); err != nil || again != at {
		t.Errorf("it opened %q, not %q, %v", again, at, err)
	}
	s = next
	seen("About us rgb(0, 0, 0)")
}

// The folder turns away other sites, and the app's own checks come from none.
func TestAFoldersLinksAndPictureAreChecked(t *testing.T) {
	ctx, s, _ := running(t)
	var card bytes.Buffer
	if err := png.Encode(&card, image.NewRGBA(image.Rect(0, 0, 1200, 630))); err != nil {
		t.Fatal(err)
	}
	site := folderOf(t,
		"index.html", `<meta property="og:image" content="/card.png"><a href="about">About</a><a href="gone">Gone</a>`,
		"about.html", "About", "card.png", card.String(), "robots.txt", "User-agent: *\nDisallow: /", ".env", "secret")
	at, err := s.Open(ctx, site)
	if err != nil {
		t.Fatal(err)
	}
	s.Settle(ctx)
	for page, want := range map[string]int{"about": 200, "about.html": 200, "gone": 404, ".env": 404} {
		if got, err := s.Follow(ctx, at+page); err != nil || got != (Followed{Status: want}) {
			t.Errorf("%s: %+v, %v", page, got, err)
		}
	}
	found, err := s.Behind(ctx, 1)
	if err != nil || found.Picture.Width != 1200 || found.Picture.Height != 630 || found.Robots != "closed" {
		t.Errorf("%d × %d, robots %s, %v", found.Picture.Width, found.Picture.Height, found.Robots, err)
	}
}

func TestAFolderKeepsItsAddress(t *testing.T) {
	folder, path := folderOf(t, "index.html", "Bread"), filepath.Join(t.TempDir(), "folders.json")
	one := &served{path: path}
	port, err := one.serve(folder)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := one.serve(folder); err != nil || again != port {
		t.Errorf("it moved to %d, %v", again, err)
	}
	one.close()
	at := fmt.Sprintf("http://127.0.0.1:%d/a?b=c#d", port)
	two := &served{path: path}
	if got, err := two.again(at); err != nil || got != at {
		t.Errorf("%q, %v", got, err)
	}
	two.close()

	// Something else has its port.
	taken, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		t.Skip("the port was taken before the test could take it")
	}
	defer func() { _ = taken.Close() }()
	three := &served{path: path}
	defer three.close()
	got, err := three.again(at)
	if parsed, _ := url.Parse(got); err != nil || got == at || parsed.RequestURI() != "/a?b=c" {
		t.Errorf("%q, %v", got, err)
	}
	for _, other := range []string{"http://127.0.0.1:1/", "http://localhost/", "https://example.com/", "http://[::1"} {
		if same, err := three.again(other); same != other || err != nil {
			t.Errorf("%q became %q, %v", other, same, err)
		}
	}
	if err := os.RemoveAll(folder); err != nil {
		t.Fatal(err)
	}
	four := &served{path: path}
	if _, err := four.again(got); err == nil || !strings.Contains(err.Error(), "there is no folder") {
		t.Error(err)
	}
}

func TestWhatAFolderAnswers(t *testing.T) {
	outside := folderOf(t, "secret.txt", "secret")
	folder := folderOf(t, "index.html", "home", "about.html", "about", "sub/index.html", "sub", "app.js", "1", ".env", "secret", ".git/config", "secret", ".well-known/x.txt", "known", "bare/x.txt", "x")
	linked := os.Symlink(filepath.Join(outside, "secret.txt"), filepath.Join(folder, "link.txt")) == nil
	served := &served{path: filepath.Join(t.TempDir(), "folders.json")}
	defer served.close()
	port, err := served.serve(folder)
	if err != nil {
		t.Fatal(err)
	}
	host := fmt.Sprintf("127.0.0.1:%d", port)
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for _, step := range []struct {
		method, path string
		headers      map[string]string
		status       int
		kind, body   string
	}{
		{"GET", "/", nil, 200, "text/html; charset=utf-8", "home"},
		{"HEAD", "/", nil, 200, "text/html; charset=utf-8", ""},
		{"GET", "/about", nil, 200, "text/html; charset=utf-8", "about"},
		{"GET", "/app.js", nil, 200, "text/javascript; charset=utf-8", "1"},
		{"GET", "/sub/", nil, 200, "text/html; charset=utf-8", "sub"},
		{"GET", "/sub", nil, 302, "", ""},
		{"GET", "/.well-known/x.txt", nil, 200, "text/plain; charset=utf-8", "known"},
		{"GET", "/bare/", nil, 404, "", ""},
		{"GET", "/none.png", nil, 404, "", ""},
		{"GET", "/favicon.ico", nil, 204, "", ""},
		{"GET", "/.env", nil, 404, "", ""},
		{"GET", "/.git/config", nil, 404, "", ""},
		{"GET", "/%2egit/config", nil, 404, "", ""},
		{"GET", "/sub/..%2f.env", nil, 404, "", ""},
		{"GET", "/..%2f..%2f" + filepath.Base(outside) + "/secret.txt", nil, 404, "", ""},
		{"GET", "/..%5c" + filepath.Base(outside) + "%5csecret.txt", nil, 404, "", ""},
		{"GET", "/link.txt", nil, 404, "", ""},
		{"POST", "/", nil, 405, "", ""},
		{"GET", "/", map[string]string{"Host": "evil.example"}, 403, "", ""},
		{"GET", "/app.js", map[string]string{"Sec-Fetch-Site": "cross-site", "Sec-Fetch-Mode": "no-cors"}, 403, "", ""},
		{"GET", "/", map[string]string{"Sec-Fetch-Site": "cross-site", "Sec-Fetch-Mode": "navigate"}, 200, "", "home"},
	} {
		if step.path == "/link.txt" && !linked {
			continue // This system doesn't let a test make one.
		}
		request, err := http.NewRequestWithContext(t.Context(), step.method, "http://"+host+step.path, nil)
		if err != nil {
			t.Fatal(err)
		}
		for name, value := range step.headers {
			if name == "Host" {
				request.Host = value
			}
			request.Header.Set(name, value)
		}
		got, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(got.Body)
		_ = got.Body.Close()
		if got.StatusCode != step.status || step.kind != "" && got.Header.Get("Content-Type") != step.kind || step.status == 200 && string(body) != step.body || strings.Contains(string(body), "secret") {
			t.Errorf("%s %s %v: %d %s %q", step.method, step.path, step.headers, got.StatusCode, got.Header.Get("Content-Type"), body)
		}
		if step.path == "/sub" && got.Header.Get("Location") != "/sub/" {
			t.Errorf("sent on to %s", got.Header.Get("Location"))
		}
	}
	if other, err := net.DialTimeout("tcp", fmt.Sprintf("[::1]:%d", port), time.Second); err == nil {
		_ = other.Close()
		t.Error("it is heard at another address")
	}
}

func TestFoldersThatAreNoSite(t *testing.T) {
	s := &Service{}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip(err)
	}
	for folder, want := range map[string]string{
		home: "much more than a site", filepath.Dir(home): "much more than a site", filepath.VolumeName(home) + string(filepath.Separator): "much more than a site",
		folderOf(t, "readme.md", "x", "sub/index.html", "x"): "no page in that folder", filepath.Join(home, "no such folder at all"): "there is no folder",
	} {
		if at, err := s.openPath(t.Context(), folder, ""); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %q, %v", folder, at, err)
		}
	}
	if first, err := firstPage(folderOf(t, "b.html", "", "a.HTM", "", "c.txt", "")); err != nil || first != "a.HTM" {
		t.Errorf("the first is %q, %v", first, err)
	}
}

func TestWhatIsAPath(t *testing.T) {
	type found struct{ folder, page string }
	cases := map[string]found{"localhost:5173": {}, "https://example.com/index.html": {}, "//localhost:3000/x": {}, "example.com/index.html": {}, "": {}, "file://elsewhere/share/x.html": {}, "site": {}, "./site/index.html": {}}
	if runtime.GOOS == "windows" {
		for typed, want := range map[string]found{
			`C:\site`: {`C:\site`, ""}, `"C:\my site\index.html"`: {`C:\my site`, "index.html"}, "c:/site/": {`c:\site`, ""}, "file:///C:/my%20site/a.HTML": {`C:\my site`, "a.HTML"}, `\site`: {},
		} {
			cases[typed] = want
		}
	} else {
		for typed, want := range map[string]found{
			"/srv/site": {"/srv/site", ""}, "/srv/my site/index.html": {"/srv/my site", "index.html"}, "file:///srv/my%20site/a.html": {"/srv/my site", "a.html"},
		} {
			cases[typed] = want
		}
	}
	for typed, want := range cases {
		if folder, page, is := onDisk(typed); (found{folder, page}) != want || is != (want.folder != "") {
			t.Errorf("%q is %q, %q, %v", typed, folder, page, is)
		}
	}
}
