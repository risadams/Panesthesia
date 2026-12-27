package panes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/risadams/panesthesia/internal/chromium"
)

// Pane is one page, and what it is told about where it is.
type Pane struct {
	ID     int `json:"id"`
	Width  int `json:"width"` // In CSS pixels, as is Height.
	Height int `json:"height"`
	// Whether it has a touch screen, and so no pointer that hovers. A page not made for phones is
	// laid out wider and shrunk to fit, as a phone does.
	Touch  bool   `json:"touch"`
	Scheme string `json:"scheme"` // "light" or "dark". Empty is whatever the system says.
	Motion string `json:"motion"` // "reduce" or "no-preference". Empty is whatever the system says.
	// The browser it says it is: "iphone", "safari", "android", or empty for the one it is. It is
	// drawn by Chromium whatever it says.
	Agent string `json:"agent"`
	// How many of its screen's pixels make one of the page's, from 1 to 4. Zero is one. Only the page is
	// told so: the pictures of it are as large as they would be anyway.
	Density float64 `json:"density,omitempty"`
	// What else its visitor asks for. Empty is whatever the system says.
	Contrast string `json:"contrast,omitempty"` // "more" or "less".
	Forced   bool   `json:"forced,omitempty"`   // Whether it has a few colours of its own in place of the page's.
	Opaque   bool   `json:"opaque,omitempty"`   // Whether nothing should be seen through.
	Saving   bool   `json:"saving,omitempty"`   // Whether it saves data.
	Print    bool   `json:"print,omitempty"`    // Whether the page is laid out as it would be printed.
	// Where its visitor is. Empty is wherever this computer is, but for the place: that is never told.
	Language string `json:"language,omitempty"` // Such as "ar-EG".
	Zone     string `json:"zone,omitempty"`     // The time zone, such as "Africa/Cairo".
	Place    string `json:"place,omitempty"`    // Latitude and longitude, such as "30.04, 31.24".
	RTL      bool   `json:"rtl,omitempty"`      // Whether the page is laid out from right to left, whatever it says.
	// Where it was put on a canvas that is laid out freely, such as "120,40", in the page's pixels. Empty
	// is nowhere yet. The page never learns of it.
	Spot    string `json:"spot,omitempty"`
	Session string `json:"session,omitempty"` // Whose sign-ins it has. Panes with the same name share them. Empty is the profile, as most have.
	Own     string `json:"own,omitempty"`     // The site that it keeps to while the others go elsewhere, as it was typed.
	Stays   bool   `json:"stays,omitempty"`   // Whether it stays at that address, and doesn't go to the same page there.
	// What a phone takes of the page, in the page's pixels.
	Notch int  `json:"notch,omitempty"` // At the top, or at both sides when it is wider than it is high.
	Strip int  `json:"strip,omitempty"` // At the bottom, for swiping.
	Bars  int  `json:"bars,omitempty"`  // By how much the browser's bars make the page less high while they are out.
	Keys  bool `json:"keys,omitempty"`  // Whether a keyboard comes up for a field.
	// Whether the page is shown as an app that was installed: without the browser's bars, and with a display mode
	// of standalone.
	Installed bool `json:"installed,omitempty"`
	// What it runs on. The panes share this computer, so it is no more than like it.
	Network string `json:"network,omitempty"` // "fair", "slow", "slower" or "none". Empty is this computer's own.
	Slowed  int    `json:"slowed,omitempty"`  // How many times slower its processor is, up to 20. Zero is as it is.
}

// reference is the panes that the first launch begins with. Their sizes are those the performance targets are set for
// (docs/PLAN.md).
var reference = []Pane{
	{ID: 1, Width: 390, Height: 844, Touch: true, Agent: "iphone", Density: 3},
	{ID: 2, Width: 430, Height: 932, Touch: true, Agent: "iphone", Density: 3},
	{ID: 3, Width: 768, Height: 1024, Touch: true, Agent: "safari", Density: 2},
	{ID: 4, Width: 1024, Height: 768},
	{ID: 5, Width: 1280, Height: 800},
	{ID: 6, Width: 1920, Height: 1080},
}

