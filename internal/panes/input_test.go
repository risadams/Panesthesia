package panes

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestEditingKeysOnMacOS(t *testing.T) {
	for _, test := range []struct {
		key, code string
		keys      int
		want      string
	}{
		{"a", "KeyA", 0, ""},
		{"a", "KeyA", meta, "selectAll"},
		{"a", "KeyA", control, ""},
		{"z", "KeyZ", meta, "undo"},
		{"Z", "KeyZ", meta | shift, "redo"},
		{"Backspace", "Backspace", 0, "deleteBackward"},
		{"Backspace", "Backspace", shift, "deleteBackward"},
		{"Backspace", "Backspace", alt, "deleteWordBackward"},
		{"ArrowLeft", "ArrowLeft", 0, "moveLeft"},
		{"ArrowLeft", "ArrowLeft", meta | shift, "moveToLeftEndOfLineAndModifySelection"},
		{"ArrowDown", "ArrowDown", alt, "moveToEndOfParagraph"},
		{"Escape", "Escape", 0, ""},
	} {
		if got := macCommand(Event{Key: test.key, Code: test.code, Keys: test.keys}); got != test.want {
			t.Errorf("%s with %d: got %q, want %q", test.key, test.keys, got, test.want)
		}
	}
}

// typing opens a pane with a field in it, and returns what types in it and what reads it.
func typing(t *testing.T) (ctx context.Context, s *Service, act func(...Event), value func(want string)) {
	t.Helper()
	ctx, s, site := running(t)
	if _, err := s.Open(ctx, site+"/moved"); err != nil {
		t.Fatal(err)
	}
	ready(ctx, t, s, 1, "/moved")
	ask(ctx, t, s, 1, `document.body.insertAdjacentHTML('afterbegin', '<textarea id="field" style="display:block;width:300px;height:100px"></textarea>');
		window.did = []; for (const kind of ['keydown', 'keyup', 'paste', 'copy', 'compositionend'])
			field.addEventListener(kind, e => did.push([kind, e.key ?? e.data ?? e.clipboardData.getData('text/plain'), e.isTrusted].join(' '))); 0`)
	act = func(events ...Event) {
		t.Helper()
		if err := s.Input(ctx, 1, events); err != nil {
			t.Fatal(err)
		}
	}
	value = func(want string) {
		t.Helper()
		patience, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		got := "\x00"
		for got != want {
			if patience.Err() != nil {
				t.Fatalf("the field holds %q, want %q", got, want)
			}
			if err := json.Unmarshal([]byte(ask(ctx, t, s, 1, "field.value")), &got); err != nil {
				t.Fatal(err)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	// A press puts the caret in it, as anyone would.
	act(Event{Kind: "press", X: 60, Y: 60, Button: "left", Held: 1, Clicks: 1}, Event{Kind: "release", X: 60, Y: 60, Button: "left", Clicks: 1})
	return ctx, s, act, value
}

func letter(char string, keys int) []Event {
	key := Event{Kind: "keydown", Key: char, Code: "Key" + string(char[0]&^0x20), KeyCode: int(char[0] &^ 0x20), Keys: keys}
	if keys&^shift == 0 {
		key.Text = char
	}
	up := key
	up.Kind, up.Text = "keyup", ""
	return []Event{key, up}
}

func named(name string, code, keys int, text string) []Event {
	key := Event{Kind: "keydown", Key: name, Code: name, KeyCode: code, Keys: keys, Text: text}
	up := key
	up.Kind, up.Text = "keyup", ""
	return []Event{key, up}
}

// shortcut is the key held for Copy, Paste and the like.
func shortcut() int {
	if runtime.GOOS == "darwin" {
		return meta
	}
	return control
}

func TestTypingReachesThePage(t *testing.T) {
	ctx, s, act, value := typing(t)

	act(slices.Concat(letter("H", shift), letter("i", 0))...)
	value("Hi")
	if got := ask(ctx, t, s, 1, "String(did)"); got != `"keydown H true,keyup H true,keydown i true,keyup i true"` {
		t.Errorf("the page heard %s", got)
	}
	act(slices.Concat(named("Enter", 13, 0, "\r"), letter("x", 0), letter("y", 0), named("Backspace", 8, 0, ""), named("ArrowLeft", 37, 0, ""), letter("a", 0))...)
	value("Hi\nax")

	act(Event{Kind: "compose", Text: "に"}, Event{Kind: "compose", Text: "にほ"})
	value("Hi\naにほx")
	act(Event{Kind: "text", Text: "日本"})
	value("Hi\na日本x")
	act(Event{Kind: "compose", Text: "ご"}, Event{Kind: "compose"})
	value("Hi\na日本x")
	act(Event{Kind: "text", Text: "🙂"})
	value("Hi\na日本🙂x")

	act(slices.Concat(letter("a", shortcut()), letter("z", 0))...)
	value("z")

	act(named("Tab", 9, 0, "")...)
	eventually(ctx, t, "Tab moves on", func() bool { return ask(ctx, t, s, 1, "document.activeElement === field") == "false" })
	if err := s.Input(ctx, 1, []Event{{Kind: "sing"}}); err == nil {
		t.Error("something nobody can do was passed on")
	}
}

func TestPastingIsThePagesOwnEvent(t *testing.T) {
	ctx, s, act, value := typing(t)
	act(append([]Event{{Kind: "paste", Text: "one\n\"two\" 日本 </script>"}}, letter("x", 0)...)...)
	value("one\n\"two\" 日本 </script>x")
	if got := ask(ctx, t, s, 1, "did.filter(d => d.startsWith('paste')).length + ' ' + did.find(d => d.startsWith('paste')).endsWith('true')"); got != `"1 true"` {
		t.Errorf("the page heard %s", got)
	}
}

func TestWhatIsCopiedInAPaneIsHandedOver(t *testing.T) {
	ctx, s, act, value := typing(t)
	copied := make(chan string, 10)
	s.tell.Copied = func(text string) { copied <- text }
	next := func(want string) {
		t.Helper()
		select {
		case got := <-copied:
			if got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		case <-time.After(5 * time.Second):
			t.Errorf("%q was never handed over", want)
		}
	}
	act(letter("c", shortcut())...) // Nothing is selected, so nothing is copied.
	act(slices.Concat(letter("o", 0), letter("k", 0), letter("a", shortcut()), letter("c", shortcut()))...)
	next("ok")
	act(letter("x", shortcut())...)
	next("ok")
	value("")

	// A page may put something else on the clipboard, and can't do it without being asked.
	ask(ctx, t, s, 1, `document.addEventListener('copy', e => { e.preventDefault(); e.clipboardData.setData('text/plain', 'its own') });
		const made = new ClipboardEvent('copy', { bubbles: true, clipboardData: new DataTransfer() }); field.dispatchEvent(made); 0`)
	act(letter("c", shortcut())...)
	next("its own")
	select {
	case got := <-copied:
		t.Errorf("%q was handed over as well", got)
	case <-time.After(200 * time.Millisecond):
	}
	// A button that copies by itself says nothing, and may take its time.
	for _, wait := range []int{0, 700} {
		want := fmt.Sprintf("from a button, after %d", wait)
		ask(ctx, t, s, 1, fmt.Sprintf(`document.body.insertAdjacentHTML('afterbegin', '<button id=copier style="position:fixed;left:0;top:0;width:60px;height:60px">Copy</button>');
			copier.onclick = () => setTimeout(() => navigator.clipboard.writeText(%q), %d); 0`, want, wait))
		act(click(20, 20)...)
		next(want)
		ask(ctx, t, s, 1, "copier.remove()")
	}
	time.Sleep(1600 * time.Millisecond)
	if len(copied) > 0 {
		t.Errorf("%q was handed over as well", <-copied)
	}
	if got := ask(ctx, t, s, 1, "typeof report"); got != `"undefined"` {
		t.Errorf("the page can see how the app is told: %s", got)
	}
}
