package chromium

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
)

// ErrClosed means the browser has gone, or was told to.
var ErrClosed = errors.New("the browser has closed")

// Error is the browser turning a command down.
type Error struct {
	Method  string `json:"-"`
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %s", e.Method, e.Message) }

// message is one thing said in either direction: a command, its answer, or an event.
type message struct {
	ID      int             `json:"id,omitempty"`
	Session string          `json:"sessionId,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *Error          `json:"error,omitempty"`
}

type waiting struct {
	method string
	answer chan message // Holds one, so an answer nobody waits for any more is dropped.
}

type subscription struct{ session, method string }

// conn speaks the DevTools protocol over a pair of pipes. Messages are JSON, each ended by a
// zero byte.
type conn struct {
	writing sync.Mutex // Held while a message goes out, so two never mix.
	out     io.WriteCloser

	mu       sync.Mutex
	last     int
	waiting  map[int]waiting
	handlers map[subscription]func(json.RawMessage)
	closed   chan struct{}
}

func newConn(in io.Reader, out io.WriteCloser) *conn {
	c := &conn{
		out:      out,
		waiting:  map[int]waiting{},
		handlers: map[subscription]func(json.RawMessage){},
		closed:   make(chan struct{}),
	}
	go c.read(in)
	return c
}

// read takes messages until the browser's end of the pipe closes.
func (c *conn) read(in io.Reader) {
	defer close(c.closed)
	// A frame of a large pane is a few hundred kilobytes in one message.
	lines := bufio.NewReaderSize(in, 1<<20)
	for {
		data, err := lines.ReadBytes(0)
		if err != nil {
			return
		}
		var m message
		if json.Unmarshal(data[:len(data)-1], &m) != nil {
			continue
		}
		if m.ID != 0 {
			c.mu.Lock()
			w, found := c.waiting[m.ID]
			delete(c.waiting, m.ID)
			c.mu.Unlock()
			if found {
				if m.Error != nil {
					m.Error.Method = w.method
				}
				w.answer <- m
			}
			continue
		}
		c.mu.Lock()
		handle := c.handlers[subscription{m.Session, m.Method}]
		c.mu.Unlock()
		if handle != nil {
			handle(m.Params)
		}
	}
}

func (c *conn) send(session, method string, params any) (int, chan message, error) {
	m := message{Session: session, Method: method}
	if params != nil {
		data, err := json.Marshal(params)
		if err != nil {
			return 0, nil, fmt.Errorf("%s: %w", method, err)
		}
		m.Params = data
	}
	answer := make(chan message, 1)

	c.writing.Lock()
	defer c.writing.Unlock()
	c.mu.Lock()
	c.last++
	m.ID = c.last
	c.waiting[m.ID] = waiting{method, answer}
	c.mu.Unlock()

	data, err := json.Marshal(m)
	if err == nil {
		_, err = c.out.Write(append(data, 0))
	}
	if err != nil {
		c.forget(m.ID)
		return 0, nil, fmt.Errorf("%s: %w", method, ErrClosed)
	}
	return m.ID, answer, nil
}

func (c *conn) forget(id int) {
	c.mu.Lock()
	delete(c.waiting, id)
	c.mu.Unlock()
}

func (c *conn) call(ctx context.Context, session, method string, params, result any) error {
	id, answer, err := c.send(session, method, params)
	if err != nil {
		return err
	}
	var m message
	select {
	case m = <-answer:
	case <-ctx.Done():
		c.forget(id)
		return fmt.Errorf("%s: %w", method, ctx.Err())
	case <-c.closed:
		// The answer may have been the last thing to arrive.
		select {
		case m = <-answer:
		default:
			return fmt.Errorf("%s: %w", method, ErrClosed)
		}
	}
	if m.Error != nil {
		return m.Error
	}
	if result == nil {
		return nil
	}
	if err := json.Unmarshal(m.Result, result); err != nil {
		return fmt.Errorf("%s: reading the answer: %w", method, err)
	}
	return nil
}

func (c *conn) on(session, method string, handle func(json.RawMessage)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if handle == nil {
		delete(c.handlers, subscription{session, method})
		return
	}
	c.handlers[subscription{session, method}] = handle
}

// drop forgets every handler of a session that has ended.
func (c *conn) drop(session string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for key := range c.handlers {
		if key.session == session {
			delete(c.handlers, key)
		}
	}
}