// Service is the panes, as the window uses them. It starts the browser when the panes are first
// asked for.
type Service struct {
	find    func() (chromium.Installed, error)
	profile string
	tell    Tell
	frames  *frames
	sync    following

	questions    questions
	styles       styles
	kept         kept
	options      chosen
	console      console
	network      network
	picked       picked
	poses        poses
	edits        edits
	leftNotes    leftNotes
	tools        tools
	card         card
	walking      walking
	scrolling    atomic.Bool // Whether the window follows how far the panes are scrolled.
	shot         card        // What was asked for last to be copied or drawn on.
	earliers     earliers
	recorder     recorder
	was, now     card // The two that were compared last.
	marked       marked
	sets         sets
	wishes       wishes
	folder       folderWatch
	samples      samples
	served       served
	certificates certificates
	headers      headers
	sessions     sessions
	sight        atomic.Pointer[setting]  // How the pages are seen, if that isn't as they are.
	strained     atomic.Pointer[[]string] // What the pages are tried with, if anything.
	strict       atomic.Bool              // Whether text needs the stricter contrast.

	known atomic.Value // What the browser's clipboard holds, as far as the app knows.
	sayMu sync.Mutex
	toSay []func() // What the window is still to be told, in order.

	behind atomic.Bool // Whether another window is in front of the app's.

	arranging sync.Mutex // Held while panes are added, removed, changed or focused on. It comes before mu.

	mu        sync.Mutex // Held while the browser starts or stops.
	panes     []Pane
	last      int // The newest pane's number.
	focus     focus
	browser   *chromium.Browser
	pages     map[int]*page
	clipboard *clipboard
}

// page is a pane's page in the browser.
type page struct {
	*chromium.Page
	id      int
	session string // The browser's name for the session it is in. Empty is the profile.
	settler *settler
	told    told
	drawing drawing
	pacer   pacer
	watcher atomic.Pointer[watcher] // Set while it is watched for what flashes.
	// pointing is held while the pointer is put where another pane has it.
	pointing sync.Mutex
	fitting  fitting
	keyboard keyboard
	shaping  shaping
	posed    posed
	marking  marking
	sent     sent
	reading  sync.Mutex // Held while its stylesheets are read.
	sheetsMu sync.Mutex
	sheets   []sheet // What the browser said of them since.

	mu            sync.Mutex // Held while the pane or its capture changes, so that two changes never mix.
	pane          Pane
	width, height int     // The size it is shown at, in the screen's pixels. Zero out of sight.
	density       float64 // How many of the screen's pixels make one of the window's.
	streaming     bool    // Whether the browser sends its pictures.
	filmed        Size    // How large they are at least, while it is being recorded.
	recorded      atomic.Pointer[film]
	asleep        atomic.Bool
	missed        missed // Only for whoever holds Service.arranging.
	gone          atomic.Bool
	tool          *tool // Set if it is the browser's own DevTools, and no pane.

	// What it was given while following another pane. Only the one that repeats uses these.
	pressed  bool
	drags    bool    // Whether that was on something that is there to be dragged.
	held     *action // A press that a finger will make once it is let go of.
	keysDown map[string]bool

	using   sync.Mutex                    // Held while something is done in it, because the user and an agent may both.
	dealing atomic.Pointer[chan struct{}] // Closed once the page has dealt with what was done in it last. Nil if nothing was.
	gesture []action                      // What a finger is doing in it. Only Input uses this.

	where   whereabouts
	stopped atomic.Bool // Whether its page waits for an answer, and does nothing until then.
	signing signing

	dressing sync.Mutex // Held while it is given CSS that is being tried.

	straining string   // The browser's name for the script that strain gave it.
	strained  []string // What its pages are tried with. Only for whoever holds Service.arranging, once it is open.

	opening []string // The browser's names for what begin gave it. Only for whoever holds mu, once it is open.

	worldMu     sync.Mutex
	world       string // The browser's name for where page.js runs in the page that is open.
	worldNumber int    // The same as DOM.resolveNode takes it.
}

