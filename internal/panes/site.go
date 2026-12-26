package panes

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Walk is which pages of a site are looked at, one after the other.
type Walk struct {
	From string `json:"from"` // The page to begin at, and to go back to. Its site is the one that is walked.
	// "links" to go where the pages lead, "sitemap" for those that the site lists, and "list" for List.
	By   string   `json:"by"`
	List []string `json:"list"` // As someone types them, one in each.
	Most int      `json:"most"` // How many at most.
}

// Walked is what was found on one page, or how the walk stands once there is no more.
type Walked struct {
	Address string    `json:"address"` // Where the panes were, which may be another page than was asked for.
	Problem string    `json:"problem"` // "status", "elsewhere" if it led to another site, "file" if it is no page, or "unreachable".
	Status  int       `json:"status"`
	Found   []Checked `json:"found"`
	Known   int       `json:"known"` // How many pages are known by now, this one and those before it with them.
	// Done is true once, when it ends, and then only these are said.
	Done    bool   `json:"done"`
	Why     string `json:"why"`     // "stopped", "sitemap" if there is none that can be read, or empty if it came to its end.
	Refused int    `json:"refused"` // How many pages robots.txt asks to be left alone.
	Left    int    `json:"left"`    // How many there were beyond the most.
}

const (
	mostPages   = 200
	loadingFor  = 20 * time.Second // How long a page is given to load. It is looked at as it is then.
	between     = time.Second      // How long the server rests between two pages, unless its robots.txt wants longer,
	mostBetween = 10 * time.Second // but for no longer than this.
	mostSitemap = 10 << 20
	mostKnown   = 5000
)

var (
	errWalking = errors.New("a site is being looked through already. Stop that first")
	// What a link that does something is often called. Nobody wants to be signed out by a check.
	acts = regexp.MustCompile(`(?i)(^|[/?&=_.-])((log|sign)[-_]?(out|off)|delete|remove|destroy|unsubscribe|add[-_]to[-_]?(cart|basket|bag)|checkout)([/?&=_.-]|$)`)
	// Files that a browser would download, or show without a page.
	files = regexp.MustCompile(`(?i)\.(pdf|zip|gz|tgz|rar|7z|dmg|exe|msi|apk|docx?|xlsx?|pptx?|csv|ics|jpe?g|png|gif|webp|avif|svg|ico|mp[34]|m4[av]|mov|webm|ogg|wav|xml|rss|atom|json|txt|css|js|woff2?)$`)
	delay = regexp.MustCompile(`(?im)^\s*crawl-delay\s*:\s*([0-9.]+)`)
	names = regexp.MustCompile(`(?im)^\s*sitemap\s*:\s*(\S+)`)
)

// walking is the walk that is going on, if one is.
type walking struct {
	mu   sync.Mutex
	stop context.CancelCauseFunc
}

var (
	errEnded    = errors.New("the walk was stopped")
	errOvertook = errors.New("someone went elsewhere")
)

// end stops the walk that is going on, if one is.
func (w *walking) end(why error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.stop != nil {
		w.stop(why)
	}
}

// StopWalk ends the walk through a site. The panes go back to where it began.
func (s *Service) StopWalk() { s.walking.end(errEnded) }

