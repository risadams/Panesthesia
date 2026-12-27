package panes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/risadams/panesthesia/internal/chromium"
)

// The sizes a pane can have, in CSS pixels.
const (
	least = 200
	most  = 4000
)

// densest is how many of its screen's pixels can make one of a pane's.
const densest = 4

// told is what a pane's page is told about where it is.
type told struct {
	mu       sync.Mutex // Never held during a Call, because what the browser reports needs it.
	settings []setting
	strained []setting                 // What the page is tried with, as far as frames are told of it.
	taken    []setting                 // What a phone takes of the page.
	sight    setting                   // How the page is seen, or empty.
	frames   map[string]*chromium.Page // Frames from other sites, by session. Each is told by itself.

	touch    atomic.Bool
	scale    atomic.Uint64            // How far the browser has shrunk the page to fit, as the bits of a float.
	scrolled atomic.Pointer[Scrolled] // How far down its page the last picture was from.
	dense    atomic.Uint64            // How many of its screen's pixels make one of its own, as the bits of a float.
}

type setting struct {
	method string
	params map[string]any
}

// touching gives a page a touch screen, or takes it away. It is only for a page that isn't so
// already: one that is told again that it has none is told what is plugged in here instead, and on
// a computer without a mouse that is nothing.
func touching(on bool) setting {
	params := map[string]any{"enabled": on}
	if on {
		params["maxTouchPoints"] = 5
	}
	return setting{"Emulation.setTouchEmulationEnabled", params}
}

// shrunk returns how large a CSS pixel of the page is drawn, for one of the pane's. It is 1 but
// for a page that wasn't made for phones, in a pane with touch: that is laid out wider, and
// shrunk to fit, as a phone does.
func (t *told) shrunk() float64 {
	if scale := math.Float64frombits(t.scale.Load()); scale > 0 {
		return scale
	}
	return 1
}

// density returns how many of its screen's pixels the page is told make one of its own.
func (t *told) density() float64 {
	if density := math.Float64frombits(t.dense.Load()); density > 0 {
		return density
	}
	return 1
}

// identity is the browser a page is told it is in.
type identity struct {
	agent, platform string
	hints           map[string]any // What Chromium says besides. Safari says nothing of the kind.
}

// identityOf returns what a pane says it is. The names are those in Pane.Agent.
func identityOf(name string, own *chromium.Browser, system string) (identity, error) {
	major, _, _ := strings.Cut(own.Version(), ".")
	hints := func(platform string, mobile bool) map[string]any {
		brand := "Google Chrome"
		if strings.Contains(own.Agent, "Edg/") {
			brand = "Microsoft Edge"
		}
		brands := func(version, other string) []map[string]string {
			return []map[string]string{{"brand": brand, "version": version}, {"brand": "Not/A)Brand", "version": other}, {"brand": "Chromium", "version": version}}
		}
		return map[string]any{
			"brands": brands(major, "8"), "fullVersionList": brands(own.Version(), "8.0.0.0"),
			"platform": platform, "platformVersion": "", "architecture": "", "model": "", "mobile": mobile,
		}
	}
	switch name {
	case "":
		platform := map[string]string{"windows": "Windows", "darwin": "macOS"}[system]
		if platform == "" {
			platform = "Linux"
		}
		// The browser has no window, and says so in its name. Some sites turn that away.
		return identity{agent: strings.ReplaceAll(own.Agent, "Headless", ""), hints: hints(platform, false)}, nil
	case "iphone":
		return identity{
			agent:    "Mozilla/5.0 (iPhone; CPU iPhone OS 18_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.0 Mobile/15E148 Safari/604.1",
			platform: "iPhone",
		}, nil
	case "safari": // An iPad says the same as a Mac.
		return identity{
			agent:    "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.0 Safari/605.1.15",
			platform: "MacIntel",
		}, nil
	case "android":
		return identity{
			agent:    "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/" + major + ".0.0.0 Mobile Safari/537.36",
			platform: "Linux armv81",
			hints:    hints("Android", true),
		}, nil
	}
	return identity{}, fmt.Errorf("there is no browser called %q to be", name)
}

// thickest is how much of a page a notch or a strip can take. The least pane is still a page with it.
const thickest = 150

// slowest is how many times slower a pane's processor can be.
const slowest = 20