// Tell is what the panes have to say that nobody asked for.
type Tell struct {
	// Copied is called with text that was copied in a pane. The browser's clipboard is its own, so
	// the system's has to be given it.
	Copied func(text string)
	// Asked is called when a pane needs something shown that the browser would open outside the page.
	Asked func(Ask)
	// Questioned is called with what the window should ask, or with no kind once there is nothing.
	Questioned func(Question)
	// ChooseFolder asks for the folder that a site is made in, and returns none if nothing was chosen. It
	// may take as long as it takes. No page is told what it is.
	ChooseFolder func() (string, error)
	// ChooseFile asks for a file that holds sets, and returns none if nothing was chosen.
	ChooseFile func() (string, error)
	// Wished is called when something outside the window wants a page open. Wished, the method, says what.
	Wished func()
	// Went is called when a pane has gone somewhere, or begins or ends loading.
	Went func(Place)
	// Ended is called when a recording has ended by itself. StopRecording is still to be called.
	Ended func()
	// Stopped is called when the browser has gone and nobody closed it. Panes starts it again.
	Stopped func()
	// Scrolled is called when a pane is scrolled, while FollowScrolling is on.
	Scrolled func(Scrolled)
	// Tipped is called when what the pointer is on has other words to say for itself, or none.
	Tipped func(Tip)
	// Fitted is called when a pane's page begins or stops scrolling sideways.
	Fitted func(Fits)
	// Raised is called when a pane's keyboard comes up or is put away.
	Raised func(Keyboard)
	// Marked is called when what is marked has moved or changed in a pane.
	Marked func(Marks)
	// Arranged is called with every pane when an agent added or removed one.
	Arranged func([]Pane)
	// Watched is called when something in the folder that is watched has changed.
	Watched func(Watched)
	// Shaped is called when what is picked has moved or changed in a pane.
	Shaped func(Shape)
	// Walked is called with each page of a site that was looked at, and once the walk has ended.
	Walked func(Walked)
	// Grown is called when a pane's page has other elements than Layers last said, or is new.
	Grown func(pane int)
	// Changed is called when a rule was changed or put back, or a page has it or not. Changes says
	// what they are.
	Changed func(rules int)
	// Fetched is called with how many of the pages' requests went wrong, when there is something
	// new to them. Requests returns them.
	Fetched func(wrong int)
	// Logged is called with the errors that the console has, when anything in it has changed.
	Logged func(errors Errors)
	// Save asks where to put a file with the name given, or if that is empty which folder to put files
	// in. It returns nothing if there is no wish to.
	Save func(name string) (string, error)
	// Linked is called with an address to open in the everyday browser: that of a pane, or of a link that
	// was followed in the browser's own DevTools.
	Linked func(address string)
	// Untooled is called when those closed by themselves.
	Untooled func()
	// Noted is called with every note when one was left, answered or removed.
	Noted func([]LeftNote)
	// Followed is called when what a pane has to say about following another changes.
	Followed func(Note)
}

// NewService returns the panes, which are those of the last launch if there was one, unless its
// options say otherwise. They are drawn
// by the browser that find returns. Its profile is in the folder named, and so is what is kept of
// the panes.
func NewService(find func() (chromium.Installed, error), folder string, tell Tell) *Service {
	s := &Service{find: find, profile: filepath.Join(folder, "browser"), tell: tell, frames: newFrames()}
	s.network.clear()
	s.shot.kind, s.was.kind, s.now.kind = "image/png", "image/png", "image/png"
	s.recorder.path = filepath.Join(folder, "recording")
	s.recorder.discard() // Of a launch that was cut short.
	s.earliers.folder = filepath.Join(folder, "earlier")
	s.kept.path = filepath.Join(folder, "panes.json")
	s.sets.path = filepath.Join(folder, "sets.json")
	s.served.path = filepath.Join(folder, "folders.json")
	s.samples.folder = filepath.Join(folder, "samples")
	s.edits.path = filepath.Join(folder, "changes.json")
	s.edits.read()
	s.leftNotes.path = filepath.Join(folder, "notes.json")
	s.leftNotes.read()
	s.options.path = filepath.Join(folder, "options.json")
	s.headers.path = filepath.Join(folder, "headers.json")
	s.headers.read()
	s.begin()
	return s
}

