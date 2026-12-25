/*
|--------------------------------------------------------------------------
| DevTools Connection
|--------------------------------------------------------------------------
|
| Chrome speaks JSON over one WebSocket: commands carry an id and are
| answered under it, events arrive on their own, and both name the page
| they belong to. One goroutine reads; an answer goes to the call that
| waits for it and an event to the handler. A handler never waits for an
| answer, since the goroutine it runs on is the one that would read it.
|
*/

package browser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"github.com/dimmihq/dimmi/framework/websocket"
)

/*
ErrClosed means the browser went away while something waited on it.
*/
var ErrClosed = errors.New("browser: the connection to the browser closed")

/*
maxMessage is the largest message read from Chrome: a picture of a tall
page at twice its size, in base64.
*/
const maxMessage = 96 << 20

/*
params are a command's parameters.
*/
type params map[string]any

/*
message is any frame Chrome sends: an answer when ID is set, else an
event.
*/
type message struct {
	ID      int64           `json:"id"`
	Session string          `json:"sessionId"` //nolint:tagliatelle // Chrome's own field name.
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
	Result  json.RawMessage `json:"result"`
	Error   *struct {
		Message string `json:"message"`
	} `json:"error"`
}

/*
conn is the connection to one Chrome.
*/
type conn struct {
	ws      *websocket.Conn
	onEvent func(message)
	posts   chan command
	stop    context.CancelFunc
	done    chan struct{}

	writing sync.Mutex
	mu      sync.Mutex
	next    int64
	waiting map[int64]chan message
}

/*
newConn starts reading a connection, handing every event to the
handler.
*/
func newConn(ctx context.Context, ws *websocket.Conn, onEvent func(message)) *conn {
	ctx, stop := context.WithCancel(context.WithoutCancel(ctx))
	c := &conn{
		ws: ws, onEvent: onEvent, stop: stop, posts: make(chan command, maxPosts),
		done: make(chan struct{}), waiting: map[int64]chan message{},
	}
	go c.read(ctx)
	go c.deliver(ctx)

	return c
}

/*
read hands each frame on until the connection ends.
*/
func (c *conn) read(ctx context.Context) {
	defer close(c.done)

	for {
		_, data, err := c.ws.Read(ctx)
		if err != nil {
			return
		}

		var m message
		if json.Unmarshal(data, &m) != nil {
			continue
		}

		if m.ID == 0 {
			c.onEvent(m)
			continue
		}

		c.mu.Lock()
		waiter := c.waiting[m.ID]
		delete(c.waiting, m.ID)
		c.mu.Unlock()

		if waiter != nil {
			waiter <- m
		}
	}
}

/*
maxPosts is how many commands may wait to be sent without an answer.
*/
const maxPosts = 1024

/*
post queues a command nobody waits for.
*/
func (c *conn) post(cmd command) {
	select {
	case c.posts <- cmd:
	case <-c.done:
	}
}

/*
deliver sends the queued commands until the connection ends.
*/
func (c *conn) deliver(ctx context.Context) {
	for {
		select {
		case cmd := <-c.posts:
			_, _ = c.send(ctx, cmd, nil)
		case <-ctx.Done():
			return
		}
	}
}

/*
command is one command: the page it is for, empty for the browser
itself, its method and its parameters.
*/
type command struct {
	session string
	method  string
	params  params
}

/*
send writes a command. The answer arrives on the channel when one is
given; without one it is dropped.
*/
func (c *conn) send(ctx context.Context, cmd command, answer chan message) (int64, error) {
	c.mu.Lock()
	c.next++
	id := c.next

	if answer != nil {
		c.waiting[id] = answer
	}
	c.mu.Unlock()

	frame := params{"id": id, "method": cmd.method}
	if cmd.session != "" {
		frame["sessionId"] = cmd.session
	}

	if cmd.params != nil {
		frame["params"] = cmd.params
	}

	data, err := json.Marshal(frame)
	if err != nil {
		return id, fmt.Errorf("encode %s: %w", cmd.method, err)
	}

	c.writing.Lock()
	defer c.writing.Unlock()

	if err := c.ws.Write(ctx, websocket.Text, data); err != nil {
		return id, fmt.Errorf("send %s: %w", cmd.method, err)
	}

	return id, nil
}

/*
call sends a command and reads its answer into out, when out is given.
*/
func (c *conn) call(ctx context.Context, cmd command, out any) error {
	answer := make(chan message, 1)

	id, err := c.send(ctx, cmd, answer)
	if err != nil {
		return err
	}

	select {
	case m := <-answer:
		if m.Error != nil {
			return fmt.Errorf("%s: %s", cmd.method, m.Error.Message)
		}

		if out == nil {
			return nil
		}

		if err := json.Unmarshal(m.Result, out); err != nil {
			return fmt.Errorf("read %s: %w", cmd.method, err)
		}

		return nil
	case <-c.done:
		return ErrClosed
	case <-ctx.Done():
		c.mu.Lock()
		delete(c.waiting, id)
		c.mu.Unlock()

		return fmt.Errorf("%s: %w", cmd.method, ctx.Err())
	}
}

/*
close ends the connection and waits for its reader.
*/
func (c *conn) close() {
	c.stop()
	_ = c.ws.Close()
	<-c.done
}
