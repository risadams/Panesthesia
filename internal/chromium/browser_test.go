package chromium

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestMain also plays the part of a Panesthesia that dies without closing its browser. See
// TestTheBrowserStopsWhenPanesthesiaDies.
func TestMain(m *testing.M) {
	if profile := os.Getenv("PANESTHESIA_TEST_DIE_WITH_PROFILE"); profile != "" {
		installed, err := Find()
		if err != nil {
			panic(err)
		}
		b, err := Start(context.Background(), installed, profile)
		if err != nil {
			panic(err)
		}
		fmt.Println("pid", b.process.Pid)
		select {} // Until the test kills this process.
	}
	os.Exit(m.Run())
}

// installed returns this computer's browser. Without one the test is skipped, except in CI,
// where every system has one and a skipped test would hide a fault in Find.
func installed(t *testing.T) Installed {
	t.Helper()
	found, err := Find()
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skip(err)
	}
	return found
}

// profileFolder is a folder for a profile that is removed afterwards. On Windows something else, such
// as a virus scanner, can hold on to a file in it for longer than t.TempDir waits.
func profileFolder(t *testing.T) string {
	t.Helper()
	folder, err := os.MkdirTemp("", "panesthesia-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for end := time.Now().Add(20 * time.Second); ; time.Sleep(100 * time.Millisecond) {
			if err = os.RemoveAll(folder); err == nil {
				return
			}
			if time.Now().After(end) {
				t.Error(err)
				return
			}
		}
	})
	return filepath.Join(folder, "profile")
}