// ServeHTTP serves the panes' pictures, the one that a link to a page shows, and those that were
// asked for last to be copied or compared.
func (s *Service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if number := r.URL.Query().Get("card"); number != "" {
		s.card.serve(w, number)
		return
	}
	for name, picture := range map[string]*card{"shot": &s.shot, "was": &s.was, "now": &s.now} {
		if number := r.URL.Query().Get(name); number != "" {
			picture.serve(w, number)
			return
		}
	}
	s.frames.ServeHTTP(w, r)
}

// Panes returns the panes, and starts the browser if it isn't running.
func (s *Service) Panes(ctx context.Context) ([]Pane, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.browser != nil {
		select {
		case <-s.browser.Done():
			s.browser = nil
		default:
			return slices.Clone(s.panes), nil
		}
	}
	installed, profile, err := s.browserToUse()
	if err != nil {
		return nil, err
	}
	// The browser is the app's and outlives the call that starts it, so only the wait is ctx's.
	browser, err := chromium.Start(ctx, installed, profile)
	if err != nil {
		return nil, err
	}
	pages := map[int]*page{}
	for _, pane := range s.panes {
		opened, err := s.open(ctx, browser, pane)
		if err != nil {
			browser.Close()
			return nil, fmt.Errorf("opening a pane: %w", err)
		}
		pages[pane.ID] = opened
	}
	clipboard, err := newClipboard(ctx, browser, &s.known)
	if err == nil {
		err = doubt(ctx, clipboard.page, func(event int, _ string, at *url.URL) { decide(clipboard.page, event, s.certificates.trusted(at.Host)) })
	}
	if err != nil {
		browser.Close()
		return nil, err
	}
	if err = browser.KeepWindowsShut(ctx); err != nil {
		browser.Close()
		return nil, err
	}
	s.questions.clear()
	s.tools.take(nil)
	s.Unpick()
	s.ClearConsole() // Of what a browser that has gone had said.
	s.network.clear()
	s.fetching()
	s.browser, s.pages, s.clipboard, s.focus = browser, pages, clipboard, focus{}
	go func() {
		<-browser.Done()
		s.mu.Lock()
		lost := s.browser == browser
		s.mu.Unlock()
		if lost {
			s.questions.clear()
			s.tools.take(nil)
			s.say(s.tell.Stopped)
		}
	}()
	return slices.Clone(s.panes), nil
}

func (s *Service) open(ctx context.Context, browser *chromium.Browser, pane Pane) (*page, error) {
	session, err := s.sessions.find(ctx, browser, pane.Session)
	if err != nil {
		return nil, err
	}
	var opened *chromium.Page
	if pane.Installed {
		opened, err = browser.NewInstalledPage(ctx)
	} else {
		opened, err = browser.NewPageIn(ctx, session)
	}
	if err != nil {
		return nil, err
	}
	made := &page{Page: opened, id: pane.ID, session: session, pane: pane, keysDown: map[string]bool{}}
	s.draw(made)
	made.settler.rested = func() {
		ctx, cancel := context.WithTimeout(context.Background(), describing)
		defer cancel()
		s.measured(ctx, made)
	}
	if err := opened.Call(ctx, "Page.enable", nil, nil); err != nil {
		return nil, err
	}
	s.hear(made, opened)
	s.overhear(made, opened)
	s.head(made, opened)
	if err := made.tellFrames(ctx, func(frame *chromium.Page) {
		s.hear(made, frame)
		s.overhear(made, frame)
		s.head(made, frame)
		if held, _ := s.held(made); len(held) > 0 {
			holdIn(frame, held, false)
		}
	}); err != nil {
		return nil, err
	}
	if err := made.emulate(ctx, pane, browser); err != nil {
		return nil, err
	}
	if len(s.headers.patterns()) > 0 {
		s.hold(made)
	}
	if seen := s.sight.Load(); seen != nil {
		if err := made.see(ctx, *seen); err != nil {
			return nil, err
		}
	}
	// Every pane's page is told that it has focus. Without it there is no caret, and a page that
	// asks is told that nobody is there.
	if err := made.attend(ctx, true); err != nil {
		return nil, err
	}
	if err := s.prepare(ctx, made); err != nil {
		return nil, err
	}
	if err := made.begin(ctx, pane); err != nil {
		return nil, err
	}
	if err := s.listen(ctx, made); err != nil {
		return nil, err
	}
	if err := s.watch(ctx, made); err != nil {
		return nil, err
	}
	if _, err := s.strain(ctx, made, s.Strained()); err != nil {
		return nil, err
	}
	return made, nil
}

