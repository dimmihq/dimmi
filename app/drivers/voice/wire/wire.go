/*
|--------------------------------------------------------------------------
| Voice Wire
|--------------------------------------------------------------------------
|
| Every realtime voice is a WebSocket carrying JSON both ways, with
| sound as base64 inside it. A provider's one message can hold several
| events, so what a message yields waits in a queue until it is asked
| for.
|
| The voice is given a single tool, and everything the caller says goes
| through it to the agent. The caller talks to one agent, so the tool is
| described as the voice's own answer: a voice told of another agent
| tells the caller about it.
|
*/

package wire

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/websocket"

	"github.com/dimmihq/dimmi/app/contracts"
)

/*
AskTool is the tool a voice asks the agent through, AskArgument what the
caller said, HearingArgument how well it was heard and LanguageArgument
the language it was in.
*/
const (
	AskTool          = "find_answer"
	AskArgument      = "customer_said"
	HearingArgument  = "heard"
	LanguageArgument = "language"
)

/*
AskDescription tells the voice when to use the tool. How to fill it in is
in resources/prompts/tasks/calls/voice.md.
*/
const AskDescription = "Get your answer to what the customer just said. Call this every time they speak, small talk, " +
	"thanks and goodbyes included. What it returns is what you say to them."

/*
NothingToSay answers a question that needs no words.
*/
const NothingToSay = "(Say nothing. Wait for the customer to speak.)"

/*
maxMessage caps one incoming message, in bytes.
*/
const maxMessage = 4 << 20

/*
normalClose is the close code of a call that ended as it should.
*/
const normalClose = 1000

/*
AskSchema describes the tool's arguments.
*/
func AskSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			AskArgument: map[string]any{
				"type": "string",
				"description": "The customer's exact words, in their language. Letters and digits of a code are " +
					"joined up. Empty when nobody spoke to you.",
			},
			HearingArgument: map[string]any{
				"type": "string",
				"enum": []string{
					string(contracts.VoiceHearingClear), string(contracts.VoiceHearingUnclear),
					string(contracts.VoiceHearingNothing),
				},
				"description": "clear when you can tell what they want, unclear when they spoke but you can't tell " +
					"what they said, nothing when nobody spoke to you.",
			},
			LanguageArgument: map[string]any{
				"type": "string",
				"description": "The language the customer speaks, as an ISO 639-1 code such as en or fr. " +
					"Keep the last one when you can't tell.",
			},
		},
		"required": []string{AskArgument, HearingArgument, LanguageArgument},
	}
}

/*
Asked is the event of a call of the tool.
*/
func Asked(id string, args map[string]any) contracts.VoiceEvent {
	said, _ := args[AskArgument].(string)
	heard, _ := args[HearingArgument].(string)
	return contracts.VoiceEvent{
		Kind: contracts.VoiceEventAsked, AskID: id, Text: said, Hearing: contracts.VoiceHearing(heard),
	}
}

/*
Conn is a provider's socket and the events read but not yet handed on.
*/
type Conn struct {
	ws     *websocket.Conn
	queued []contracts.VoiceEvent
}

/*
Dial opens the socket at the address with the handshake header.
*/
func Dial(ctx context.Context, address string, header fhttp.Header, client *httpclient.Client) (*Conn, error) {
	ws, err := websocket.Dial(ctx, address, websocket.Options{HTTP: client, Header: header, ReadLimit: maxMessage})
	if err != nil {
		return nil, fmt.Errorf("open voice: %w", err)
	}
	return &Conn{ws: ws}, nil
}

/*
Send writes one message as JSON.
*/
func (c *Conn) Send(ctx context.Context, message any) error {
	raw, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("encode voice message: %w", err)
	}
	if err := c.ws.Write(ctx, websocket.Text, raw); err != nil {
		return fmt.Errorf("send to voice: %w", err)
	}
	return nil
}

/*
Read decodes the next message into v. It returns io.EOF once the
provider ended the call normally.
*/
func (c *Conn) Read(ctx context.Context, v any) error {
	_, raw, err := c.ws.Read(ctx)
	if closed, ok := errors.AsType[*websocket.CloseError](err); ok && closed.Code == normalClose {
		return io.EOF
	}
	if err != nil {
		return fmt.Errorf("read from voice: %w", err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("decode voice message: %w", err)
	}
	return nil
}

/*
Next hands on the oldest queued event, calling more for the events of
another message while there is none.
*/
func (c *Conn) Next(more func() ([]contracts.VoiceEvent, error)) (contracts.VoiceEvent, error) {
	for len(c.queued) == 0 {
		events, err := more()
		if err != nil {
			return contracts.VoiceEvent{}, err
		}
		c.queued = events
	}
	next := c.queued[0]
	c.queued = c.queued[1:]
	return next, nil
}

/*
Close ends the call.
*/
func (c *Conn) Close() error {
	if err := c.ws.Close(); err != nil {
		return fmt.Errorf("close voice: %w", err)
	}
	return nil
}

/*
Sound decodes sound sent as base64, nothing when it is malformed.
*/
func Sound(encoded string) []byte {
	pcm, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil
	}
	return pcm
}
