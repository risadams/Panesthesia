package panes

import (
	"context"
	"encoding/json"
	"math"
	"net/url"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/risadams/panesthesia/internal/chromium"
)

// Request is something that the pages asked for. It is only kept until they load again, and is
// never written anywhere.
type Request struct {
	ID      int       `json:"id"`
	Method  string    `json:"method"`
	Address string    `json:"address"`
	Name    string    `json:"name"` // The end of the address.
	Kind    string    `json:"kind"` // As the browser has it, such as "Script", "Image" or "Fetch".
	By      []Fetched `json:"by"`   // By whom. The same from several panes is one request.
}

// Fetched is what came of it in one pane. It is answered once the first of the answer came, and
// stays that if the page's script never reads the rest.
type Fetched struct {
	Pane   int     `json:"pane"`
	State  string  `json:"state"`  // "waiting", "answered", "done" or "failed".
	Why    string  `json:"why"`    // Why it failed, in the browser's words.
	Status int     `json:"status"` // Zero if there was no answer.
	Size   int     `json:"size"`   // In bytes, as it came over the network.
	Cached bool    `json:"cached"` // The browser had it already.
	Began  float64 `json:"began"`  // Milliseconds after the page was asked for.
	Took   float64 `json:"took"`   // Milliseconds, so far as is known. Zero while it waits.
}

func (f Fetched) wrong() bool { return f.State == "failed" || f.Status >= 400 }

// network is what the page of every pane has asked for since it was opened.
type network struct {
	mu    sync.Mutex
	last  int
	all   []*requested
	going map[goingID]going
	hops  map[goingID]*hops
	began map[int]float64 // When each pane's page was asked for, in the browser's seconds.
	due   bool
}

type requested struct {
	Request
	by []*fetch
}

// fetch is that, and the headers. The window asks for those apart.
type fetch struct {
	Fetched
	sent, got headed
}

// goingID names a request. Each frame from another site numbers its own.
type goingID struct {
	of, page *chromium.Page // The second is the whole page.
	id       string
}

type going struct {
	*fetch
	at float64
}

const (
	mostRequests = 1000
	mostAddress  = 4000
	busily       = 250 * time.Millisecond // How often the window is told, at most.
)

// begin notes a request. The same one from another pane, that this one hasn't made yet, is one
// with it.
func (n *network) begin(pane int, id goingID, method, address, kind string, at float64, sent headed) {
	n.mu.Lock()
	defer n.mu.Unlock()
	start, there := n.began[pane]
	if !there {
		start = at
	}
	made := &fetch{Fetched: Fetched{Pane: pane, State: "waiting", Began: millis(at - start)}, sent: sent}
	n.going[id] = going{made, at}
	n.hop(id, func(h *hops) { h.made = append(h.made, made) })
	for _, one := range n.all {
		if one.Method == method && one.Address == address && !slices.ContainsFunc(one.by, func(by *fetch) bool { return by.Pane == pane }) {
			one.by = append(one.by, made)
			return
		}
	}
	n.last++
	n.all = append(n.all, &requested{Request{ID: n.last, Method: method, Address: address, Name: endOf(address), Kind: kind}, []*fetch{made}})
	if len(n.all) > mostRequests {
		n.all = slices.Delete(n.all, 0, 1)
	}
}

func (n *network) change(id goingID, over bool, change func(going)) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if _, there := n.going[id]; !there {
		id.of = id.page // The page asks for what a frame shows, and the frame gets it.
	}
	if one, there := n.going[id]; there {
		change(one)
		if over {
			delete(n.going, id)
		}
	}
}

// forget takes away what a pane asked for.
func (n *network) forget(pane int) {
	n.mu.Lock()
	defer n.mu.Unlock()
	for id, one := range n.going {
		if one.Pane == pane {
			delete(n.going, id)
		}
	}
	for id, one := range n.hops {
		if len(one.made) > 0 && one.made[0].Pane == pane {
			delete(n.hops, id)
		}
	}
	delete(n.began, pane)
	for _, one := range n.all {
		one.by = slices.DeleteFunc(one.by, func(by *fetch) bool { return by.Pane == pane })
	}
	n.all = slices.DeleteFunc(n.all, func(one *requested) bool { return len(one.by) == 0 })
}