// draw has a page's pictures be shown as its pane.
func (s *Service) draw(made *page) {
	made.settler = &settler{
		show: func(picture []byte) {
			if !made.gone.Load() {
				s.frames.put(made.id, picture)
				s.reshape(made)
				s.remark(made, false)
			}
		},
		still:  made.still,
		roused: made.pacer.rouse,
	}
	made.On("Page.screencastFrame", func(params json.RawMessage) {
		var picture struct {
			Data []byte `json:"data"` // Written as base64, which is how Go reads bytes.
			ID   int    `json:"sessionId"`
			Of   struct {
				Scale  float64 `json:"pageScaleFactor"`
				X      float64 `json:"scrollOffsetX"`
				Y      float64 `json:"scrollOffsetY"`
				Width  float64 `json:"deviceWidth"` // Of what is drawn.
				Height float64 `json:"deviceHeight"`
				At     float64 `json:"timestamp"` // In seconds.
			} `json:"metadata"`
		}
		if json.Unmarshal(params, &picture) != nil {
			return
		}
		// The browser sends no more than a couple of pictures ahead of these.
		rest := s.pace(made)
		if !made.pacer.after(rest, func() { _ = made.Send("Page.screencastFrameAck", map[string]any{"sessionId": picture.ID}) }) {
			rest = 0
		}
		if !made.fits(picture.Of.Width, picture.Of.Height) {
			return
		}
		if made.tool != nil {
			if made.sharp(picture.Data) && !made.gone.Load() {
				s.frames.put(made.id, picture.Data)
			}
			return
		}
		if watcher := made.watcher.Load(); watcher != nil {
			watcher.take(picture.Of.At, picture.Data)
		}
		made.told.scale.Store(math.Float64bits(picture.Of.Scale))
		s.scrolled(made, Scrolled{Pane: made.id, X: picture.Of.X, Y: picture.Of.Y, Scale: picture.Of.Scale})
		made.taken(picture.Data)
		made.settler.stream(picture.Data, rest)
	})
}

func (s *Service) page(id int) (*page, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if page := s.pages[id]; page != nil {
		return page, nil
	}
	return nil, fmt.Errorf("there is no pane %d", id)
}

// Open goes to an address in every pane that is awake, and returns the address in full. It doesn't wait for
// the pages to load.
func (s *Service) Open(ctx context.Context, typed string) (string, error) {
	s.walking.end(errOvertook)
	if folder, page, is := onDisk(typed); is {
		return s.openPath(ctx, folder, page)
	}
	full, err := address(typed)
	if err != nil {
		return "", err
	}
	if full, err = s.served.again(full); err != nil {
		return "", err
	}
	return s.goTo(ctx, full)
}

// goTo opens an address in every pane.
func (s *Service) goTo(ctx context.Context, full string) (string, error) {
	pages := s.awake()
	s.loadAgain()
	s.certificates.askAgain()
	own := s.keepsOwn()
	failures := make(chan error, len(pages))
	for id, page := range pages {
		go func() {
			to := full
			if pane, its := own[id]; its {
				if to = pane.where(full); pane.Stays && page.where.address() != "" {
					failures <- nil
					return
				}
			}
			failures <- s.navigate(ctx, page, to)
		}()
	}
	var failed error
	for range pages {
		if err := <-failures; err != nil {
			failed = err // They mostly fail for the same reason, so one will do.
		}
	}
	return full, failed
}

// navigate opens an address in one pane.
func (s *Service) navigate(ctx context.Context, page *page, full string) error {
	var answer struct {
		Problem string `json:"errorText"`
		Load    string `json:"loaderId"`
	}
	page.hearOut(ctx)
	err := page.Call(ctx, "Page.navigate", map[string]any{"url": full}, &answer)
	// One that another took the place of never comes, and may be heard of after that other.
	if err == nil && answer.Problem != "net::ERR_ABORTED" && page.where.turning.asked(answer.Load) {
		s.forgetWay(page)
	}
	if err == nil && answer.Problem == "net::ERR_ABORTED" && s.certificates.refused(full) {
		answer.Problem = "net::ERR_CERT_AUTHORITY_INVALID" // The browser no longer says so once it was asked about.
	}
	// A second Open while the first is still going ends the first, and isn't a fault.
	// One that wants a name and a password is about to be asked for them.
	if page.cut() {
		answer.Problem = "" // It has no network because that was asked for.
	}
	if err == nil && answer.Problem != "" && answer.Problem != "net::ERR_ABORTED" && answer.Problem != "net::ERR_INVALID_AUTH_CREDENTIALS" {
		err = failure(answer.Problem, full)
	}
	return err
}

