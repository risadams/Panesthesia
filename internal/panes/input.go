package panes

import (
	"context"
	"fmt"
	"runtime"
	"time"
	"unicode/utf16"
)

// Event is something done in a pane, with the pointer or the keyboard. Which fields count depends
// on its kind.
type Event struct {
	// "move", "press", "release" or "wheel" for the pointer, "keydown" or "keyup" for a key,
	// "compose" for a word an input method hasn't finished, "text" for text that came without
	// keys, and "paste". "choose" is the answer to an Ask.
	Kind string `json:"kind"`
	Keys int    `json:"keys,omitempty"` // Held down: Alt 1, Control 2, Meta 4, Shift 8.

	X      float64 `json:"x,omitempty"` // In the pane's CSS pixels, as is Y.
	Y      float64 `json:"y,omitempty"`
	Button string  `json:"button,omitempty"` // "left", "middle" or "right".
	Held   int     `json:"held,omitempty"`   // The buttons held down, as a DOM event's buttons.
	Clicks int     `json:"clicks,omitempty"` // 2 for the second press of a double click.
	DeltaX float64 `json:"deltaX,omitempty"`
	DeltaY float64 `json:"deltaY,omitempty"`

	Key      string `json:"key,omitempty"` // This and the next three are as in a DOM event.
	Code     string `json:"code,omitempty"`
	KeyCode  int    `json:"keyCode,omitempty"`
	Location int    `json:"location,omitempty"`
	Repeat   bool   `json:"repeat,omitempty"`
	// What the key types, or what is composed, pasted or chosen. For a drop-down that is the
	// option's place in the list, from 0.
	Text string `json:"text,omitempty"`
}

const (
	alt = 1 << iota
	control
	meta
	shift
)

var pointerKinds = map[string]string{"move": "mouseMoved", "press": "mousePressed", "release": "mouseReleased", "wheel": "mouseWheel"}

// Input passes on what was done in a pane, in order, and has the others do the same. The window
// sends one batch at a time: two calls at once could swap a press and its release.
func (s *Service) Input(ctx context.Context, id int, events []Event) error {
	page, err := s.page(id)
	if err != nil {
		return err
	}
	if page.where.crashed.Load() {
		return nil
	}
	page.using.Lock()
	defer page.using.Unlock()
	page.settler.touch()
	followed := s.sync.lead(id)
	page.pointing.Lock()   // From here on, no other pane moves the pointer in this one.
	page.pointing.Unlock() //nolint:staticcheck // It only waits for one that is doing so.
	shrunk := page.told.shrunk()
	for _, event := range events {
		event.X, event.Y = event.X/shrunk, event.Y/shrunk
		if event.Kind == "press" || event.Kind == "keydown" {
			s.unnote(id, true)
		}
		// What it is done to has to be described first, because doing it can change the page.
		next := action{leader: page, event: event}
		if event.Kind == "choose" {
			next.target = s.choose(ctx, page, event.Text)
		} else if followed {
			next.target, next.same = s.target(ctx, page, event)
		}
		if err := s.do(ctx, page, event); err != nil {
			return err
		}
		if event.Kind == "release" || event.Kind == "keydown" && event.Text == "\r" || event.Kind == "keyup" {
			s.lookForCopied()
		}
		if !followed {
			continue
		}
		if _, pointer := pointerKinds[event.Kind]; pointer && page.told.touch.Load() {
			s.finger(ctx, next)
		} else if event.Kind != "wheel" { // That is followed by what it scrolls.
			s.follow(next)
		}
	}
	return nil
}

// handling is how long a page is given to deal with an event before the next is sent anyway.
const handling = 500 * time.Millisecond

// do gives a page one event.
func (s *Service) do(ctx context.Context, page *page, event Event) error {
	switch event.Kind {
	case "paste":
		return s.paste(ctx, page, event.Text)
	case "choose": // Input does this, because it knows what it is about.
		return nil
	}
	put := func(event Event) (string, map[string]any, error) { return command(event, runtime.GOOS) }
	if page.told.touch.Load() {
		if _, pointer := pointerKinds[event.Kind]; pointer && event.Kind != "wheel" || event.Kind == "cancel" {
			if !finger(event) {
				return nil
			}
			put = touch
		}
	}
	method, params, err := put(event)
	if err != nil {
		return err
	}
	switch event.Kind {
	case "move", "wheel", "keyup":
		return page.Send(method, params)
	}
	// The rest can move focus or change the page, and what comes next depends on that.
	dealt := make(chan struct{})
	page.dealing.Store(&dealt)
	answered := make(chan error, 1)
	go func() {
		defer close(dealt)
		waiting, cancel := context.WithTimeout(context.WithoutCancel(ctx), repeating)
		defer cancel()
		answered <- page.Call(waiting, method, params, nil)
	}()
	select {
	case err := <-answered:
		return err
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(handling):
		return nil // It has it, and is slow.
	}
}

// hearOut waits until a page has dealt with what was done in it last, if anything was. Only then does
// the browser know whether the page wants to be asked before it is left. One that is stuck is left all
// the same.
func (p *page) hearOut(ctx context.Context) {
	dealt := p.dealing.Load()
	if dealt == nil || p.stopped.Load() || p.where.crashed.Load() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, describing)
	defer cancel()
	select {
	case <-*dealt:
	case <-ctx.Done():
		return
	}
	// The browser hears that a press is done a moment before it hears what the page made of it.
	_ = p.Call(ctx, "Runtime.evaluate", map[string]any{"expression": "0"}, nil)
}

// holding names the button that a DOM event's buttons say is held down.
func holding(buttons int) string {
	switch {
	case buttons&1 != 0:
		return "left"
	case buttons&2 != 0:
		return "right"
	case buttons&4 != 0:
		return "middle"
	}
	return "none"
}

