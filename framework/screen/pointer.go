/*
|--------------------------------------------------------------------------
| The Mouse Of The Virtual Screen
|--------------------------------------------------------------------------
|
| Chrome's own way to move the mouse leaves no trace on a screen, and a
| card dragged with it does not follow the pointer. So this asks
| the screen itself: a handful of messages of the X protocol, sent over
| the display's socket, move the one real pointer and press its button.
|
*/

package screen

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dimmihq/dimmi/framework/clock"
)

/*
What the X protocol calls the things the pointer sends.
*/
const (
	opQueryExtension = 98
	fakeInput        = 2
	eventPress       = 4
	eventRelease     = 5
	eventMotion      = 6
	leftButton       = 1
	replySize        = 32
	fakeInputUnits   = 9
	setupHeader      = 8
	socketDir        = "/tmp/.X11-unix/X"
)

/*
How the pointer travels: a new place this often, and for how long going
by the distance, in CSS pixels.
*/
const (
	travelStep  = 8 * time.Millisecond
	travelLeast = 250 * time.Millisecond
	travelMost  = 1300 * time.Millisecond
	travelPer   = 1100 * time.Microsecond
)

/*
ErrDisplay means the virtual screen does not take a pointer.
*/
var ErrDisplay = errors.New("screen: the virtual screen is not usable")

/*
Trace is where the pointer was at a moment, in CSS pixels.
*/
type Trace struct {
	At time.Time `json:"at"`
	X  float64   `json:"x"`
	Y  float64   `json:"y"`
}

/*
Pointer is the mouse of one virtual screen.
*/
type Pointer struct {
	conn   net.Conn
	clock  clock.Clock
	opcode byte
	scale  float64

	mu    sync.Mutex
	x, y  float64
	trace []Trace
}

/*
openPointer connects to a display such as ":7" and puts the pointer at a
point. Scale is how many screen pixels make a CSS pixel.
*/
func openPointer(ctx context.Context, c clock.Clock, display string, scale float64) (*Pointer, error) {
	var d net.Dialer

	conn, err := d.DialContext(ctx, "unix", socketDir+strings.TrimPrefix(display, ":"))
	if err != nil {
		return nil, fmt.Errorf("reach the screen: %w", err)
	}

	p := &Pointer{conn: conn, clock: c, scale: scale}
	if err := p.greet(); err != nil {
		_ = conn.Close()

		return nil, err
	}

	return p, nil
}

/*
greet says hello to the display and finds the extension that takes input.
*/
func (p *Pointer) greet() error {
	hello := make([]byte, 12)
	hello[0] = 'l'
	binary.LittleEndian.PutUint16(hello[2:], 11)

	if _, err := p.conn.Write(hello); err != nil {
		return fmt.Errorf("greet the screen: %w", err)
	}

	head := make([]byte, setupHeader)
	if _, err := io.ReadFull(p.conn, head); err != nil {
		return fmt.Errorf("greet the screen: %w", err)
	}

	rest := make([]byte, int(binary.LittleEndian.Uint16(head[6:]))*4)
	if _, err := io.ReadFull(p.conn, rest); err != nil {
		return fmt.Errorf("greet the screen: %w", err)
	}

	if head[0] != 1 {
		return fmt.Errorf("%w: it refused the connection", ErrDisplay)
	}

	const name = "XTEST"

	ask := make([]byte, 16)
	ask[0] = opQueryExtension
	binary.LittleEndian.PutUint16(ask[2:], 4)
	binary.LittleEndian.PutUint16(ask[4:], uint16(len(name)))
	copy(ask[8:], name)

	if _, err := p.conn.Write(ask); err != nil {
		return fmt.Errorf("ask the screen: %w", err)
	}

	reply := make([]byte, replySize)
	if _, err := io.ReadFull(p.conn, reply); err != nil {
		return fmt.Errorf("ask the screen: %w", err)
	}

	if reply[0] != 1 || reply[8] != 1 {
		return fmt.Errorf("%w: it has no %s", ErrDisplay, name)
	}

	p.opcode = reply[9]

	return nil
}

/*
fake sends one made-up input event.
*/
func (p *Pointer) fake(kind, detail byte, x, y int) error {
	msg := make([]byte, fakeInputUnits*4)
	msg[0], msg[1] = p.opcode, fakeInput
	binary.LittleEndian.PutUint16(msg[2:], fakeInputUnits)
	msg[4], msg[5] = kind, detail
	binary.LittleEndian.PutUint16(msg[24:], place(x))
	binary.LittleEndian.PutUint16(msg[26:], place(y))

	if _, err := p.conn.Write(msg); err != nil {
		return fmt.Errorf("move the pointer: %w", err)
	}

	return nil
}

/*
place is a coordinate as the protocol writes it, kept on the screen.
*/
func place(v int) uint16 {
	return uint16(min(max(v, 0), math.MaxInt16))
}

/*
Put sets the pointer on a point and remembers when.
*/
func (p *Pointer) Put(x, y float64) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.x, p.y = x, y
	p.trace = append(p.trace, Trace{At: p.clock.Now(), X: x, Y: y})

	return p.fake(eventMotion, 0, int(math.Round(x*p.scale)), int(math.Round(y*p.scale)))
}

/*
Move takes the pointer to a point as a hand would: slow at first, fast
in the middle, slow at the end.
*/
func (p *Pointer) Move(ctx context.Context, x, y float64) error {
	fromX, fromY := p.x, p.y

	distance := math.Hypot(x-fromX, y-fromY)
	if distance < 3 {
		return nil
	}

	lasts := min(max(time.Duration(distance)*travelPer+travelLeast, travelLeast), travelMost)
	started := p.clock.Now()

	for {
		k := min(float64(p.clock.Now().Sub(started))/float64(lasts), 1)
		e := eased(k)

		if err := p.Put(fromX+(x-fromX)*e, fromY+(y-fromY)*e); err != nil {
			return err
		}

		if k >= 1 {
			return nil
		}

		select {
		case <-ctx.Done():
			return fmt.Errorf("move the pointer: %w", ctx.Err())
		case <-p.clock.After(travelStep):
		}
	}
}

/*
eased slows a movement down at both ends.
*/
func eased(k float64) float64 {
	if k < 0.5 {
		return 4 * k * k * k
	}

	left := 2 - 2*k

	return 1 - left*left*left/2
}

/*
Press holds the left button down.
*/
func (p *Pointer) Press(context.Context) error {
	return p.fake(eventPress, leftButton, 0, 0)
}

/*
Release lets it go.
*/
func (p *Pointer) Release(context.Context) error {
	return p.fake(eventRelease, leftButton, 0, 0)
}

/*
Traces are the places the pointer was at so far.
*/
func (p *Pointer) Traces() []Trace {
	p.mu.Lock()
	defer p.mu.Unlock()

	return append([]Trace(nil), p.trace...)
}

/*
close leaves the screen.
*/
func (p *Pointer) close() { _ = p.conn.Close() }

/*
displayName is the name of a display by its number.
*/
func displayName(n int) string { return ":" + strconv.Itoa(n) }
