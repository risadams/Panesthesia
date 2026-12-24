package panes

import (
	"context"
	"encoding/json"
	"math"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// Turn is a width at which a site's own CSS says something else.
type Turn struct {
	Width int      `json:"width"` // The narrowest that is on the far side of it.
	Files []string `json:"files"` // The names of the files that say so, or "the page" for the page's own.
}

// How a media query says it: "min-width: 640px", "width >= 640px" or "640px <= width".
var (
	length   = `(\d*\.?\d+)(px|em|rem)`
	plainly  = regexp.MustCompile(`\b(min|max)-width\s*:\s*` + length)
	widthIs  = regexp.MustCompile(`\bwidth\s*([<>]=?)\s*` + length)
	isWidth  = regexp.MustCompile(length + `\s*([<>]=?)\s*width\b`)
	mirrored = map[string]string{"<": ">", "<=": ">=", ">": "<", ">=": "<="}
)

// turnsIn returns the widths at which a media query starts or stops being true.
func turnsIn(query string) []int {
	var all []int
	add := func(number, unit, is string) {
		width, err := strconv.ParseFloat(number, 64)
		if err != nil {
			return
		}
		if unit != "px" {
			width *= 16 // In a media query, both are the browser's own size and not the page's.
		}
		// Up to and with 639 is as good as from 640. So is up to 639.98, as is often written.
		at := math.Ceil(width)
		if (is == "<=" || is == ">") && at == width {
			at++
		}
		if at >= least && at <= most {
			all = append(all, int(at))
		}
	}
	query = strings.ToLower(query)
	// The width of the device is something else.
	query = strings.NewReplacer("min-device-width", "", "max-device-width", "", "device-width", "").Replace(query)
	for _, found := range plainly.FindAllStringSubmatch(query, -1) {
		add(found[2], found[3], map[string]string{"min": ">=", "max": "<="}[found[1]])
	}
	for _, found := range widthIs.FindAllStringSubmatch(query, -1) {
		add(found[2], found[3], found[1])
	}
	for _, found := range isWidth.FindAllStringSubmatch(query, -1) {
		add(found[1], found[2], mirrored[found[3]])
	}
	return all
}

// Turns returns the widths at which the site that is open changes, narrowest first. It asks one
// pane, because they all have the same CSS.
func (s *Service) Turns(ctx context.Context, id int) ([]Turn, error) {
	page, err := s.page(id)
	if err != nil {
		return nil, err
	}
	if page.stopped.Load() || page.where.crashed.Load() || s.Sleeps(id) {
		return []Turn{}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	page.reading.Lock()
	defer page.reading.Unlock()
	// The browser tells of every stylesheet from here on, which costs something, so it is only
	// asked to for a moment.
	for _, method := range []string{"DOM.enable", "CSS.enable"} {
		if err := page.Call(ctx, method, nil, nil); err != nil {
			return nil, err
		}
	}
	defer func() {
		_ = page.Send("CSS.disable", nil)
		_ = page.Send("DOM.disable", nil)
	}()
	var got struct {
		Medias []struct {
			Text   string `json:"text"`
			Source string `json:"sourceURL"`
		} `json:"medias"`
	}
	if err := page.Call(ctx, "CSS.getMediaQueries", nil, &got); err != nil {
		return nil, err
	}
	files := map[int][]string{}
	own := page.where.address()
	for _, media := range got.Medias {
		for _, width := range turnsIn(media.Text) {
			if name := fileName(media.Source, own); !slices.Contains(files[width], name) {
				files[width] = append(files[width], name)
			}
		}
	}
	turns := []Turn{}
	for width, names := range files {
		turns = append(turns, Turn{width, names})
	}
	slices.SortFunc(turns, func(a, b Turn) int { return a.Width - b.Width })
	return turns, nil
}

func fileName(source, own string) string {
	parsed, err := url.Parse(source)
	if source == "" || source == own || err != nil || parsed.Path == "" || parsed.Path == "/" {
		return "the page"
	}
	return path.Base(parsed.Path)
}

// Fits is whether a pane's page is as wide as the pane.
type Fits struct {
	Pane int `json:"pane"`
	Room int `json:"room"`
	Wide int `json:"wide"` // How wide the page is, if it scrolls sideways. Zero if it doesn't.
}

// fitting is what was last found of that.
type fitting struct {
	mu   sync.Mutex
	last Fits
}

// Fitting returns which panes' pages scroll sideways, for a window that wasn't there yet.
func (s *Service) Fitting() []Fits {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := []Fits{}
	for _, page := range s.pages {
		page.fitting.mu.Lock()
		if page.fitting.last.Wide > 0 {
			all = append(all, page.fitting.last)
		}
		page.fitting.mu.Unlock()
	}
	return all
}

// measured finds out whether a pane's page scrolls sideways, and tells the window if that is news.
// It is called each time the pane has come to rest.
func (s *Service) measured(ctx context.Context, p *page) {
	var got json.RawMessage
	if err := p.inWorld(ctx, "sideways", &got); err != nil {
		return
	}
	now := Fits{Pane: p.id}
	if json.Unmarshal(got, &now) != nil {
		return
	}
	now.Pane = p.id
	p.fitting.mu.Lock()
	news := now.Wide != p.fitting.last.Wide || now.Wide > 0 && now.Room != p.fitting.last.Room
	p.fitting.last = now
	p.fitting.mu.Unlock()
	if news && !p.gone.Load() {
		s.say(func() { s.tell.Fitted(now) })
	}
}