func started(t *testing.T) *Browser {
	t.Helper()
	b, err := Start(soon(t), installed(t), profileFolder(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	return b
}

func TestAPageAnswersOverThePipe(t *testing.T) {
	b := started(t)
	t.Log("driving", b.Product)
	page, err := b.NewPage(soon(t))
	if err != nil {
		t.Fatal(err)
	}
	loaded := make(chan struct{}, 1)
	page.On("Page.loadEventFired", func(json.RawMessage) { loaded <- struct{}{} })
	if err := page.Call(soon(t), "Page.enable", nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := page.Call(soon(t), "Page.navigate", map[string]any{"url": "data:text/html,<title>Hello</title>"}, nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-loaded:
	case <-soon(t).Done():
		t.Fatal("the page never loaded")
	}
	var answer struct{ Result struct{ Value string } }
	if err := page.Call(soon(t), "Runtime.evaluate", map[string]any{"expression": "document.title"}, &answer); err != nil {
		t.Fatal(err)
	}
	if answer.Result.Value != "Hello" {
		t.Errorf("the title is %q", answer.Result.Value)
	}
	if err := page.Close(soon(t)); err != nil {
		t.Error(err)
	}
}

func TestNoDevToolsPortIsOpened(t *testing.T) {
	profile := profileFolder(t)
	b, err := Start(soon(t), installed(t), profile)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	// Chromium writes the number of any port it opens into this file.
	if _, err := os.Stat(filepath.Join(profile, "DevToolsActivePort")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the browser opened a DevTools port (%v)", err)
	}
}

func TestTheBrowserOpensNothingOfItsOwn(t *testing.T) {
	b := started(t)
	if _, err := b.NewPage(soon(t)); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Second) // Its start page and extensions would be there by now.
	var open struct {
		Targets []struct {
			Kind string `json:"type"`
			URL  string `json:"url"`
		} `json:"targetInfos"`
	}
	if err := b.Call(soon(t), "Target.getTargets", nil, &open); err != nil {
		t.Fatal(err)
	}
	for _, target := range open.Targets {
		if target.Kind != "browser_ui" && target.URL != "about:blank" && target.URL != seed {
			t.Errorf("it opened a %s at %s", target.Kind, target.URL)
		}
	}
}

// asksForModels tries each way a page has to make the browser fetch a machine learning model, and
// returns those that would.
const asksForModels = `(async () => {
	const would = []
	const languages = { sourceLanguage: 'en', targetLanguage: 'es' }
	for (const name of ['LanguageModel', 'Summarizer', 'Writer', 'Rewriter', 'Proofreader', 'LanguageDetector', 'Translator']) {
		const can = await self[name]?.availability(languages).catch(() => 'unavailable')
		if ((can ?? 'unavailable') !== 'unavailable') would.push(name)
	}
	const speech = self.SpeechRecognition ?? self.webkitSpeechRecognition
	const can = await speech?.available?.({ langs: ['en-US'], processLocally: true }).catch(() => 'unavailable')
	if ((can ?? 'unavailable') !== 'unavailable') would.push('speech')
	return isSecureContext ? would.join() : 'the page is not one that may ask'
})()`

func TestTheBrowserAsksForNothingOfItsOwn(t *testing.T) {
	installed(t)
	tried := map[string]bool{}
	for _, name := range []string{"Chrome", "Edge"} { // Each that is here.
		var those []Installed
		for _, one := range candidates() {
			if one.Name == name {
				those = append(those, one)
			}
		}
		if found, err := firstOf(those); err == nil {
			tried[name] = true
			t.Run(name, func(t *testing.T) { asksForNothing(t, found) })
		}
	}
	t.Log("tried", tried)
}

func asksForNothing(t *testing.T, found Installed) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<!doctype html><title>Here</title>"))
	}))
	defer server.Close()
	folder := profileFolder(t)
	usual := flags
	defer func() { flags = usual }()
	// The log leaves out cookies and the like, and nothing it tries leaves this computer.
	nowhere := "--host-resolver-rules=MAP * ~NOTFOUND , EXCLUDE 127.0.0.1"
	defer func(was []string) { edge = was }(edge)
	unreachable := map[string]bool{}
	if slices.Contains(flagsFor(found.Path), "--host-resolver-rules=MAP edge.microsoft.com ~NOTFOUND") {
		unreachable["edge.microsoft.com"] = true
	}
	edge = nil
	for _, start := range []string{"first", "second"} { // The second has a profile that was used.
		log := filepath.Join(filepath.Dir(folder), start+".json")
		flags = append(slices.Clone(usual), "--log-net-log="+log, nowhere)
		b, err := Start(soon(t), found, folder)
		if err != nil {
			t.Fatal(err)
		}
		defer b.Close()
		page, err := b.NewPage(soon(t))
		if err != nil {
			t.Fatal(err)
		}
		// This shows that the log would have it.
		if err := page.Call(soon(t), "Page.navigate", map[string]any{"url": "http://asked.test/"}, nil); err != nil {
			t.Fatal(err)
		}
		if err := page.Call(soon(t), "Page.navigate", map[string]any{"url": server.URL}, nil); err != nil {
			t.Fatal(err)
		}
		var would struct {
			Result  struct{ Value string }
			Problem any `json:"exceptionDetails"`
		}
		ask := map[string]any{"expression": asksForModels, "awaitPromise": true, "userGesture": true}
		if err := page.Call(soon(t), "Runtime.evaluate", ask, &would); err != nil || would.Problem != nil {
			t.Fatal(err, would.Problem)
		}
		if would.Result.Value != "" {
			t.Errorf("a page can make it fetch models: %s", would.Result.Value)
		}
		time.Sleep(6 * time.Second) // Without the flags for it, it has asked for something by now.
		b.Close()
		written, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		asked := map[string]bool{}
		for _, address := range regexp.MustCompile(`"url":"(?:https?|wss?)://([^/"]+)`).FindAllSubmatch(written, -1) {
			asked[string(address[1])] = true
		}
		if !asked["asked.test"] {
			t.Error("the log doesn't have what the page asked for")
		}
		for host := range asked {
			if host != "asked.test" && !strings.HasPrefix(host, "127.0.0.1:") && !unreachable[host] {
				t.Errorf("the %s time, it asked %s for something", start, host)
			}
		}
		var profile struct {
			Accounts []struct{} `json:"account_info"` // How many, and nothing about them.
		}
		settings, err := os.ReadFile(filepath.Join(folder, "Default", "Preferences"))
		if err == nil {
			err = json.Unmarshal(settings, &profile)
		}
		if err != nil || len(profile.Accounts) > 0 {
			t.Errorf("it signed in with %d accounts (%v)", len(profile.Accounts), err)
		}
	}
}

func TestEdgeCantFindItsListOfAds(t *testing.T) {
	var those []Installed
	for _, one := range candidates() {
		if one.Name == "Edge" {
			those = append(those, one)
		}
	}
	found, err := firstOf(those)
	if err != nil {
		t.Skip("there is no Edge here")
	}
	b, err := Start(soon(t), found, profileFolder(t))
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	page, err := b.NewPage(soon(t))
	if err != nil {
		t.Fatal(err)
	}
	var went struct {
		Problem string `json:"errorText"`
	}
	if err := page.Call(soon(t), "Page.navigate", map[string]any{"url": "https://edge.microsoft.com/"}, &went); err != nil {
		t.Fatal(err)
	}
	if went.Problem != "net::ERR_NAME_NOT_RESOLVED" {
		t.Errorf("it could be reached (%q)", went.Problem)
	}
}

