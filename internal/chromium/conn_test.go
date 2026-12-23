package chromium

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"testing"
	"time"
)

// fake is the browser's side of a connection, played by a test.
type fake struct {
	t   *testing.T
	in  *bufio.Reader
	out *io.PipeWriter
}

func connect(t *testing.T) (*conn, *fake) {
	t.Helper()
	theirIn, ourOut := io.Pipe()
	ourIn, theirOut := io.Pipe()
	t.Cleanup(func() { _ = theirOut.Close(); _ = theirIn.Close() })
	return newConn(ourIn, ourOut), &fake{t, bufio.NewReader(theirIn), theirOut}
}

func (f *fake) hears() message {
	f.t.Helper()
	data, err := f.in.ReadBytes(0)
	if err != nil {
		f.t.Error(err)
		return message{}
	}
	var m message
	if err := json.Unmarshal(data[:len(data)-1], &m); err != nil {
		f.t.Error(err)
	}
	return m
}

func (f *fake) says(text string) {
	f.t.Helper()
	if _, err := f.out.Write(append([]byte(text), 0)); err != nil {
		f.t.Error(err)
	}
}

func soon(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func TestAnswersReachTheirOwnCallsInAnyOrder(t *testing.T) {
	c, browser := connect(t)
	type result struct{ Name string }
	got := make(chan string, 2)
	for _, method := range []string{"first", "second"} {
		go func() {
			var r result
			if err := c.call(soon(t), "", method, nil, &r); err != nil {
				t.Error(err)
			}
			got <- method + "=" + r.Name
		}()
	}
	one, two := browser.hears(), browser.hears()
	for _, m := range []message{two, one} {
		answer, _ := json.Marshal(message{ID: m.ID, Result: json.RawMessage(`{"name":"` + m.Method + `"}`)})
		browser.says(string(answer))
	}
	for range 2 {
		if pair := <-got; pair != "first=first" && pair != "second=second" {
			t.Errorf("an answer reached the wrong call: %s", pair)
		}
	}
}

func TestARefusalSaysWhichCommandAndWhy(t *testing.T) {
	c, browser := connect(t)
	go func() {
		browser.hears()
		browser.says(`{"id":1,"error":{"code":-32601,"message":"no such command"}}`)
	}()
	err := c.call(soon(t), "", "Made.up", nil, nil)
	var refusal *Error
	if !errors.As(err, &refusal) || refusal.Error() != "Made.up: no such command" {
		t.Errorf("got %v", err)
	}
}

func TestACallEndsWhenTheBrowserGoes(t *testing.T) {
	c, browser := connect(t)
	go func() {
		browser.hears()
		_ = browser.out.Close()
	}()
	if err := c.call(soon(t), "", "Page.navigate", nil, nil); !errors.Is(err, ErrClosed) {
		t.Errorf("got %v, want ErrClosed", err)
	}
}

func TestACallEndsWithItsContextAndIsForgotten(t *testing.T) {
	c, browser := connect(t)
	ctx, cancel := context.WithCancel(t.Context())
	go func() {
		browser.hears()
		cancel()
	}()
	if err := c.call(ctx, "", "Page.navigate", nil, nil); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v, want context.Canceled", err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.waiting) != 0 {
		t.Errorf("%d calls are still waited for", len(c.waiting))
	}
}

func TestEventsReachTheirOwnSessionInOrder(t *testing.T) {
	c, browser := connect(t)
	got := make(chan string, 4)
	c.on("a", "Page.event", func(params json.RawMessage) { got <- string(params) })
	browser.says(`{"sessionId":"b","method":"Page.event","params":0}`)
	browser.says(`{"sessionId":"a","method":"Page.event","params":1}`)
	browser.says(`not JSON`)
	browser.says(`{"sessionId":"a","method":"Page.event","params":2}`)
	for _, want := range []string{"1", "2"} {
		if params := <-got; params != want {
			t.Errorf("got event %s, want %s", params, want)
		}
	}
}