func (n *network) clear() {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.all, n.going, n.hops, n.began = nil, map[goingID]going{}, map[goingID]*hops{}, map[int]float64{}
}

func millis(seconds float64) float64 { return math.Round(max(0, seconds)*10000) / 10 }

// endOf is what tells an address from others in a list.
func endOf(address string) string {
	parsed, err := url.Parse(address)
	if err != nil {
		return address
	}
	name := "/"
	if parsed.Path != "" && parsed.Path != "/" {
		name = path.Base(parsed.Path)
		if strings.HasSuffix(parsed.Path, "/") {
			name += "/"
		}
	}
	if parsed.RawQuery != "" {
		name += "?" + parsed.RawQuery
	}
	return name
}

// Requests returns what the pages asked for, in the order they did.
func (s *Service) Requests() []Request {
	n := &s.network
	n.mu.Lock()
	defer n.mu.Unlock()
	all := []Request{}
	for _, one := range n.all {
		request := one.Request
		for _, by := range one.by {
			request.By = append(request.By, by.Fetched)
		}
		all = append(all, request)
	}
	return all
}

// fetching tells the window that there is something new, once for many. It is told how many
// requests went wrong.
func (s *Service) fetching() {
	n := &s.network
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.due {
		return
	}
	n.due = true
	time.AfterFunc(busily, func() {
		n.mu.Lock()
		n.due = false
		wrong := 0
		for _, one := range n.all {
			if slices.ContainsFunc(one.by, func(by *fetch) bool { return by.wrong() }) {
				wrong++
			}
		}
		n.mu.Unlock()
		s.say(func() { s.tell.Fetched(wrong) })
	})
}

// watching has the browser say what a page or a frame asks for. It keeps little of what came, and only
// for long enough that sent can take the page itself.
var watching = setting{"Network.enable", map[string]any{"maxTotalBufferSize": 4_000_000, "maxResourceBufferSize": 4_000_000}}

type reply struct {
	Status  int     `json:"status"`
	Disk    bool    `json:"fromDiskCache"`
	Length  float64 `json:"encodedDataLength"`
	Headers headed  `json:"headers"`
}