func TestClosingEndsTheBrowserAndLaterCalls(t *testing.T) {
	profile := profileFolder(t)
	b, err := Start(soon(t), installed(t), profile)
	if err != nil {
		t.Fatal(err)
	}
	b.Close()
	b.Close() // A second time does no harm.
	// Every process has let go of the profile, so it can be used again, or removed, at once.
	if err := os.RemoveAll(profile); err != nil {
		t.Error(err)
	}
	if err := b.Call(soon(t), "Browser.getVersion", nil, nil); !errors.Is(err, ErrClosed) {
		t.Errorf("got %v, want ErrClosed", err)
	}
}

func TestTheBrowserStopsWhenPanesthesiaDies(t *testing.T) {
	installed(t)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	profile := profileFolder(t)
	cmd := exec.Command(self)
	cmd.Env = append(os.Environ(), "PANESTHESIA_TEST_DIE_WITH_PROFILE="+profile)
	cmd.Stderr = os.Stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatal("the other Panesthesia didn't start its browser: ", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "pid ")))
	if err != nil {
		t.Fatal(err)
	}
	if !running(pid) {
		t.Fatal("the browser isn't running to begin with")
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	// It takes under a second. On a Mac with several other browsers starting it has taken 55, and
	// it always went in the end.
	for deadline := time.Now().Add(90 * time.Second); running(pid); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(deadline) {
			if p, err := os.FindProcess(pid); err == nil {
				_ = p.Kill()
			}
			t.Fatal("the browser outlived Panesthesia")
		}
	}
	// The browser's helpers go a moment after it. Until they have, Windows won't let go of the
	// files they have open.
	for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		err := os.RemoveAll(profile)
		if err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("something still uses the browser's profile: ", err)
		}
	}
}

func TestAProgramThatIsntABrowserIsReported(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// This test's own program, asked for no tests, ends at once.
	if _, err := Start(soon(t), Installed{Name: "Impostor", Path: self}, t.TempDir()); err == nil || !strings.Contains(err.Error(), "Impostor stopped") {
		t.Errorf("got %v", err)
	}
}

