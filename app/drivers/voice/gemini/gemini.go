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
	"net/http"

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
The model and voice of a call that names none.
*/
const (
	DefaultModel = "gemini-live-1"
	DefaultVoice = "Kore"
)

/*
The session is cut back to keepTokens once it holds trimTokens.
*/
const (
	trimTokens = 1200
	keepTokens = 400
)

/*
errNotReady means Google answered the setup with something else.
*/
var errNotReady = errors.New("gemini did not accept the call")

/*
Options configure the driver. Address is Google's own when empty.
*/
type Options struct {
	Address string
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
	opts.Address = cmp.Or(opts.Address, DefaultAddress)
	return &Driver{opts: opts}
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
	conn, err := wire.Dial(ctx, d.opts.Address, http.Header{"X-Goog-Api-Key": {d.opts.APIKey}}, d.opts.HTTP)
	if err != nil {
		return nil, err
	}
	s := &session{conn: conn}
	if err := s.setUp(ctx, req); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return s, nil
}

/*
setUp sends the call's setup and reads the answer.
*/
func (s *session) setUp(ctx context.Context, req contracts.VoiceRequest) error {
	if err := s.conn.Send(ctx, map[string]any{"setup": setup(req)}); err != nil {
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
func setup(req contracts.VoiceRequest) map[string]any {
	voice := map[string]any{"voiceName": cmp.Or(req.Voice, DefaultVoice)}
	return map[string]any{
		"model": "models/" + cmp.Or(req.Model, DefaultModel),
		"generationConfig": map[string]any{
			"responseModalities": []string{"AUDIO"},
			"speechConfig":       map[string]any{"voiceConfig": map[string]any{"prebuiltVoiceConfig": voice}},
		},
		"systemInstruction":        map[string]any{"parts": []any{map[string]any{"text": req.Instructions}}},
		"inputAudioTranscription":  map[string]any{},
		"outputAudioTranscription": map[string]any{},
		"contextWindowCompression": map[string]any{
			"triggerTokens": trimTokens, "slidingWindow": map[string]any{"targetTokens": keepTokens},
		},
		"tools": []any{map[string]any{"functionDeclarations": []any{map[string]any{
			"name": wire.AskTool, "description": wire.AskDescription, "parameters": wire.AskSchema(),
		}}}},
	}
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
	return s.conn.Send(ctx, map[string]any{"toolResponse": map[string]any{"functionResponses": []any{
		map[string]any{"id": askID, "response": map[string]any{"result": text}},
	}}})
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
