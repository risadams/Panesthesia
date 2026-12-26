package chromium

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// flags start every browser. With no window there is nobody to see a first-run page or a
// question about the default browser, and nothing here is a browser anyone signs in to, so what
// it would do on its own account in the background is turned off.
var flags = []string{
	"--headless=new",
	// There is always a mouse, whatever this computer has. Without this, a page is told what is
	// plugged in here, and a pane without a touch screen may say that it has nothing at all.
	"--blink-settings=primaryHoverType=2,availableHoverTypes=2,primaryPointerType=4,availablePointerTypes=4",
	"--no-first-run",
	"--no-default-browser-check",
	"--disable-default-apps",
	"--disable-sync",
	"--disable-background-networking",
	"--disable-features=" + strings.Join(off, ","),
	// Nothing turns off asking who is signed in. This is only where the browser itself asks, and a
	// port that it never connects to. Pages reach Google as ever.
	"--gaia-url=http://127.0.0.1:9",
	"--google-base-url=http://127.0.0.1:9",
	// A page it goes back to would otherwise come back as it was left, without saying so.
	"--disable-back-forward-cache",
	"--disable-component-update",
	// What it opens is seed, in place of its own start page, which asks Google for things. Without
	// the others it runs the extensions it comes with.
	"--app=" + seed,
	"--disable-extensions",
	"--disable-component-extensions-with-background-pages",
	// Panes are all watched at once. Chromium would slow down the ones it takes to be hidden.
	"--disable-renderer-backgrounding",
	"--disable-background-timer-throttling",
	"--disable-backgrounding-occluded-windows",
}

// seed is an empty page in a window for an installed app. The browser opens such a window only as it starts.
// But a window that this page opens is one as well, and NewInstalledPage has it do that.
const seed = "data:text/html,Panesthesia"

// off is what the browser would otherwise do by itself. Only the last list of these that it is given
// counts, so they are all here, and each browser passes over the names it doesn't know.
var off = []string{
	// What is left of what Chrome asks Google for: the time, whether its search has AI, keys for
	// looking up addresses, and a head start on a search.
	"NetworkTimeServiceQuerying", "AimServerEligibilityEnabled", "SafeBrowsingHashPrefixRealTimeLookups", "PreconnectToSearch",
	// Machine learning models, which it fetches for itself,
	"OptimizationHints", "OptimizationGuideModelDownloading", "OptimizationGuideModelExecution",
	"ScreenAIOCREnabled", "ScreenAIMainContentExtractionEnabled",
	// or when a page asks it to. To a page, it is a browser that has none.
	"AIPromptAPI", "AIPromptAPIForWorkers", "AISummarizationAPI", "AISummarizationAPIForWorkers", "AIWriterAPI", "AIWriterAPIForWorkers",
	"AIRewriterAPI", "AIRewriterAPIForWorkers", "AIProofreadingAPI", "AIEmbeddingsAPI", "AIEmbeddingsAPIForWorkers",
	"AIDecisionModelAPI", "AIDecisionModelAPIForWorkers", "TranslationAPI", "LanguageDetectionAPI", "OnDeviceWebSpeech",
	// Edge signs a new profile in with the account that Windows uses. It tells Microsoft which pages
	// are opened, to warn of dangerous ones, and asks for experiments, shopping settings and the like.
	"msImplicitSignin", "msForceBrowserSignIn", "msSmartScreenProtection", "msUXConfigService", "msEdgeShoppingCohorts", "msEdgeMouseGestureSupported",
}

// edge is for Edge alone. Nothing turns off fetching its list of ads to block, so it can't find where
// that is.
var edge = []string{"--host-resolver-rules=MAP edge.microsoft.com ~NOTFOUND"}

// flagsFor returns the flags for the browser whose program file is at path.
func flagsFor(path string) []string {
	if strings.Contains(strings.ToLower(filepath.Base(path)), "edge") {
		return append(slices.Clone(flags), edge...)
	}
	return flags
}

// Browser is a running browser with no window.
type Browser struct {
	// Product is the name and version the browser gives itself, such as "Chrome/159.0.8154.113".
	Product string
	// Agent is the user agent it gives to pages, such as "Mozilla/5.0 (Windows NT 10.0; …".
	Agent string

	conn    *conn
	process *os.Process
	exited  chan struct{}
	closing sync.Once

	refused string // The folder of what it began to download.

	closed atomic.Value // The target of the DevTools that were closed last, a string.

	planting sync.Mutex   // Held while seed opens a window.
	planted  *Page        // The page that has seed. Nil until it's needed.
	plants   int          // How many windows it has opened.
	seeded   atomic.Value // Its target, a string.
}

