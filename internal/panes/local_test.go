package panes

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

// listening serves on one of this computer's own addresses, and returns the port.
func listening(t *testing.T, on string, handler http.HandlerFunc) int {
	t.Helper()
	listener, err := net.Listen("tcp", net.JoinHostPort(on, "0"))
	if err != nil {
		t.Skip(err)
	}
	server := &httptest.Server{Listener: listener, Config: &http.Server{Handler: handler}} //nolint:gosec // It is asked by this test alone.
	server.Start()
	t.Cleanup(server.Close)
	return listener.Addr().(*net.TCPAddr).Port
}

func addressOf(port int) string { return fmt.Sprintf("http://localhost:%d/", port) }

func showing(kind, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", kind)
		_, _ = io.WriteString(w, body)
	}
}

func TestSitesThatRunHereAreFound(t *testing.T) {
	var followed atomic.Bool
	next := listening(t, "127.0.0.1", func(http.ResponseWriter, *http.Request) { followed.Store(true) })
	silent, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer silent.Close() //nolint:errcheck // It is a test's.
	ports := []int{
		listening(t, "127.0.0.1", showing("text/html; charset=utf-8", "<!doctype html><title>\n  The B&amp;B\u202e bakery\n</title>")),
		listening(t, "::1", showing("text/html", "<h1>No title</h1>")),
		listening(t, "127.0.0.1", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, addressOf(next), http.StatusFound)
		}),
		listening(t, "127.0.0.1", showing("application/json", "{}")),
		silent.Addr().(*net.TCPAddr).Port,
	}
	got := runningOn(t.Context(), ports)
	want := []Local{{addressOf(ports[0]), "The B&B bakery"}, {addressOf(ports[1]), ""}, {addressOf(ports[2]), ""}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
	if followed.Load() {
		t.Error("it went where a site led")
	}
}

func TestATitleIsOneLine(t *testing.T) {
	for page, want := range map[string]string{
		"":            "",
		"<title>open": "",
		`<TITLE lang="en">A  b</title><title>c</title>`:   "A b",
		"<title>" + strings.Repeat("é", 200) + "</title>": strings.Repeat("é", 99) + "…",
	} {
		if got := titleIn([]byte(page)); got != want {
			t.Errorf("%.40q is titled %q", page, got)
		}
	}
}
