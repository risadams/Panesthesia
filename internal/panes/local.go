package panes

import (
	"context"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
)

// Local is a site that answers on this computer.
type Local struct {
	Address string `json:"address"`
	Title   string `json:"title"` // What its page says it is, if it does.
}

// usualPorts are those that the servers people develop with take unless told otherwise, and the next
// few, which they go on to when that is taken.
var usualPorts = func() []int {
	ports := []int{1234, 1313, 2368, 3333, 4000, 4001, 4040, 4200, 4321, 4322, 4567, 5500, 5501, 6006, 7000, 8787, 8888, 9000, 9292}
	for _, many := range [][2]int{{3000, 3009}, {4173, 4176}, {5000, 5005}, {5173, 5180}, {8000, 8010}, {8080, 8090}} {
		for port := many[0]; port <= many[1]; port++ {
			ports = append(ports, port)
		}
	}
	slices.Sort(ports)
	return ports
}()

const (
	knocking  = 300 * time.Millisecond // Whatever listens on this computer answers at once.
	reading   = 1500 * time.Millisecond
	headOfOne = 64 << 10 // A title comes before this much of a page.
	longTitle = 100
)

var aTitle = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title`)

// Running asks the usual ports of this computer which of them show a page, and returns those by port.
// It asks no other computer, and starts and stops nothing.
func (s *Service) Running(ctx context.Context) []Local {
	return runningOn(ctx, usualPorts)
}

func runningOn(ctx context.Context, ports []int) []Local {
	found := make([]*Local, len(ports))
	var asked sync.WaitGroup
	for i, port := range ports {
		asked.Go(func() { found[i] = localAt(ctx, port) })
	}
	asked.Wait()
	all := []Local{}
	for _, one := range found {
		if one != nil {
			all = append(all, *one)
		}
	}
	return all
}

// localAt returns the site at a port, or nil if nothing there shows a page. A server may listen on
// either of the two addresses that localhost has.
func localAt(ctx context.Context, port int) *Local {
	ctx, cancel := context.WithTimeout(ctx, reading)
	defer cancel()
	address := fmt.Sprintf("http://localhost:%d/", port)
	for _, loopback := range []string{"127.0.0.1", "::1"} {
		dialer := net.Dialer{Timeout: knocking}
		client := http.Client{
			Transport: &http.Transport{
				// Whatever the address says, this is where it goes. No proxy is asked either.
				DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
					return dialer.DialContext(ctx, "tcp", net.JoinHostPort(loopback, fmt.Sprint(port)))
				},
				DisableKeepAlives: true,
			},
			// Where it leads may be another computer.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, http.NoBody)
		if err != nil {
			return nil
		}
		request.Header.Set("Accept", "text/html")
		answer, err := client.Do(request)
		if err != nil {
			continue
		}
		defer answer.Body.Close() //nolint:errcheck // It was only read.
		if answer.StatusCode >= 300 && answer.StatusCode < 400 {
			return &Local{Address: address}
		}
		if !strings.HasPrefix(answer.Header.Get("Content-Type"), "text/html") {
			continue
		}
		page, _ := io.ReadAll(io.LimitReader(answer.Body, headOfOne)) // What there is of it will do.
		return &Local{Address: address, Title: titleIn(page)}
	}
	return nil
}

// titleIn returns the title of a page in one line, without what doesn't show.
func titleIn(page []byte) string {
	in := aTitle.FindSubmatch(page)
	if in == nil {
		return ""
	}
	title := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if !unicode.IsPrint(r) || r == unicode.ReplacementChar {
			return -1
		}
		return r
	}, html.UnescapeString(string(in[1])))
	runes := []rune(strings.Join(strings.Fields(title), " "))
	if len(runes) > longTitle {
		runes = append(runes[:longTitle-1], '…')
	}
	return string(runes)
}