// refused is where the browser puts what it begins to download, in its profile. It refuses every download,
// but by then it has made a file, which stays if it is closed in that moment.
//
// Browser.setDownloadBehavior must never be called, not even to deny them: from then on the browser makes
// that file in the user's own folder of downloads, whatever its settings say.
func refused(profile string) string { return filepath.Join(profile, "Refused downloads") }

// settle gives a profile the settings that no flag has, and leaves its others as they are.
func settle(profile, system string) error {
	profile, err := filepath.Abs(profile) // The browser passes over a folder that isn't given whole.
	if err != nil {
		return err
	}
	if err := errors.Join(os.RemoveAll(refused(profile)), os.MkdirAll(refused(profile), 0o700), os.MkdirAll(filepath.Join(profile, "Default"), 0o700)); err != nil {
		return err
	}
	path := filepath.Join(profile, "Default", "Preferences")
	settings, download := map[string]json.RawMessage{}, map[string]any{}
	written, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		// Only on Linux does the browser bring its own spelling checker, whose dictionary it would
		// fetch from Google.
		if system == "linux" {
			settings["spellcheck"] = json.RawMessage(`{"dictionaries":[],"dictionary":""}`)
		}
	case err != nil:
		return err
	case json.Unmarshal(written, &settings) != nil || settings == nil:
		settings = map[string]json.RawMessage{} // The browser would begin anew as well.
	}
	if json.Unmarshal(settings["download"], &download) != nil || download == nil {
		download = map[string]any{}
	}
	download["default_directory"], download["prompt_for_download"] = refused(profile), false
	if settings["download"], err = json.Marshal(download); err != nil {
		return err
	}
	settings["download_restrictions"] = json.RawMessage("3") // Every one is.
	if written, err = json.Marshal(settings); err != nil {
		return err
	}
	if err := os.WriteFile(path+".new", written, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}

// Start runs the browser with the profile in the folder named, which is made if it isn't there,
// and waits until it answers. The browser stops when Close is called. It also stops when this
// process ends in any other way, because its end of the pipe closes.
//
// Only one browser can use a profile at a time.
func Start(ctx context.Context, installed Installed, profile string) (*Browser, error) {
	if err := os.MkdirAll(profile, 0o700); err != nil {
		return nil, fmt.Errorf("making the browser's profile: %w", err)
	}
	if err := settle(profile, runtime.GOOS); err != nil {
		return nil, fmt.Errorf("making the browser's profile: %w", err)
	}
	theirIn, ourOut, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	ourIn, theirOut, err := os.Pipe()
	if err != nil {
		return nil, errors.Join(err, theirIn.Close(), ourOut.Close())
	}

	cmd := exec.Command(installed.Path, append([]string{"--user-data-dir=" + profile}, flagsFor(installed.Path)...)...)
	var family family
	family.prepare(cmd)
	err = givePipe(cmd, theirIn, theirOut)
	if err == nil {
		err = cmd.Start()
	}
	if err == nil {
		if err = family.adopt(cmd); err != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}
	// The browser has its own copies now. Holding on to these would keep the pipe open after it
	// has gone.
	_ = theirIn.Close()
	_ = theirOut.Close()
	if err != nil {
		return nil, errors.Join(fmt.Errorf("starting %s: %w", installed.Name, err), ourIn.Close(), ourOut.Close())
	}

	b := &Browser{conn: newConn(ourIn, ourOut), process: cmd.Process, exited: make(chan struct{}), refused: refused(profile)}
	go func() {
		_ = cmd.Wait()
		family.end(time.Second)
		_ = ourIn.Close()
		close(b.exited)
	}()

	var version struct {
		Product string `json:"product"`
		Agent   string `json:"userAgent"`
	}
	if err := b.Call(ctx, "Browser.getVersion", nil, &version); err != nil {
		b.Close()
		if errors.Is(err, ErrClosed) {
			return nil, fmt.Errorf("%s stopped as soon as it started: its profile may be in use by another copy (%s)", installed.Name, profile)
		}
		return nil, fmt.Errorf("waiting for %s to answer: %w", installed.Name, err)
	}
	b.Product, b.Agent = version.Product, version.Agent
	return b, nil
}

// Version is the number in Product, such as "159.0.8154.113".
func (b *Browser) Version() string {
	_, version, _ := strings.Cut(b.Product, "/")
	return version
}

// ID is the number of the browser's process.
func (b *Browser) ID() int { return b.process.Pid }

// Done is closed when the browser has gone, whoever ended it.
func (b *Browser) Done() <-chan struct{} { return b.exited }