// finger says whether something done with the pointer is something a finger can do. It can't
// hover, and it has no other button.
func finger(event Event) bool {
	switch event.Kind {
	case "press", "release":
		return event.Button == "left"
	case "move":
		return event.Held&1 != 0
	}
	return event.Kind == "cancel"
}

// touch puts something done with the pointer into the browser's terms, as done with a finger.
func touch(event Event) (string, map[string]any, error) {
	kind := map[string]string{"press": "touchStart", "move": "touchMove", "release": "touchEnd", "cancel": "touchCancel"}[event.Kind]
	points := []map[string]any{}
	if event.Kind == "press" || event.Kind == "move" {
		points = append(points, map[string]any{"x": event.X, "y": event.Y})
	}
	return "Input.dispatchTouchEvent", map[string]any{"type": kind, "touchPoints": points, "modifiers": event.Keys}, nil
}

// command puts an event into the browser's terms.
func command(event Event, system string) (string, map[string]any, error) {
	if kind := pointerKinds[event.Kind]; kind != "" {
		params := map[string]any{"type": kind, "x": event.X, "y": event.Y, "buttons": event.Held, "modifiers": event.Keys}
		if event.Button != "" {
			params["button"], params["clickCount"] = event.Button, event.Clicks
		} else if event.Kind == "move" && event.Held != 0 {
			// Without this it is a move with nothing held, and neither selects nor drags.
			params["button"] = holding(event.Held)
		}
		if event.Kind == "wheel" {
			params["deltaX"], params["deltaY"] = event.DeltaX, event.DeltaY
		}
		return "Input.dispatchMouseEvent", params, nil
	}
	switch event.Kind {
	case "keydown", "keyup":
		return "Input.dispatchKeyEvent", keyParams(event, system), nil
	case "compose":
		end := len(utf16.Encode([]rune(event.Text)))
		return "Input.imeSetComposition", map[string]any{"text": event.Text, "selectionStart": end, "selectionEnd": end}, nil
	case "text":
		return "Input.insertText", map[string]any{"text": event.Text}, nil
	}
	return "", nil, fmt.Errorf("nothing in a pane can %q", event.Kind)
}

func keyParams(event Event, system string) map[string]any {
	params := map[string]any{
		"type": "keyUp", "modifiers": event.Keys,
		"key": event.Key, "code": event.Code, "windowsVirtualKeyCode": event.KeyCode,
		// The browser has its own idea of the numeric keypad, and takes only left and right here.
		"isKeypad": event.Location == 3, "location": event.Location % 3,
	}
	if event.Kind == "keyup" {
		return params
	}
	params["type"], params["autoRepeat"] = "rawKeyDown", event.Repeat
	if event.Text != "" {
		params["type"], params["text"] = "keyDown", event.Text
	}
	if system == "darwin" {
		if command := macCommand(event); command != "" {
			params["commands"] = []string{command}
		}
	}
	return params
}

// paste gives the page the text as if it had been pasted in the browser, with the keys that do so.
func (s *Service) paste(ctx context.Context, page *page, text string) error {
	s.mu.Lock()
	clipboard := s.clipboard
	s.mu.Unlock()
	clipboard.mu.Lock()
	defer clipboard.mu.Unlock()
	if err := clipboard.fill(ctx, text); err != nil {
		return err
	}
	key := Event{Kind: "keydown", Key: "v", Code: "KeyV", KeyCode: 'V', Keys: control}
	if runtime.GOOS == "darwin" {
		key.Keys = meta
	}
	// This waits, because the page reads the clipboard when it handles the key.
	if err := page.Call(ctx, "Input.dispatchKeyEvent", keyParams(key, runtime.GOOS), nil); err != nil {
		return err
	}
	key.Kind = "keyup"
	return page.Send("Input.dispatchKeyEvent", keyParams(key, runtime.GOOS))
}

// On Windows and Linux the browser knows what an editing key does. On macOS the system says, and a
// key sent to a browser with no window never passes through it. So the commands it would give
// are named here.
var (
	macMoves = map[string]struct{ plain, word, line string }{
		"ArrowLeft":  {"moveLeft", "moveWordLeft", "moveToLeftEndOfLine"},
		"ArrowRight": {"moveRight", "moveWordRight", "moveToRightEndOfLine"},
		"ArrowUp":    {"moveUp", "moveToBeginningOfParagraph", "moveToBeginningOfDocument"},
		"ArrowDown":  {"moveDown", "moveToEndOfParagraph", "moveToEndOfDocument"},
	}
	macDeletes = map[string]struct{ plain, word, line string }{
		"Backspace": {"deleteBackward", "deleteWordBackward", "deleteToBeginningOfLine"},
		"Delete":    {"deleteForward", "deleteWordForward", "deleteToEndOfLine"},
	}
	macShortcuts = map[string]string{"KeyA": "selectAll", "KeyC": "copy", "KeyX": "cut", "KeyV": "paste", "KeyZ": "undo"}
)

func macCommand(event Event) string {
	held := event.Keys &^ shift
	edit, moves := macMoves[event.Key]
	if !moves {
		edit = macDeletes[event.Key]
	}
	name := ""
	switch held {
	case 0:
		name = edit.plain
	case alt:
		name = edit.word
	case meta:
		name = edit.line
		if name == "" {
			name = macShortcuts[event.Code]
		}
	}
	if event.Keys&shift == 0 || name == "" {
		return name
	}
	switch {
	case moves:
		return name + "AndModifySelection"
	case name == "undo":
		return "redo"
	}
	return name
}
