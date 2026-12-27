/*
|--------------------------------------------------------------------------
| Browser Wire
|--------------------------------------------------------------------------
|
| What a browser and a call say to each other. Binary frames are sound in
| both directions, text frames are the small JSON messages here.
|
*/

package voicecalls

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/dimmihq/dimmi/framework/websocket"

	"github.com/dimmihq/dimmi/app/contracts"
)

/*
Protocol is the subprotocol call sockets speak. A browser offers it with
its token beside it.
*/
const Protocol = "dimmi.call.v1"

/*
Path is where call sockets connect.
*/
const Path = "/connection/call"

/*
maxFrame caps one frame from a browser, in bytes: over a second of
sound, or the description of a connection.
*/
const maxFrame = 64 << 10

/*
The messages a browser gets and sends.
*/
const (
	saysState        = "state"
	saysInterrupted  = "interrupted"
	saysConversation = "conversation"
	saysClosing      = "closing"
	saysSignal       = "signal"
	saysHangUp       = "hangup"
)

/*
says is one text message. State and Reason tell the browser how the call
stands, Place and Wait how long the visitor will wait, Voice the recorded
lines that tell them so, Teammate who picked it up and Servers how to
reach them.
*/
type says struct {
	Type         string                `json:"type"`
	State        string                `json:"state,omitempty"`
	Reason       string                `json:"reason,omitempty"`
	Conversation string                `json:"conversation_id,omitempty"`
	Place        int                   `json:"place,omitempty"`
	Wait         *wait                 `json:"wait,omitempty"`
	Voice        string                `json:"voice,omitempty"`
	Teammate     *Person               `json:"teammate,omitempty"`
	Servers      []contracts.IceServer `json:"ice_servers,omitempty"`
	Data         json.RawMessage       `json:"data,omitempty"`
}

/*
Person is someone on a call as the other side sees them.
*/
type Person struct {
	Name string `json:"name"`
}

/*
write sends one message to the browser.
*/
func write(ctx context.Context, conn *websocket.Conn, m says) error {
	raw, err := json.Marshal(m)
	if err != nil {
		return fmt.Errorf("encode call message: %w", err)
	}
	return conn.Write(ctx, websocket.Text, raw)
}

/*
read passes a browser's frames on until it hangs up or is gone, and
reports whether it said goodbye.
*/
func read(ctx context.Context, conn *websocket.Conn, sound func([]byte), signal func(json.RawMessage)) bool {
	for {
		kind, frame, err := conn.Read(ctx)
		if err != nil {
			return false
		}
		if kind == websocket.Binary {
			sound(frame)
			continue
		}
		var m says
		if json.Unmarshal(frame, &m) != nil {
			continue
		}
		switch m.Type {
		case saysHangUp:
			return true
		case saysSignal:
			signal(m.Data)
		}
	}
}