func TestAProfileKeepsItsSettings(t *testing.T) {
	folder := t.TempDir()
	path := filepath.Join(folder, "Default", "Preferences")
	type settings struct {
		Download struct {
			Folder string `json:"default_directory"`
			Other  int    `json:"other"`
		} `json:"download"`
		Large    json.Number     `json:"large"`
		Spelling json.RawMessage `json:"spellcheck"`
	}
	read := func() (got settings) {
		t.Helper()
		written, err := os.ReadFile(path)
		if err == nil {
			err = json.Unmarshal(written, &got)
		}
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	for _, system := range []string{"windows", "linux"} {
		_ = os.Remove(path)
		if err := settle(folder, system); err != nil {
			t.Fatal(err)
		}
		if got := read(); got.Download.Folder != refused(folder) || (got.Spelling != nil) != (system == "linux") {
			t.Errorf("on %s: %+v", system, got)
		}
	}
	for _, was := range []string{`{"large":13425512123456789,"download":{"other":7,"default_directory":"C:/Users/someone/Downloads"}}`, "null", "{", ""} {
		left := filepath.Join(refused(folder), "left.tmp")
		if err := errors.Join(os.WriteFile(path, []byte(was), 0o600), os.WriteFile(left, nil, 0o600), settle(folder, "windows")); err != nil {
			t.Fatal(err)
		}
		got := read()
		if got.Download.Folder != refused(folder) || len(was) > 9 && (got.Download.Other != 7 || got.Large != "13425512123456789") {
			t.Errorf("from %q: %+v", was, got)
		}
		if _, err := os.Stat(left); err == nil {
			t.Error("what was left of a download stays")
		}
	}
}

// The browser makes a file before it refuses a download. It has to be among its own, and never stay.
func TestEveryDownloadIsRefused(t *testing.T) {
	installed(t)
	for _, name := range []string{"Chrome", "Edge"} {
		var those []Installed
		for _, one := range candidates() {
			if one.Name == name {
				those = append(those, one)
			}
		}
		found, err := firstOf(those)
		if err != nil {
			continue
		}
		t.Run(name, func(t *testing.T) { refusesDownloads(t, found, "") })
		t.Run(name+" in a session of its own", func(t *testing.T) { refusesDownloads(t, found, "session") })
		t.Run(name+" as an installed app", func(t *testing.T) { refusesDownloads(t, found, "installed") })
	}
}

func refusesDownloads(t *testing.T, found Installed, in string) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/attached":
			w.Header().Set("Content-Disposition", `attachment; filename="report.txt"`)
		case "/packed", "/large":
			w.Header().Set("Content-Type", "application/zip")
		default:
			w.Header().Set("Content-Type", "text/html")
		}
		_, _ = w.Write([]byte("a report"))
		if r.URL.Path == "/large" {
			for range 300 {
				_, _ = w.Write(make([]byte, 100_000))
			}
		}
	}))
	defer server.Close()
	folder := profileFolder(t)
	b, err := Start(soon(t), found, folder)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	var page *Page
	switch in {
	case "session":
		var session string
		if session, err = b.NewSession(soon(t)); err == nil {
			page, err = b.NewPageIn(soon(t), session)
		}
	case "installed":
		page, err = b.NewInstalledPage(soon(t))
	default:
		page, err = b.NewPage(soon(t))
	}
	if err != nil {
		t.Fatal(err)
	}
	begun := make(chan struct{}, 99)
	page.On("Page.downloadWillBegin", func(json.RawMessage) { begun <- struct{}{} })
	if err := page.Call(soon(t), "Page.enable", nil, nil); err != nil {
		t.Fatal(err)
	}

	var seen atomic.Bool
	over := make(chan struct{})
	defer close(over)
	go func() {
		for {
			select {
			case <-over:
				return
			case <-time.After(time.Millisecond):
				if found, _ := os.ReadDir(refused(folder)); len(found) > 0 {
					seen.Store(true)
				}
			}
		}
	}()
	for _, script := range []string{
		"location = '/attached'",
		"location = '/packed'",
		"location = '/large'",
		"Object.assign(document.createElement('a'), { href: '/page', download: 'page.html' }).click()",
		"Object.assign(document.createElement('a'), { href: 'data:text/plain,hello', download: 'hello.txt' }).click()",
		"Object.assign(document.createElement('a'), { href: URL.createObjectURL(new Blob(['x'.repeat(1e6)])), download: 'made.txt' }).click()",
		"document.body.append(Object.assign(document.createElement('iframe'), { src: '/attached' }))",
	} {
		if err := page.Call(soon(t), "Page.navigate", map[string]any{"url": server.URL}, nil); err != nil {
			t.Fatal(err)
		}
		time.Sleep(200 * time.Millisecond)
		if err := page.Call(soon(t), "Runtime.evaluate", map[string]any{"expression": script + "; 0", "userGesture": true}, nil); err != nil {
			t.Fatal(err)
		}
		select {
		case <-begun:
		case <-soon(t).Done():
			t.Fatalf("no download began: %s", script)
		}
		// It has made its file by then. On a busy computer it takes its time to remove it.
		time.Sleep(300 * time.Millisecond)
		left, _ := os.ReadDir(refused(folder))
		for until := time.Now().Add(10 * time.Second); len(left) > 0 && time.Now().Before(until); left, _ = os.ReadDir(refused(folder)) {
			time.Sleep(50 * time.Millisecond)
		}
		if len(left) > 0 {
			t.Errorf("%s left %s", script, left[0].Name())
		}
	}
	if !seen.Load() {
		t.Error("nothing was ever in its own folder, so it may be in the user's")
	}
	b.Close()
	if _, err := os.Stat(refused(folder)); err == nil {
		t.Error("the folder stays")
	}
}

func TestAPageIsShownAsAnInstalledApp(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<!doctype html><style>b { top: 1px } @media (display-mode: standalone) { b { top: 2px } }</style><b>x</b>"))
	}))
	defer server.Close()
	installed(t)
	for _, name := range []string{"Chrome", "Edge"} {
		var those []Installed
		for _, one := range candidates() {
			if one.Name == name {
				those = append(those, one)
			}
		}
		found, err := firstOf(those)
		if err != nil {
			continue
		}
		t.Run(name, func(t *testing.T) {
			b, err := Start(soon(t), found, profileFolder(t))
			if err != nil {
				t.Fatal(err)
			}
			defer b.Close()
			if err := b.KeepWindowsShut(soon(t)); err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"2px,1,true", "1px,1,true", "2px,1,true"} {
				open := b.NewInstalledPage
				if want[0] == '1' {
					open = b.NewPage
				}
				page, err := open(soon(t))
				if err != nil {
					t.Fatal(err)
				}
				if err := page.Call(soon(t), "Page.navigate", map[string]any{"url": server.URL}, nil); err != nil {
					t.Fatal(err)
				}
				var got struct {
					Result struct {
						Value string `json:"value"`
					} `json:"result"`
				}
				for got.Result.Value == "" {
					// A page has nothing before it, and nothing that opened it.
					_ = page.Call(soon(t), "Runtime.evaluate", map[string]any{"expression": "document.readyState == 'complete' && document.querySelector('b') ? [getComputedStyle(document.querySelector('b')).top, history.length > 2 ? history.length : 1, opener === null].join() : ''"}, &got)
				}
				if got.Result.Value != want {
					t.Errorf("got %s, want %s", got.Result.Value, want)
				}
			}
		})
	}
}