// networks are those that a pane can be on, by name. Speeds are in bytes a second and the wait before
// each answer is in milliseconds. They are what the browser's own tools take a phone on 4G, on a poor 4G and
// on 3G to have.
var networks = map[string]struct {
	wait, down, up float64
	none           bool
}{
	"":       {0, -1, -1, false},
	"fair":   {165, 9e6 / 8 * 0.9, 1.5e6 / 8 * 0.9, false},
	"slow":   {562.5, 1.6e6 / 8 * 0.9, 750e3 / 8 * 0.9, false},
	"slower": {2000, 500e3 / 8 * 0.8, 500e3 / 8 * 0.8, false},
	"none":   {0, 0, 0, true},
}

var (
	aLanguage = regexp.MustCompile(`^[A-Za-z]{2,3}(-[A-Za-z0-9]{2,8}){0,3}$`)
	aZone     = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_+-]*(/[A-Za-z0-9_+-]+){0,2}$`)
	aSpot     = regexp.MustCompile(`^\d{1,5},\d{1,5}$`)
)

// coordinates reads a place, as a map or a person writes it.
func coordinates(place string) (latitude, longitude float64, err error) {
	north, east, both := strings.Cut(place, ",")
	latitude, wrong := strconv.ParseFloat(strings.TrimSpace(north), 64)
	longitude, wrongToo := strconv.ParseFloat(strings.TrimSpace(east), 64)
	// What isn't a number is in no range either.
	if !both || wrong != nil || wrongToo != nil || !(math.Abs(latitude) <= 90) || !(math.Abs(longitude) <= 180) {
		return 0, 0, errors.New("a place is a latitude and a longitude, such as 30.04, 31.24")
	}
	return latitude, longitude, nil
}

func (p Pane) check() error {
	if p.Width < least || p.Width > most || p.Height < least || p.Height > most {
		return fmt.Errorf("a pane can be from %d to %d pixels each way", least, most)
	}
	if p.Density != 0 && !(p.Density >= 1 && p.Density <= densest) {
		return fmt.Errorf("a pane's density can be from 1 to %d", densest)
	}
	switch p.Scheme {
	case "", "light", "dark":
	default:
		return fmt.Errorf("there is no colour scheme called %q", p.Scheme)
	}
	switch p.Motion {
	case "", "reduce", "no-preference":
	default:
		return fmt.Errorf("there is no motion setting called %q", p.Motion)
	}
	if p.Language != "" && !aLanguage.MatchString(p.Language) {
		return fmt.Errorf("%q is no language. One is written as in en-GB or ar", p.Language)
	}
	if p.Zone != "" && !aZone.MatchString(p.Zone) {
		return fmt.Errorf("%q is no time zone. One is written as in Africa/Cairo", p.Zone)
	}
	if p.Place != "" {
		if _, _, err := coordinates(p.Place); err != nil {
			return err
		}
	}
	if p.Spot != "" && !aSpot.MatchString(p.Spot) {
		return fmt.Errorf("a pane can't be put at %q", p.Spot)
	}

	if _, known := networks[p.Network]; !known {
		return fmt.Errorf("there is no network called %q", p.Network)
	}
	if err := checkSession(p.Session); err != nil {
		return err
	}
	if p.Installed && p.Session != "" {
		return errors.New("a pane that is an installed app can't have a sign-in of its own: the browser has no apps there")
	}
	if err := checkOwn(p.Own); err != nil {
		return err
	}
	for what, taken := range map[string]int{"notch": p.Notch, "strip": p.Strip} {
		if taken < 0 || taken > thickest {
			return fmt.Errorf("a pane's %s can take up to %d pixels", what, thickest)
		}
	}
	if p.Bars < 0 || p.Bars > p.Height/2 {
		return errors.New("the browser's bars can take up to half of a pane")
	}
	if p.Slowed < 0 || p.Slowed > slowest {
		return fmt.Errorf("a pane's processor can be up to %d times slower", slowest)
	}
	switch p.Contrast {
	case "", "more", "less":
	default:
		return fmt.Errorf("there is no contrast called %q", p.Contrast)
	}
	switch p.Agent {
	case "", "iphone", "safari", "android":
	default:
		return fmt.Errorf("there is no browser called %q to be", p.Agent)
	}
	return nil
}

// settings puts what a pane emulates into the browser's terms, but for its size and touch. Frames
// are told the same.
func (p Pane) settings(own *chromium.Browser) ([]setting, error) {
	who, err := identityOf(p.Agent, own, runtime.GOOS)
	if err != nil {
		return nil, err
	}
	agent := map[string]any{"userAgent": who.agent}
	if who.platform != "" {
		agent["platform"] = who.platform
	}
	if who.hints != nil {
		agent["userAgentMetadata"] = who.hints
	}
	if p.Language != "" {
		agent["acceptLanguage"] = p.Language // What it asks servers for, and what it says to pages.
		if short, _, more := strings.Cut(p.Language, "-"); more {
			agent["acceptLanguage"] = p.Language + "," + short
		}
	}
	network := networks[p.Network]
	place := map[string]any{} // Without one, the browser says that there is no telling.
	if p.Place != "" {
		latitude, longitude, err := coordinates(p.Place)
		if err != nil {
			return nil, err
		}
		place = map[string]any{"latitude": latitude, "longitude": longitude, "accuracy": 20}
	}
	when := func(is bool, value string) string {
		if is {
			return value
		}
		return ""
	}
	saving, headers := map[string]any{}, map[string]string{} // Without a word for it, it is whatever the system says.
	if p.Saving {
		saving["dataSaverEnabled"] = true
		headers["Save-Data"] = "on" // The browser only tells the page.
	}
	return []setting{
		// Empty is whatever the system says.
		{"Emulation.setEmulatedMedia", map[string]any{"media": when(p.Print, "print"), "features": []map[string]string{
			{"name": "prefers-color-scheme", "value": p.Scheme},
			{"name": "prefers-reduced-motion", "value": p.Motion},
			{"name": "prefers-contrast", "value": p.Contrast},
			{"name": "forced-colors", "value": when(p.Forced, "active")},
			{"name": "prefers-reduced-transparency", "value": when(p.Opaque, "reduce")},
		}}},
		{"Emulation.setDataSaverOverride", saving},
		{"Network.setExtraHTTPHeaders", map[string]any{"headers": headers}},
		{"Emulation.setUserAgentOverride", agent},
		{"Network.emulateNetworkConditions", map[string]any{"offline": network.none, "latency": network.wait, "downloadThroughput": network.down, "uploadThroughput": network.up}},
		{"Emulation.setCPUThrottlingRate", map[string]any{"rate": max(1, p.Slowed)}},
		{"Emulation.setGeolocationOverride", place},
		{"Emulation.setLocaleOverride", map[string]any{"locale": p.Language}},
		{"Emulation.setTimezoneOverride", map[string]any{"timezoneId": p.Zone}},
	}, nil
}

// emulate has the page be told what the pane says.
func (p *page) emulate(ctx context.Context, pane Pane, own *chromium.Browser) error {
	settings, err := pane.settings(own)
	if err != nil {
		return err
	}
	if err := p.size(ctx, pane); err != nil {
		return err
	}
	p.told.mu.Lock()
	p.told.settings = settings
	if p.told.touch.Swap(pane.Touch) != pane.Touch {
		settings = append([]setting{touching(pane.Touch)}, settings...)
	}
	frames := make([]*chromium.Page, 0, len(p.told.frames))
	for _, frame := range p.told.frames {
		frames = append(frames, frame)
	}
	p.told.mu.Unlock()
	for _, setting := range settings {
		if err := p.Call(ctx, setting.method, setting.params, nil); err != nil {
			var refusal *chromium.Error
			switch {
			case !errors.As(err, &refusal):
			case setting.method == "Emulation.setTimezoneOverride":
				return fmt.Errorf("the browser knows no time zone called %q", pane.Zone)
			case setting.method == "Emulation.setLocaleOverride":
				return fmt.Errorf("the browser knows no language called %q", pane.Language)
			}
			return err
		}
		for _, frame := range frames {
			_ = frame.Send(setting.method, setting.params) // It may have gone meanwhile.
		}
	}
	if pane.Place == "" {
		return nil
	}
	// This is for every pane, because they share a profile. By now each has a place of its own, or
	// none, so that no page is ever told where this computer is.
	granted := map[string]any{"permission": map[string]any{"name": "geolocation"}, "setting": "granted"}
	if p.session != "" {
		granted["browserContextId"] = p.session
	}
	return own.Call(ctx, "Browser.setPermission", granted, nil)
}

// cut reports whether the pane is to have no network.
func (p *page) cut() bool {
	p.told.mu.Lock()
	defer p.told.mu.Unlock()
	return slices.ContainsFunc(p.told.settings, func(setting setting) bool { return setting.params["offline"] == true })
}

// begin has every page that the pane opens from now on begin as the pane says. It comes after page.js.
func (p *page) begin(ctx context.Context, pane Pane) error {
	for _, given := range p.opening {
		if err := p.Call(ctx, "Page.removeScriptToEvaluateOnNewDocument", map[string]any{"identifier": given}, nil); err != nil {
			return err
		}
	}
	p.opening = nil
	var scripts []map[string]any
	if pane.RTL {
		scripts = append(scripts, map[string]any{"source": "panesthesia.turn('rtl')", "worldName": world})
	}
	// Safari on a phone or a tablet has a word of its own for it, and pages ask for that. It is for the page itself.
	if pane.Agent == "iphone" || pane.Agent == "safari" && pane.Touch {
		scripts = append(scripts, map[string]any{"source": fmt.Sprintf(
			"Object.defineProperty(Navigator.prototype, 'standalone', { get: () => %t, enumerable: true, configurable: true })", pane.Installed)})
	}
	for _, script := range scripts {
		var made struct {
			ID string `json:"identifier"`
		}
		if err := p.Call(ctx, "Page.addScriptToEvaluateOnNewDocument", script, &made); err != nil {
			return err
		}
		p.opening = append(p.opening, made.ID)
	}
	return nil
}

// bars returns by how much the browser's bars make the page less high. An installed app has none.
func (p Pane) bars() int {
	if p.Installed {
		return 0
	}
	return p.Bars
}

// density returns how many of its screen's pixels make one of the page's.
func (p Pane) density() float64 {
	if p.Density == 0 {
		return 1
	}
	return p.Density
}

// tellAgain tells a page that has just come what the browser forgets with each page: what a phone takes of it,
// and whether it is laid out for print. This only sends, because it is called for what the browser says.
func (p *page) tellAgain() {
	p.told.mu.Lock()
	defer p.told.mu.Unlock()
	for _, setting := range p.told.taken {
		_ = p.Send(setting.method, setting.params)
	}
	for _, setting := range p.told.settings {
		if setting.params["media"] == "print" {
			_ = p.Send(setting.method, setting.params)
		}
	}
}

// size has the page be laid out for a pane of that size.
func (p *page) size(ctx context.Context, pane Pane) error { return p.sizeAbove(ctx, pane, 0) }

// sizeAbove leaves out what a keyboard takes.
func (p *page) sizeAbove(ctx context.Context, pane Pane, keyboard int) error {
	insets := pane.insets()
	if keyboard > 0 {
		insets["bottom"] = 0
	}
	size := setting{"Emulation.setDeviceMetricsOverride", map[string]any{
		"width": pane.Width, "height": pane.Height - keyboard, "deviceScaleFactor": pane.density(),
		// This is what makes a page that wasn't made for phones wider than one.
		"mobile": pane.Touch,
	}}
	p.drawing.mu.Lock()
	p.drawing.size = size
	p.drawing.late = p.drawing.cancel != nil
	p.drawing.mu.Unlock()
	p.told.dense.Store(math.Float64bits(pane.density()))
	taken := []setting{
		{"Emulation.setSafeAreaInsetsOverride", map[string]any{"insets": insets}},
		{"Emulation.setSmallViewportHeightDifferenceOverride", map[string]any{"difference": pane.bars()}},
	}
	p.told.mu.Lock()
	p.told.taken = taken
	p.told.mu.Unlock()
	for _, setting := range append([]setting{size}, taken...) {
		if err := p.Call(ctx, setting.method, setting.params, nil); err != nil {
			return err
		}
	}
	return nil
}

// tellFrames has every frame from another site told what the page is. Each runs apart from the
// page and would otherwise be told the truth. What it says is heard as well. A frame waits until that
// is done.
func (p *page) tellFrames(ctx context.Context, hear func(frame *chromium.Page)) error {
	p.told.frames = map[string]*chromium.Page{}
	var watch func(of *chromium.Page)
	watch = func(of *chromium.Page) {
		of.On("Target.attachedToTarget", func(params json.RawMessage) {
			var made struct {
				Session string `json:"sessionId"`
			}
			if json.Unmarshal(params, &made) != nil {
				return
			}
			frame := of.Inside(made.Session)
			p.told.mu.Lock()
			p.told.frames[made.Session] = frame
			settings := slices.Concat(p.told.settings, p.told.strained)
			if p.told.sight.method != "" {
				settings = append([]setting{p.told.sight}, settings...)
			}
			if p.told.touch.Load() {
				settings = append([]setting{touching(true)}, settings...)
			}
			p.told.mu.Unlock()
			watch(frame)
			hear(frame)
			_ = frame.Send(attach.method, attach.params)
			_ = frame.Send("Runtime.enable", nil)
			_ = frame.Send("Log.enable", nil)
			_ = frame.Send(watching.method, watching.params)
			for _, setting := range settings {
				_ = frame.Send(setting.method, setting.params)
			}
			_ = frame.Send("Runtime.runIfWaitingForDebugger", nil)
		})
		of.On("Target.detachedFromTarget", func(params json.RawMessage) {
			var gone struct {
				Session string `json:"sessionId"`
			}
			if json.Unmarshal(params, &gone) != nil {
				return
			}
			p.told.mu.Lock()
			frame := p.told.frames[gone.Session]
			delete(p.told.frames, gone.Session)
			p.told.mu.Unlock()
			if frame != nil {
				frame.Forget()
			}
		})
	}
	watch(p.Page)
	return p.Call(ctx, attach.method, attach.params, nil)
}

var attach = setting{"Target.setAutoAttach", map[string]any{
	"autoAttach": true, "waitForDebuggerOnStart": true, "flatten": true,
	"filter": []map[string]any{{"type": "iframe"}, {"type": "worker"}},
}}

// Change sets what a pane emulates. A page learns some of it only as it loads, so if that
// changed it is loaded again.
func (s *Service) Change(ctx context.Context, pane Pane) error {
	if err := pane.check(); err != nil {
		return err
	}
	s.arranging.Lock()
	defer s.arranging.Unlock()
	ctx, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	page, err := s.page(pane.ID)
	if err != nil {
		return err
	}
	s.mu.Lock()
	browser := s.browser
	shown := s.focus.stretched(pane)
	s.mu.Unlock()
	if browser == nil {
		return errNotRunning
	}
	page.mu.Lock()
	before := page.pane
	before.Spot = shown.Spot // Only the canvas has to do with it.
	if pane.Session != before.Session || pane.Installed != before.Installed {
		page.mu.Unlock()
		return s.exchange(ctx, browser, page, pane, shown)
	}
	defer page.mu.Unlock()
	if shown != before {
		page.leave(ctx)
		if err := page.emulate(ctx, shown, browser); err != nil {
			_ = page.emulate(ctx, before, browser) // All of it or none.
			return err
		}
		if err := page.begin(ctx, shown); err != nil {
			return err
		}
		page.pane = shown
		if page.streaming {
			page.settler.again()
		}
	}
	others := s.common() // While it is still known whether this one is where the others are.
	s.became(pane)
	if pane.Own != before.Own || pane.Stays != before.Stays {
		if to := pane.where(others); to != "" && to != page.where.address() {
			page.hearOut(ctx)
			return page.Send("Page.navigate", map[string]any{"url": to})
		}
	}
	// A picture that has come isn't exchanged for a smaller one, so density counts too.
	if pane.Touch != before.Touch || pane.Agent != before.Agent || pane.density() != before.density() || pane.Saving != before.Saving ||
		pane.Language != before.Language || pane.Zone != before.Zone || pane.RTL != before.RTL {
		return page.reload(ctx, false)
	}
	return nil
}

// became notes what a pane is now.
func (s *Service) became(pane Pane) {
	s.mu.Lock()
	for i := range s.panes {
		if s.panes[i].ID == pane.ID {
			s.panes[i] = pane
		}
	}
	s.mu.Unlock()
	s.keep()
}

// reload loads the page again, and if it is to be fresh, without what the browser has kept of it.
// One that a form led to is asked for afresh, because sending the form a second time could order
// something twice.
func (p *page) reload(ctx context.Context, fresh bool) error {
	been, err := p.history(ctx)
	if err != nil {
		return err
	}
	now := been.at(been.Current)
	if now == "" {
		return nil
	}
	p.hearOut(ctx)
	if been.Entries[been.Current].By == "form_submit" {
		address, _, _ := strings.Cut(now, "#") // With one it would only scroll.
		return p.Call(ctx, "Page.navigate", map[string]any{"url": address}, nil)
	}
	return p.Call(ctx, "Page.reload", map[string]any{"ignoreCache": fresh}, nil)
}
