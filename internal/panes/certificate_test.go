package panes

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// secured serves a page over https with a certificate that nobody trusts.
func secured(t *testing.T, body string) string {
	t.Helper()
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		_, _ = w.Write([]byte(body))
	}))
	server.Config.ErrorLog = log.New(io.Discard, "", 0) // It says that every pane hung up.
	server.StartTLS()
	t.Cleanup(server.Close)
	return server.URL
}

func TestASiteNearbyWithACertificateOfItsOwn(t *testing.T) {
	ctx, s, _ := running(t)
	a := askerOf(s)
	other := secured(t, "loaves")
	site := secured(t, fmt.Sprintf(`<body><p>Bread</p><script>window.got = []; for (const at of ['/a', '/b']) fetch('%s' + at).then(answer => answer.text()).then(text => got.push(text), () => got.push('refused'))</script>`, other))
	host := strings.TrimPrefix(site, "https://")

	open := func(address string) chan error {
		opened := make(chan error, 1)
		go func() { _, err := s.Open(ctx, address); opened <- err }()
		return opened
	}
	wanted := func(host string) Question {
		t.Helper()
		eventually(ctx, t, "asked about "+host, func() bool { q := a.current(); return q.Kind == "certificate" && q.Site == host })
		return a.current()
	}
	answer := func(q Question, fine bool) {
		t.Helper()
		if err := s.Answer(ctx, q.ID, Answer{OK: fine}); err != nil {
			t.Fatal(err)
		}
	}

	opened := open(site)
	q := wanted(host)
	if q.Message != "ERR_CERT_AUTHORITY_INVALID" {
		t.Errorf("asked %+v", q)
	}
	if got, err := s.Follow(ctx, site); err != nil || got.Problem != "certificate" {
		t.Errorf("a link there, before: %+v, %v", got, err)
	}
	answer(q, false)
	if err := <-opened; err == nil || !strings.Contains(err.Error(), "the certificate of "+host) {
		t.Errorf("refused, it says %v", err)
	}
	if a.count() != 1 {
		t.Errorf("asked %d times", a.count())
	}

	// Opening it again asks again, and then about what the page wants from elsewhere.
	opened = open(site)
	answer(wanted(host), true)
	if err := <-opened; err != nil {
		t.Fatal(err)
	}
	elsewhere := strings.TrimPrefix(other, "https://")
	answer(wanted(elsewhere), false)
	for _, pane := range reference {
		eventually(ctx, t, fmt.Sprintf("pane %d is there without them", pane.ID), func() bool { return ask(ctx, t, s, pane.ID, "String(window.got)") == `"refused,refused"` })
	}
	if a.count() != 3 {
		t.Errorf("asked %d times", a.count())
	}
	opened = open(site)
	answer(wanted(elsewhere), true)
	if err := <-opened; err != nil {
		t.Fatal(err)
	}
	for _, pane := range reference {
		eventually(ctx, t, fmt.Sprintf("pane %d has it all", pane.ID), func() bool { return ask(ctx, t, s, pane.ID, "String(window.got)") == `"loaves,loaves"` })
	}
	if err := <-open(site); err != nil || a.count() != 4 {
		t.Errorf("once it is trusted: %v, asked %d times", err, a.count())
	}
	if got, err := s.Follow(ctx, site); err != nil || got.Status != 200 {
		t.Errorf("a link there: %+v, %v", got, err)
	}
}

func TestAQuestionGoesWithItsPage(t *testing.T) {
	ctx, s, site := running(t)
	a := askerOf(s)
	secret := secured(t, "Bread")
	go func() { _, _ = s.Open(ctx, secret) }()
	eventually(ctx, t, "asked", func() bool { return a.current().Kind == "certificate" }) // The others wait for the one that asks.
	openQuestions(ctx, t, s, site)
	eventually(ctx, t, "nothing is asked", func() bool { return a.current().Kind == "" })
	pressNamed(ctx, t, s, 5, "one")
	eventually(ctx, t, "asked", func() bool { return a.current().Kind == "files" && len(a.current().Panes) == len(reference) })
	openQuestions(ctx, t, s, site)
	eventually(ctx, t, "nothing is asked", func() bool { return a.current().Kind == "" })
}

func TestOnlySitesNearbyAreAskedAbout(t *testing.T) {
	for host, want := range map[string]bool{
		"localhost": true, "shop.localhost": true, "127.0.0.1": true, "192.168.1.20": true, "10.0.0.5": true, "::1": true,
		"8.8.8.8": false, "2001:4860:4860::8888": false, "": false, "no-such-name.invalid": false,
	} {
		start := time.Now()
		if got := nearby(t.Context(), host); got != want {
			t.Errorf("%q: %v", host, got)
		}
		if time.Since(start) > naming+time.Second {
			t.Errorf("%q took %v", host, time.Since(start))
		}
	}
}