// Close stops the browser and waits for it to go. It asks first, so that the profile is left
// tidy, and ends the process if that takes too long.
func (b *Browser) Close() {
	b.closing.Do(func() {
		_, _, _ = b.conn.send("", "Browser.close", nil)
		select {
		case <-b.exited:
		case <-time.After(3 * time.Second):
			_ = b.process.Kill()
			<-b.exited
		}
		_ = b.conn.out.Close()
		// On Windows the browser's helpers may still have it open for a moment after the browser has gone.
		for until := time.Now().Add(3 * time.Second); os.RemoveAll(b.refused) != nil && time.Now().Before(until); {
			time.Sleep(50 * time.Millisecond)
		}
	})
	<-b.exited
}

// Call sends a command to the browser as a whole, waits for its answer, and reads that into
// result unless result is nil.
func (b *Browser) Call(ctx context.Context, method string, params, result any) error {
	return b.conn.call(ctx, "", method, params, result)
}

// KeepWindowsShut closes every window that a page opens, before anything loads in it. The page that
// tried is told by its own Page.windowOpen. Pages from NewPage and NewInstalledPage aren't affected, and nor
// are DevTools, which open a page that they need.
func (b *Browser) KeepWindowsShut(ctx context.Context) error {
	tools := map[string]bool{} // Only the handler uses it, and that is never called twice at once.
	b.conn.on("", "Target.attachedToTarget", func(params json.RawMessage) {
		var made struct {
			Session string `json:"sessionId"`
			Of      struct {
				Target string `json:"targetId"`
				Opener string `json:"openerId"`
				URL    string `json:"url"`
			} `json:"targetInfo"`
		}
		if json.Unmarshal(params, &made) != nil {
			return
		}
		// Whatever opened it waits until it runs.
		send := func(session, method string, params any) {
			if id, _, err := b.conn.send(session, method, params); err == nil {
				b.conn.forget(id)
			}
		}
		if strings.HasPrefix(made.Of.URL, "devtools:") { // No page can open these.
			tools[made.Of.Target] = true
		}
		if made.Of.Opener != "" && !tools[made.Of.Opener] && made.Of.Opener != b.seeded.Load() {
			send("", "Target.closeTarget", map[string]any{"targetId": made.Of.Target})
		}
		send(made.Session, "Runtime.runIfWaitingForDebugger", nil)
	})
	return b.Call(ctx, "Target.setAutoAttach", map[string]any{
		"autoAttach": true, "waitForDebuggerOnStart": true, "flatten": true, "filter": []map[string]any{{"type": "page"}, {"type": "other"}},
	}, nil)
}

// Page is one page in the browser. Each pane has one.
type Page struct {
	browser *Browser
	target  string
	session string
	tools   bool // Whether it is DevTools.
}

// NewSession makes a place whose pages share cookies and storage with each other, and with no other page. The
// browser keeps it in memory, and it goes with the browser.
func (b *Browser) NewSession(ctx context.Context) (string, error) {
	var made struct {
		ID string `json:"browserContextId"`
	}
	err := b.Call(ctx, "Target.createBrowserContext", nil, &made)
	return made.ID, err
}

// EndSession closes the pages of a session and forgets what they stored.
func (b *Browser) EndSession(ctx context.Context, session string) error {
	return b.Call(ctx, "Target.disposeBrowserContext", map[string]any{"browserContextId": session}, nil)
}

// NewPage opens an empty page, in the profile.
func (b *Browser) NewPage(ctx context.Context) (*Page, error) { return b.NewPageIn(ctx, "") }

// NewPageIn opens an empty page in a session, or in the profile if that is empty.
func (b *Browser) NewPageIn(ctx context.Context, session string) (*Page, error) {
	var made struct {
		Target string `json:"targetId"`
	}
	// A window of its own, because Chromium only draws the front tab of each window.
	params := map[string]any{"url": "about:blank", "newWindow": true}
	if session != "" {
		params["browserContextId"] = session
	}
	if err := b.Call(ctx, "Target.createTarget", params, &made); err != nil {
		return nil, err
	}
	return b.attach(ctx, made.Target)
}

