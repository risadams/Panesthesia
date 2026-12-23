package fixtures_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/risadams/panesthesia/internal/chromium"
	"github.com/risadams/panesthesia/internal/fixtures"
)

func get(t *testing.T, path string) (int, string) {
	t.Helper()
	w := httptest.NewRecorder()
	fixtures.Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	body, err := io.ReadAll(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	return w.Code, string(body)
}

func TestEveryPageIsTheSameEachTimeAndAsksForNothingElsewhere(t *testing.T) {
	_, index := get(t, "/")
	for _, page := range fixtures.Pages() {
		code, first := get(t, page.Path)
		if _, second := get(t, page.Path); code != http.StatusOK || first != second {
			t.Errorf("%s: status %d, or different the second time", page.Path, code)
		}
		if strings.Contains(first, "://") {
			t.Errorf("%s names another address", page.Path)
		}
		if !strings.Contains(index, `href="`+page.Path+`"`) {
			t.Errorf("%s isn't in the list", page.Path)
		}
	}
	for path, want := range map[string]int{"/picture/1": 200, "/picture/0": 404, "/picture/x": 404, "/nothing": 404} {
		if code, _ := get(t, path); code != want {
			t.Errorf("%s: status %d, want %d", path, code, want)
		}
	}
}

// Each page is opened in the real browser at a phone's, a tablet's and a desktop's width, to
// check that it has the property it is there for.
func TestThePagesDoWhatTheySay(t *testing.T) {
	installed, err := chromium.Find()
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skip(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	t.Cleanup(cancel)
	browser, err := chromium.Start(ctx, installed, filepath.Join(t.TempDir(), "profile"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(browser.Close)
	server, err := fixtures.Serve()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Close() })

	const (
		shown   = `(n => { const e = document.querySelector('[data-fixture="' + n + '"]'); return !!e && e.checkVisibility(); })`
		columns = `getComputedStyle(document.querySelector('main')).gridTemplateColumns.split(' ').length`
		across  = `document.documentElement.scrollWidth > innerWidth`
		left    = `(n => document.querySelector('[data-fixture="' + n + '"]').getBoundingClientRect().left)`
	)
	for _, test := range []struct{ path, name, expression, phone, tablet, desktop string }{
		{"/text", "is long", `document.documentElement.scrollHeight > innerHeight * 5`, "true", "true", "true"},
		{"/text", "fits across", across, "false", "false", "false"},
		{"/pictures", "has all its pictures", `[...document.images].every(i => i.naturalWidth === 480)`, "true", "true", "true"},
		{"/animation", "keeps moving", `new Promise(r => { const o = document.querySelector('output'), was = +o.textContent; setTimeout(() => r(+o.textContent > was), 500) })`, "true", "true", "true"},
		{"/layout", "columns", columns, "1", "2", "3"},
		{"/sideways", "scrolls sideways", across, "true", "true", "true"},
		{"/repeated", "rows that share an id", `document.querySelectorAll('#row').length`, "20", "20", "20"},
		{"/moved", "is drawn the other way round", left + `('menu') > ` + left + `('aside')`, "false", "false", "true"},
		{"/moved", "where the search is", `document.querySelector('form').parentElement.dataset.fixture`, `"header"`, `"header"`, `"aside"`},
		{"/missing", "menu button", shown + `('menu-button')`, "true", "false", "false"},
		{"/missing", "links", shown + `('links')`, "false", "true", "true"},
		{"/flash", "changes when pressed", `(dispatchEvent(new MouseEvent('mousedown')), getComputedStyle(document.body).backgroundColor)`, `"rgb(255, 255, 255)"`, `"rgb(255, 255, 255)"`, `"rgb(255, 255, 255)"`},
		{"/missing", "offer", `!!document.querySelector('[data-fixture="offer"]')`, "false", "false", "true"},
	} {
		for width, want := range map[int]string{390: test.phone, 768: test.tablet, 1280: test.desktop} {
			if got := evaluate(ctx, t, browser, server.URL+test.path, width, test.expression); got != want {
				t.Errorf("%s at %d, %s: got %s, want %s", test.path, width, test.name, got, want)
			}
		}
	}
}

// evaluate opens an address at a width and returns what an expression comes to there, as JSON.
func evaluate(ctx context.Context, t *testing.T, browser *chromium.Browser, url string, width int, expression string) string {
	t.Helper()
	page, err := browser.NewPage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = page.Close(ctx) }()
	loaded := make(chan struct{}, 1)
	page.On("Page.loadEventFired", func(json.RawMessage) {
		select {
		case loaded <- struct{}{}:
		default:
		}
	})
	call := func(method string, params, result any) {
		t.Helper()
		if err := page.Call(ctx, method, params, result); err != nil {
			t.Fatal(err)
		}
	}
	call("Page.enable", nil, nil)
	call("Emulation.setDeviceMetricsOverride", map[string]any{"width": width, "height": 800, "deviceScaleFactor": 1, "mobile": false}, nil)
	call("Page.navigate", map[string]any{"url": url}, nil)
	select {
	case <-loaded:
	case <-ctx.Done():
		t.Fatalf("%s never loaded", url)
	}
	var answer struct {
		Result    struct{ Value json.RawMessage }
		Exception json.RawMessage `json:"exceptionDetails"`
	}
	call("Runtime.evaluate", map[string]any{"expression": expression, "returnByValue": true, "awaitPromise": true}, &answer)
	if answer.Exception != nil {
		t.Fatalf("%s: %s", url, answer.Exception)
	}
	return string(answer.Result.Value)
}