// Show says how large a pane is on the screen, in the screen's own pixels, and how many of those
// make one of the window's. Zero stops its pictures, for a pane that is out of sight.
func (s *Service) Show(ctx context.Context, id, width, height int, density float64) error {
	page, err := s.page(id)
	if err != nil {
		return err
	}
	return page.show(ctx, width, height, density)
}

// show does what Show says.
func (p *page) show(ctx context.Context, width, height int, density float64) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if width == p.width && height == p.height && density == p.density {
		return nil
	}
	if err := p.halt(ctx); err != nil {
		return err
	}
	p.width, p.height, p.density = max(0, width), max(0, height), density
	if p.asleep.Load() {
		return nil // It is shown at that size once it wakes.
	}
	return p.start(ctx)
}

// start begins a pane's pictures, if it is in sight. p.mu is held.
func (p *page) start(ctx context.Context) error {
	if p.streaming || (p.width == 0 || p.height == 0) && p.filmed.Width == 0 {
		return nil
	}
	if err := p.stream(ctx); err != nil {
		p.width, p.height = 0, 0
		return err
	}
	p.streaming = true
	p.settler.again()
	return nil
}

// halt ends a pane's pictures. p.mu is held.
func (p *page) halt(ctx context.Context) error {
	if !p.streaming {
		return nil
	}
	if err := p.Call(ctx, "Page.stopScreencast", nil, nil); err != nil {
		return err
	}
	p.settler.stop()
	p.streaming = false
	return nil
}

// stream starts the browser sending pictures as the page changes. They are at normal density,
// however dense the screen is: at double density they are four times the size, and six panes
// scroll at under half the speed (ADR 0002). What makes a pane sharp is still, once it settles.
func (p *page) stream(ctx context.Context) error {
	normal := func(pixels, most int) int {
		return min(max(1, int(math.Round(float64(pixels)/max(1, p.density)))), most)
	}
	how := map[string]any{"format": "jpeg", "quality": 85, "maxWidth": max(normal(p.width, p.pane.Width), p.filmed.Width), "maxHeight": max(normal(p.height, p.pane.Height), p.filmed.Height)}
	if p.tool != nil {
		how = map[string]any{"format": "png", "maxWidth": p.pane.Width, "maxHeight": p.pane.Height}
	}
	for {
		err := p.Call(ctx, "Page.startScreencast", how, nil)
		// For a moment while a page is opening, the browser has nothing to capture and says no.
		var refusal *chromium.Error
		if !errors.As(err, &refusal) {
			return err
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(20 * time.Millisecond):
		}
	}
}

// still draws the pane once at exactly the size it is shown, as sharp as the screen allows. The
// page can't tell: its own size, density and scroll position stay as they were.
func (p *page) still(ctx context.Context) ([]byte, error) {
	p.mu.Lock()
	width, pane, streaming := p.width, p.pane, p.streaming
	p.mu.Unlock()
	if !streaming || width == 0 || p.tool != nil { // Every picture of the browser's tools is sharp.
		return nil, nil
	}
	return p.capture(ctx, pane, float64(width)/float64(pane.Width), map[string]any{
		"format":           "png",
		"optimizeForSpeed": true, // A little larger, and half the time.
	})
}

// ServiceShutdown stops the browser when the app quits.
func (s *Service) ServiceShutdown() error {
	s.keepLast()
	s.unwatch()
	s.recorder.quit()
	s.mu.Lock()
	browser := s.browser
	s.browser = nil
	s.mu.Unlock()
	// The browser goes only once all that it says is heard, and whoever hears it may want s.mu.
	if browser != nil {
		browser.Close()
	}
	s.samples.clear()
	s.served.close()
	return nil
}
