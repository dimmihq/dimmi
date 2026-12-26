/*
|--------------------------------------------------------------------------
| Gemini Live Voice
|--------------------------------------------------------------------------
|
| A call is one BidiGenerateContent socket. The first message sets the
| call up and Google answers it before any sound may be sent.
|
| Google bills everything said so far again on every turn. The voice
| needs none of it, since the agent keeps the conversation, so the
| session forgets all but the last few seconds. Left alone, a call of a
| few minutes costs about three times as much.
|
*/

package gemini

import (
	"cmp"
	"context"
	"encoding/base64"
	"errors"
	"fmt"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/voice/wire"
)

/*
DefaultAddress is Google's public Live API.
*/
const DefaultAddress = "wss://generativelanguage.googleapis.com/ws/" +
	"google.ai.generativelanguage.v1beta.GenerativeService.BidiGenerateContent"

/*
DefaultModel is the model of a driver configured without one.
*/
const DefaultModel = "gemini-live-1"

/*
sayMark opens words the voice must read out though nobody asked.
*/
const sayMark = "SAY: "

/*
sayRule tells the voice about them.
*/
const sayRule = "\nA message that starts with SAY: is not from the customer. Read out what follows it in the " +
	"language the customer speaks, add nothing, and do not call a tool for it."

/*
holdRule has the voice fill the wait for a reply. Google takes nothing
more to say while a tool call is open, so it speaks before the call.
*/
const holdRule = "\nBefore you call the tool for a question that needs looking up, say in two to five words that you " +
	"are checking, as yourself, such as \"Let me check.\""

/*
The session is cut back to keepTokens once it holds trimTokens, both on
top of the instructions, which Google keeps and counts. A token is about
tokenBytes of them.
*/
const (
	trimTokens = 1200
	keepTokens = 400
	tokenBytes = 4
)

/*
errNotReady means Google answered the setup with something else.
*/
var errNotReady = errors.New("gemini did not accept the call")

/*
Options configure the driver. Address is Google's own when empty, and
Model the default one.
*/
type Options struct {
	Address string
	Model   string
	APIKey  string
	HTTP    *httpclient.Client
}

/*
Driver opens calls with Gemini Live.
*/
type Driver struct {
	opts Options
}

/*
New returns the driver.
*/
func New(opts Options) *Driver {
	opts.Address, opts.Model = cmp.Or(opts.Address, DefaultAddress), cmp.Or(opts.Model, DefaultModel)
	return &Driver{opts: opts}
}

/*
Provider names Google and the model.
*/
func (d *Driver) Provider() (string, string) {
	return "gemini", d.opts.Model
}

/*
Prices are Google's list prices of Gemini Live 1, which discount nothing
for a session's earlier turns.
*/
func (d *Driver) Prices() contracts.VoicePrices {
	return contracts.VoicePrices{
		TextInput: 0.75, AudioInput: 3, CachedTextInput: 0.75, CachedAudioInput: 3, TextOutput: 4.5, AudioOutput: 12,
	}
}

/*
voiceOf is the voice closest to a style.
*/
func voiceOf(style contracts.VoiceStyle) string {
	switch style {
	case contracts.VoiceStyleBright:
		return "Puck"
	case contracts.VoiceStyleCalm:
		return "Aoede"
	case contracts.VoiceStyleDeep:
		return "Charon"
	case contracts.VoiceStyleWarm:
	}
	return "Kore"
}

/*
session is one open call.
*/
type session struct {
	conn *wire.Conn
}

/*
Open starts a call and waits until Google accepted its setup.
*/
func (d *Driver) Open(ctx context.Context, req contracts.VoiceRequest) (contracts.VoiceSession, error) {
	s, err := d.start(ctx, setup(d.opts.Model, req))
	if err != nil {
		return nil, err
	}
	return s, nil
}

/*
start opens a socket and sets it up.
*/
func (d *Driver) start(ctx context.Context, setup map[string]any) (*session, error) {
	conn, err := wire.Dial(ctx, d.opts.Address, fhttp.Header{"X-Goog-Api-Key": {d.opts.APIKey}}, d.opts.HTTP)
	if err != nil {
		return nil, err
	}
	s := &session{conn: conn}
	if err := s.setUp(ctx, setup); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return s, nil
}

/*
setUp sends the call's setup and reads the answer.
*/
func (s *session) setUp(ctx context.Context, setup map[string]any) error {
	if err := s.conn.Send(ctx, map[string]any{"setup": setup}); err != nil {
		return err
	}
	var m message
	if err := s.conn.Read(ctx, &m); err != nil {
		return fmt.Errorf("set up gemini call: %w", err)
	}
	if m.SetupComplete == nil {
		return errNotReady
	}
	return nil
}

/*
setup is the first message of a call.
*/
func setup(model string, req contracts.VoiceRequest) map[string]any {
	voice := map[string]any{"voiceName": voiceOf(req.Style)}
	instructions := req.Instructions + holdRule + sayRule
	kept := len(instructions) / tokenBytes
	return map[string]any{
		"model": "models/" + model,
		"generationConfig": map[string]any{
			"responseModalities": []string{"AUDIO"},
			"speechConfig":       map[string]any{"voiceConfig": map[string]any{"prebuiltVoiceConfig": voice}},
		},
		"systemInstruction":        map[string]any{"parts": []any{map[string]any{"text": instructions}}},
		"inputAudioTranscription":  transcribing(req.Expect.Languages),
		"outputAudioTranscription": map[string]any{},
		"contextWindowCompression": map[string]any{
			"triggerTokens": kept + trimTokens, "slidingWindow": map[string]any{"targetTokens": kept + keepTokens},
		},
		"tools": []any{map[string]any{"functionDeclarations": []any{map[string]any{
			"name": wire.AskTool, "description": wire.AskDescription, "parameters": wire.AskSchema(),
		}}}},
	}
}

/*
transcribing is how to write down what is heard.
*/
func transcribing(languages []string) map[string]any {
	if len(languages) == 0 {
		return map[string]any{}
	}
	return map[string]any{"languageCodes": languages}
}

/*
Hear passes the caller's sound on.
*/
func (s *session) Hear(ctx context.Context, pcm []byte) error {
	return s.conn.Send(ctx, map[string]any{"realtimeInput": map[string]any{"audio": map[string]any{
		"data":     base64.StdEncoding.EncodeToString(pcm),
		"mimeType": fmt.Sprintf("audio/pcm;rate=%d", contracts.VoiceSampleRate),
	}}})
}

/*
Reply answers the tool call the question came as. Google drops the call
when the answer repeats the tool's name.
*/
func (s *session) Reply(ctx context.Context, askID, text string) error {
	text = cmp.Or(text, wire.NothingToSay)
	return s.conn.Send(ctx, map[string]any{"toolResponse": map[string]any{"functionResponses": []any{
		map[string]any{"id": askID, "response": map[string]any{"result": text}},
	}}})
}

/*
Say sends the words marked to be read out.
*/
func (s *session) Say(ctx context.Context, text string) error {
	return s.conn.Send(ctx, map[string]any{"realtimeInput": map[string]any{"text": sayMark + text}})
}

/*
Next waits for the next event.
*/
func (s *session) Next(ctx context.Context) (contracts.VoiceEvent, error) {
	return s.conn.Next(func() ([]contracts.VoiceEvent, error) {
		var m message
		if err := s.conn.Read(ctx, &m); err != nil {
			return nil, err
		}
		return m.events(), nil
	})
}

/*
Close ends the call.
*/
func (s *session) Close() error {
	return s.conn.Close()
}