// overhear listens to what a page asks for, or a frame or a worker in it. Whoever calls it sends
// watching after that.
func (s *Service) overhear(p *page, of *chromium.Page) {
	// What was on the wire is told of apart, unless nothing was.
	answer := func(id goingID, one going, response reply, apart bool) {
		one.Status, one.Cached = response.Status, one.Cached || response.Disk
		if one.got == nil {
			one.got = response.Headers
		}
		if !apart {
			s.network.hop(id, func(h *hops) { h.made = slices.DeleteFunc(h.made, func(made *fetch) bool { return made == one.fetch }) })
		}
	}
	s.apart(p, of)
	of.On("Network.requestWillBeSent", func(params json.RawMessage) {
		var sent struct {
			ID      string `json:"requestId"`
			Loader  string `json:"loaderId"`
			Frame   string `json:"frameId"`
			Kind    string `json:"type"`
			Request struct {
				Address string `json:"url"`
				Method  string `json:"method"`
				Headers headed `json:"headers"`
			} `json:"request"`
			At    float64 `json:"timestamp"`
			First *reply  `json:"redirectResponse"`
			Apart bool    `json:"redirectHasExtraInfo"`
		}
		if json.Unmarshal(params, &sent) != nil || !strings.HasPrefix(sent.Request.Address, "http") {
			return
		}
		id := goingID{of, p.Page, sent.ID}
		if sent.First != nil { // It was sent on, and what follows is another request with the same number.
			s.network.change(id, true, func(one going) {
				answer(id, one, *sent.First, sent.Apart)
				one.State, one.Size, one.Took = "done", int(sent.First.Length), millis(sent.At-one.at)
			})
		} else if of == p.Page && sent.ID == sent.Loader && sent.Frame == p.Frame() {
			p.sent.begin(sent.Loader)
			s.network.forget(p.id)
			s.network.mu.Lock()
			s.network.began[p.id] = sent.At
			s.network.mu.Unlock()
		}
		address := sent.Request.Address
		if len(address) > mostAddress {
			address = address[:mostAddress]
		}
		s.network.begin(p.id, id, sent.Request.Method, address, sent.Kind, sent.At, sent.Request.Headers)
		s.fetching()
	})
	of.On("Network.requestServedFromCache", func(params json.RawMessage) {
		s.network.change(goingID{of, p.Page, request(params)}, false, func(one going) { one.Cached = true })
	})
	of.On("Network.responseReceived", func(params json.RawMessage) {
		var got struct {
			At       float64 `json:"timestamp"`
			Response reply   `json:"response"`
			Apart    bool    `json:"hasExtraInfo"`
		}
		if json.Unmarshal(params, &got) == nil {
			id := goingID{of, p.Page, request(params)}
			s.network.change(id, false, func(one going) {
				answer(id, one, got.Response, got.Apart)
				one.State, one.Took = "answered", millis(got.At-one.at)
			})
			s.fetching()
		}
	})
	of.On("Network.loadingFinished", func(params json.RawMessage) {
		var done struct {
			At     float64 `json:"timestamp"`
			Length float64 `json:"encodedDataLength"`
		}
		if id := request(params); of == p.Page && p.sent.is(id) {
			go p.sent.take(of, id)
		}
		if json.Unmarshal(params, &done) == nil {
			s.network.change(goingID{of, p.Page, request(params)}, true, func(one going) {
				one.State, one.Took = "done", millis(done.At-one.at)
				if !one.Cached {
					one.Size = int(done.Length)
				}
			})
			s.fetching()
		}
	})
	of.On("Network.loadingFailed", func(params json.RawMessage) {
		var failed struct {
			At      float64 `json:"timestamp"`
			Text    string  `json:"errorText"`
			Blocked string  `json:"blockedReason"`
			CORS    *struct {
				Error string `json:"corsError"`
			} `json:"corsErrorStatus"`
		}
		if json.Unmarshal(params, &failed) == nil {
			s.network.change(goingID{of, p.Page, request(params)}, true, func(one going) {
				one.State, one.Why, one.Took = "failed", failed.Text, millis(failed.At-one.at)
				if failed.CORS != nil {
					one.Why = "CORS: " + failed.CORS.Error
				} else if failed.Blocked != "" {
					one.Why = "blocked: " + failed.Blocked
				}
			})
			s.fetching()
		}
	})
}

// Speed is how fast a pane's page was. The panes load at the same time and share what the browser
// keeps, so this compares them, and says little of a visitor's own wait. What hasn't happened is
// zero, and the times are milliseconds after the page was asked for.
type Speed struct {
	Pane    int     `json:"pane"`
	Problem string  `json:"problem"` // As a Shape has it.
	Answer  float64 `json:"answer"`  // The first byte came.
	First   float64 `json:"first"`   // The first text or picture showed.
	Largest float64 `json:"largest"` // The largest one did.
	Loaded  float64 `json:"loaded"`
	Jumps   float64 `json:"jumps"` // How much the page moved by itself, as Cumulative Layout Shift.
	// Press is the longest that the page took to show what a press or a key did, as Interaction to
	// Next Paint. It is zero until something was pressed.
	Press  float64 `json:"press"`
	Big    Part    `json:"big"`    // What the largest one is.
	Jumped []Part  `json:"jumped"` // What moved, the most first.
}

// Part is an element that a measure is about. PointLayer takes its number.
type Part struct {
	Layer int     `json:"layer"` // Zero if the page doesn't have it any more.
	Name  string  `json:"name"`
	By    float64 `json:"by"` // How much of the measure it is.
}

// Speeds returns that of every pane that is awake, in the order of the panes.
func (s *Service) Speeds(ctx context.Context) []Speed {
	ctx, cancel := context.WithTimeout(ctx, describing)
	defer cancel()
	var mu sync.Mutex
	of := map[int]Speed{}
	s.each(func(p *page) {
		var speed Speed
		if err := p.inWorld(ctx, "speed", &speed); err != nil {
			speed = Speed{Problem: trouble(err), Jumped: []Part{}}
		}
		speed.Pane = p.id
		mu.Lock()
		of[p.id] = speed
		mu.Unlock()
	})
	all := []Speed{}
	for _, id := range s.ids() {
		if speed, there := of[id]; there {
			all = append(all, speed)
		}
	}
	return all
}