// NewInstalledPage opens an empty page as the browser would show an installed app. The site's CSS and scripts
// find that its display mode is standalone. It is always in the profile, because a session has no apps.
func (b *Browser) NewInstalledPage(ctx context.Context) (*Page, error) {
	b.planting.Lock()
	defer b.planting.Unlock()
	if b.planted == nil {
		target, err := b.targetAt(ctx, seed)
		if err != nil {
			return nil, err
		}
		if b.planted, err = b.attach(ctx, target); err != nil {
			return nil, err
		}
		b.seeded.Store(target)
	}
	// The browser doesn't say which window came of it, so its address does.
	b.plants++
	address := fmt.Sprintf("about:blank#installed-%d", b.plants)
	if err := b.planted.Call(ctx, "Runtime.evaluate", map[string]any{
		"expression": fmt.Sprintf("void open('%s', '_blank', 'popup,noopener')", address), "userGesture": true,
	}, nil); err != nil {
		return nil, err
	}
	target, err := b.targetAt(ctx, address)
	if err != nil {
		return nil, err
	}
	page, err := b.attach(ctx, target)
	if err != nil {
		return nil, err
	}
	var is struct {
		Result struct {
			Value bool `json:"value"`
		} `json:"result"`
	}
	err = page.Call(ctx, "Runtime.evaluate", map[string]any{"expression": "matchMedia('(display-mode: standalone)').matches"}, &is)
	if err == nil && !is.Result.Value {
		err = errors.New("this browser can't show a page as an installed app")
	}
	if err != nil {
		return nil, errors.Join(err, page.Close(ctx))
	}
	return page, nil
}

// targetAt waits for a page to be at an address.
func (b *Browser) targetAt(ctx context.Context, address string) (string, error) {
	for {
		var open struct {
			Targets []struct {
				ID  string `json:"targetId"`
				URL string `json:"url"`
			} `json:"targetInfos"`
		}
		if err := b.Call(ctx, "Target.getTargets", nil, &open); err != nil {
			return "", err
		}
		for _, target := range open.Targets {
			if target.URL == address {
				return target.ID, nil
			}
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(10 * time.Millisecond):
		}
	}
}

// OpenTools opens the browser's own DevTools for a page. They are a page too.
func (b *Browser) OpenTools(ctx context.Context, of *Page) (*Page, error) {
	var made struct {
		Target string `json:"targetId"`
	}
	for {
		if err := b.Call(ctx, "Target.openDevTools", map[string]any{"targetId": of.target}, &made); err != nil {
			return nil, err
		}
		// Right after they were closed, the browser still hands out those that are about to go.
		if made.Target != b.closed.Load() {
			page, err := b.attach(ctx, made.Target)
			if err != nil {
				return nil, err
			}
			page.tools = true
			return page, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(20 * time.Millisecond):
		}
	}
}

func (b *Browser) attach(ctx context.Context, target string) (*Page, error) {
	var attached struct {
		Session string `json:"sessionId"`
	}
	if err := b.Call(ctx, "Target.attachToTarget", map[string]any{"targetId": target, "flatten": true}, &attached); err != nil {
		return nil, err
	}
	return &Page{browser: b, target: target, session: attached.Session}, nil
}

// Beside attaches to the page once more. What only lasts for as long as someone is attached can be set
// there, and Leave ends all of it.
func (p *Page) Beside(ctx context.Context) (*Page, error) { return p.browser.attach(ctx, p.target) }

// Leave lets go of a page that Beside returned.
func (p *Page) Leave() {
	if id, _, err := p.browser.conn.send("", "Target.detachFromTarget", map[string]any{"sessionId": p.session}); err == nil {
		p.browser.conn.forget(id)
	}
	p.browser.conn.drop(p.session)
}

// Call sends a command to the page, waits for its answer, and reads that into result unless
// result is nil.
func (p *Page) Call(ctx context.Context, method string, params, result any) error {
	return p.browser.conn.call(ctx, p.session, method, params, result)
}

// Send sends a command to the page and doesn't wait for its answer.
func (p *Page) Send(method string, params any) error {
	id, _, err := p.browser.conn.send(p.session, method, params)
	if err == nil {
		p.browser.conn.forget(id)
	}
	return err
}

// On calls handle for each event of the kind named, in the order they happen. There is one
// handler for each kind, and nil removes it.
//
// Nothing else is heard from the browser until handle returns. So it must be quick, and it must
// not use Call, whose answer could never arrive. It may use Send.
func (p *Page) On(event string, handle func(params json.RawMessage)) {
	p.browser.conn.on(p.session, event, handle)
}

// Frame is the browser's name for the page's own frame, as opposed to those inside it.
func (p *Page) Frame() string { return p.target }

// Inside returns a frame or a worker of the page, by the session the browser gave it. It takes
// the same commands as a page.
func (p *Page) Inside(session string) *Page {
	return &Page{browser: p.browser, target: p.target, session: session}
}

// Forget removes every handler, for a frame that has gone.
func (p *Page) Forget() { p.browser.conn.drop(p.session) }

// Close closes the page.
func (p *Page) Close(ctx context.Context) error {
	if p.tools {
		p.browser.closed.Store(p.target)
	}
	err := p.browser.Call(ctx, "Target.closeTarget", map[string]any{"targetId": p.target}, nil)
	p.browser.conn.drop(p.session)
	return err
}
