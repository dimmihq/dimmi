/*
|--------------------------------------------------------------------------
| WebSocket Server
|--------------------------------------------------------------------------
|
| Accept turns a request into a WebSocket the application serves itself.
| A browser cannot set headers on a WebSocket, so a caller proves itself
| with a short-lived token offered as a subprotocol, which stays out of
| the address and of access logs.
|
*/

package websocket

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/coder/websocket"
)

/*
AcceptOptions configure an accepted connection.

Subprotocols are those the application speaks. ReadLimit caps one
incoming message in bytes when positive, and is 32 KiB otherwise. The
origin is not checked: accept a request only once it proved itself with
a token, never with a cookie a browser sends by itself.
*/
type AcceptOptions struct {
	Subprotocols []string
	ReadLimit    int64
}

/*
Accept answers the handshake and returns the connection.
*/
func Accept(w http.ResponseWriter, r *http.Request, opts AcceptOptions) (*Conn, error) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		Subprotocols: opts.Subprotocols, InsecureSkipVerify: true,
	})
	if err != nil {
		return nil, fmt.Errorf("accept websocket: %w", err)
	}

	if opts.ReadLimit > 0 {
		conn.SetReadLimit(opts.ReadLimit)
	}

	return &Conn{conn: conn}, nil
}

/*
Offered returns the subprotocols the request offers, in its order.
*/
func Offered(r *http.Request) []string {
	var out []string

	for _, line := range r.Header.Values("Sec-WebSocket-Protocol") {
		for name := range strings.SplitSeq(line, ",") {
			out = append(out, strings.TrimSpace(name))
		}
	}

	return out
}