// WalkSite opens one page of a site after the other in every pane that is awake, and looks at each.
// Tell.Walked is told of each and of the end. It only goes to addresses, so it never sends a form.
func (s *Service) WalkSite(ctx context.Context, walk Walk) error {
	from := web(walk.From)
	if from == nil {
		return errNotWeb
	}
	from.Fragment = ""
	var wanted []string
	if walk.By == "list" {
		for _, line := range walk.List {
			if line = strings.TrimSpace(line); line == "" {
				continue
			}
			full, err := listed(from, line)
			if err != nil {
				return fmt.Errorf("%q: %w", tidyLine(line), err)
			}
			wanted = append(wanted, full)
		}
		if len(wanted) == 0 {
			return errors.New("the list is empty. Write an address on each line, such as /about")
		}
	}
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	s.walking.mu.Lock()
	if s.walking.stop != nil {
		s.walking.mu.Unlock()
		return errWalking
	}
	s.walking.stop = stop
	s.walking.mu.Unlock()
	defer func() {
		s.walking.mu.Lock()
		s.walking.stop = nil
		s.walking.mu.Unlock()
	}()

	end := s.walk(ctx, walk, from, wanted)
	if cause := context.Cause(ctx); cause != nil {
		end.Why = "stopped"
	}
	if !errors.Is(context.Cause(ctx), errOvertook) {
		back, cancel := context.WithTimeout(context.WithoutCancel(ctx), loadingFor)
		defer cancel()
		_, _ = s.goTo(back, from.String())
	}
	end.Done, end.Found = true, []Checked{}
	s.tell.Walked(end)
	return nil
}

func tidyLine(line string) string {
	if runes := []rune(line); len(runes) > 60 {
		return string(runes[:60]) + "…"
	}
	return line
}

// listed reads an address as someone writes it, where one that begins with / is on the same site.
func listed(from *url.URL, line string) (string, error) {
	if !strings.HasPrefix(line, "/") || strings.HasPrefix(line, "//") {
		return address(line)
	}
	to, err := from.Parse(line)
	if err != nil {
		return "", errAddress
	}
	return to.String(), nil
}

// route is the pages that a walk knows of, in the order it goes to them.
type route struct {
	site    *url.URL
	robots  string
	asked   bool // Whether robots.txt is kept to. It isn't for a list, which is someone's own.
	pages   []string
	seen    map[string]bool
	refused map[string]bool
	left    int
}

// add has the walk go to a page of the site too, unless it has reason not to.
func (r *route) add(address string) {
	at := web(address)
	if at == nil || at.Scheme != r.site.Scheme || at.Host != r.site.Host {
		return
	}
	at.Fragment = ""
	if at.Path == "" {
		at.Path = "/"
	}
	full := at.String()
	if r.seen[full] || r.refused[full] || acts.MatchString(at.Path+"?"+at.RawQuery) || files.MatchString(at.Path) {
		return
	}
	switch {
	case r.asked && !allowed(r.robots, at):
		r.refused[full] = true
	case len(r.pages) >= mostKnown:
		r.left++
	default:
		r.seen[full] = true
		r.pages = append(r.pages, full)
	}
}

func (s *Service) walk(ctx context.Context, walk Walk, from *url.URL, wanted []string) (end Walked) {
	s.mu.Lock()
	stranger := s.clipboard
	s.mu.Unlock()
	if stranger == nil {
		end.Why = "stopped"
		return end
	}
	way := &route{site: from, asked: walk.By != "list", seen: map[string]bool{}, refused: map[string]bool{}}
	way.robots = s.text(ctx, stranger, from.Scheme+"://"+from.Host+"/robots.txt", mostRobots)
	rest := between
	if wants := delay.FindStringSubmatch(way.robots); wants != nil {
		if seconds, err := strconv.ParseFloat(wants[1], 64); err == nil {
			rest = min(mostBetween, max(rest, time.Duration(seconds*float64(time.Second))))
		}
	}
	switch walk.By {
	case "list":
		for _, page := range wanted {
			if !way.seen[page] {
				way.seen[page] = true
				way.pages = append(way.pages, page)
			}
		}
	case "sitemap":
		s.mapped(ctx, stranger, way)
		if len(way.pages) == 0 && len(way.refused) == 0 {
			end.Why = "sitemap"
			return end
		}
	default:
		// Someone is there already, so it is looked at whatever robots.txt says.
		way.seen[from.String()] = true
		way.pages = append(way.pages, from.String())
	}

	most := min(mostPages, max(1, walk.Most))
	been := map[string]bool{} // Where the panes have been, as more than one address may lead there.
	at, looked := 0, 0
	for ; at < len(way.pages) && looked < most && ctx.Err() == nil; at++ {
		if at > 0 {
			select {
			case <-ctx.Done():
				continue
			case <-time.After(rest):
			}
		}
		got, links := s.visit(ctx, way.pages[at])
		if ctx.Err() != nil {
			break
		}
		if been[got.Address] {
			continue
		}
		been[got.Address] = true
		looked++
		if walk.By == "links" && got.Problem == "" {
			for _, link := range links {
				way.add(link)
			}
		}
		got.Known = min(most, looked+len(way.pages)-at-1)
		s.tell.Walked(got)
	}
	end.Refused = len(way.refused)
	end.Left = way.left + len(way.pages) - at
	return end
}

// visit opens one page in the panes, and returns what is wrong with it and where it leads.
func (s *Service) visit(ctx context.Context, to string) (got Walked, links []string) {
	got = Walked{Address: to, Found: []Checked{}}
	ctx, cancel := context.WithTimeout(ctx, loadingFor+patient)
	defer cancel()
	if _, err := s.goTo(ctx, to); err != nil {
		got.Problem = "unreachable"
		return got, nil
	}
	loads, enough := context.WithTimeout(ctx, loadingFor)
	defer enough()
	s.Settle(loads)
	var arrived struct {
		Address string `json:"address"`
		Status  int    `json:"status"`
		Page    bool   `json:"page"`
	}
	for _, page := range s.awake() {
		if page.inWorld(ctx, "arrived", &arrived) == nil {
			break
		}
	}
	there, asked := web(arrived.Address), web(to)
	switch {
	case there == nil:
		got.Problem = "unreachable"
		return got, nil
	case there.Host != asked.Host:
		got.Problem = "elsewhere"
		return got, nil
	}
	there.Fragment = ""
	got.Address, got.Status = there.String(), arrived.Status
	switch {
	case arrived.Status >= 400:
		got.Problem = "status"
		return got, nil
	case !arrived.Page:
		got.Problem = "file"
		return got, nil
	}
	got.Found = s.Check(ctx)
	for _, one := range s.Links(ctx) {
		for _, link := range one.Links {
			if link.Problem == "" {
				links = append(links, link.Address)
			}
		}
	}
	return got, links
}

// text fetches a file as a stranger would, or returns nothing.
func (s *Service) text(ctx context.Context, stranger *clipboard, address string, most int) string {
	ctx, cancel := context.WithTimeout(ctx, fetching)
	defer cancel()
	data, status, err := s.fetch(ctx, stranger, address, most)
	if err != nil || status != 200 {
		return ""
	}
	return string(data)
}

// mapped adds the pages of the site's sitemaps: those that its robots.txt names, or the usual one. One
// that is a list of others is followed that far and no further.
func (s *Service) mapped(ctx context.Context, stranger *clipboard, way *route) {
	const mostMaps = 20
	var all []string
	for _, named := range names.FindAllStringSubmatch(way.robots, mostMaps) {
		all = append(all, named[1])
	}
	if len(all) == 0 {
		all = []string{way.site.Scheme + "://" + way.site.Host + "/sitemap.xml"}
	}
	been := map[string]bool{}
	for i := 0; i < len(all) && i < mostMaps && ctx.Err() == nil; i++ {
		if been[all[i]] || web(all[i]) == nil {
			continue
		}
		been[all[i]] = true
		pages, others := sitemap(s.text(ctx, stranger, all[i], mostSitemap))
		for _, page := range pages {
			way.add(page)
		}
		all = append(all, others...)
	}
}

// sitemap reads the pages that a sitemap lists, and the other sitemaps.
func sitemap(data string) (pages, others []string) {
	var one struct {
		Pages []string `xml:"url>loc"`
		Maps  []string `xml:"sitemap>loc"`
	}
	if xml.Unmarshal([]byte(data), &one) != nil {
		return nil, nil
	}
	for _, all := range [][]string{one.Pages, one.Maps} {
		for i := range all {
			all[i] = strings.TrimSpace(all[i])
		}
	}
	return slices.Clip(one.Pages), one.Maps
}
