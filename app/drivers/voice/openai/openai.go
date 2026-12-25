/*
|--------------------------------------------------------------------------
| OpenAI Realtime Voice
|--------------------------------------------------------------------------
|
| A call is one Realtime socket. OpenAI greets it, the driver sends the
| call's settings, and sound flows once they are accepted.
|
| OpenAI refuses to start speaking while it already is, so a reply that
| arrives during the voice's own "let me check" waits until that is
| over.
|
*/

package openai

import (
	"cmp"
	"context"
	"encoding/base64"
	"net/url"
	"strings"
	"sync"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/voice/wire"
)

/*
DefaultAddress is OpenAI's public Realtime API.
*/
const DefaultAddress = "wss://api.openai.com/v1/realtime"

/*
The model of a driver configured without one, and the model that writes
down what the caller says.
*/
const (
	DefaultModel    = "gpt-realtime-2.1-mini"
	transcribeModel = "gpt-4o-mini-transcribe"
)

/*
Options configure the driver. Address is OpenAI's own when empty, and
Model the default one.
*/
type Options struct {
	Address string
	Model   string
	APIKey  string
	HTTP    *httpclient.Client
}

/*
Driver opens calls with the Realtime API.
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
Provider names OpenAI and the model.
*/
func (d *Driver) Provider() (string, string) {
	return "openai", d.opts.Model
}

/*
Prices are OpenAI's list prices of the mini realtime model.
*/
func (d *Driver) Prices() contracts.VoicePrices {
	return contracts.VoicePrices{
		TextInput: 0.6, AudioInput: 10, CachedTextInput: 0.06, CachedAudioInput: 0.3, TextOutput: 2.4, AudioOutput: 20,
	}
}

/*
voiceOf is the voice closest to a style.
*/
func voiceOf(style contracts.VoiceStyle) string {
	switch style {
	case contracts.VoiceStyleBright:
		return "coral"
	case contracts.VoiceStyleCalm:
		return "sage"
	case contracts.VoiceStyleDeep:
		return "cedar"
	case contracts.VoiceStyleWarm:
	}
	return "marin"
}

/*
session is one open call. Speaking says OpenAI is producing a turn, waiting
that a reply is ready to be spoken after it, and words are what to read
out then, though the caller asked nothing.
*/
type session struct {
	conn *wire.Conn

	mu       sync.Mutex
	speaking bool
	waiting  bool
	words    string
}

/*
Open starts a call and waits until OpenAI accepted its settings.
*/
func (d *Driver) Open(ctx context.Context, req contracts.VoiceRequest) (contracts.VoiceSession, error) {
	s, err := d.start(ctx, "?model="+url.QueryEscape(d.opts.Model), settings(req))
	if err != nil {
		return nil, err
	}
	return s, nil
}

/*
start opens a socket and sets it up.
*/
func (d *Driver) start(ctx context.Context, query string, settings map[string]any) (*session, error) {
	address := d.opts.Address + query
	conn, err := wire.Dial(ctx, address, fhttp.Header{"Authorization": {"Bearer " + d.opts.APIKey}}, d.opts.HTTP)
	if err != nil {
		return nil, err
	}
	s := &session{conn: conn}
	if err := s.setUp(ctx, settings); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return s, nil
}

/*
setUp sends the call's settings and waits for them to be accepted.
*/
func (s *session) setUp(ctx context.Context, settings map[string]any) error {
	if err := s.conn.Send(ctx, map[string]any{"type": "session.update", "session": settings}); err != nil {
		return err
	}
	for {
		var m message
		if err := s.conn.Read(ctx, &m); err != nil {
			return err
		}
		if err := m.failure(); err != nil {
			return err
		}
		if m.Type == "session.updated" {
			return nil
		}
	}
}

/*
settings describe the call.
*/
func settings(req contracts.VoiceRequest) map[string]any {
	format := map[string]any{"type": "audio/pcm", "rate": contracts.VoiceSampleRate}
	return map[string]any{
		"type":         "realtime",
		"instructions": req.Instructions,
		"tools": []any{map[string]any{
			"type": "function", "name": wire.AskTool, "description": wire.AskDescription,
			"parameters": wire.AskSchema(),
		}},
		"audio": map[string]any{
			"input":  map[string]any{"format": format, "transcription": map[string]any{"model": transcribeModel}},
			"output": map[string]any{"format": format, "voice": voiceOf(req.Style)},
		},
	}
}

/*
Hear passes the caller's sound on.
*/
func (s *session) Hear(ctx context.Context, pcm []byte) error {
	return s.conn.Send(ctx, map[string]any{
		"type": "input_audio_buffer.append", "audio": base64.StdEncoding.EncodeToString(pcm),
	})
}

/*
Reply answers the tool call the question came as, and has the voice
speak now or as soon as it is silent.
*/
func (s *session) Reply(ctx context.Context, askID, text string) error {
	item := map[string]any{"type": "function_call_output", "call_id": askID, "output": text}
	if err := s.conn.Send(ctx, map[string]any{"type": "conversation.item.create", "item": item}); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.speaking {
		s.waiting = true
		return nil
	}
	return s.speak(ctx)
}

/*
speak has the voice take its turn. The caller holds the lock.
*/
func (s *session) speak(ctx context.Context) error {
	next := map[string]any{"type": "response.create"}
	if s.words != "" {
		next["response"] = map[string]any{
			"instructions": "Say this to the customer in the language they speak, and add nothing: " + s.words,
			"tool_choice":  "none",
		}
	}
	s.speaking, s.waiting, s.words = true, false, ""
	return s.conn.Send(ctx, next)
}

/*
Say reads the words out, now or as soon as the voice is silent.
*/
func (s *session) Say(ctx context.Context, text string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.words = strings.TrimSpace(s.words + " " + text)
	if s.speaking {
		s.waiting = true
		return nil
	}
	return s.speak(ctx)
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
		if err := m.failure(); err != nil {
			return nil, err
		}
		if err := s.follow(ctx, m.Type); err != nil {
			return nil, err
		}
		return m.events(), nil
	})
}

/*
follow keeps track of whether the voice is speaking, and lets a waiting
reply go once it stopped.
*/
func (s *session) follow(ctx context.Context, kind string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch kind {
	case "response.created":
		s.speaking = true
	case "response.done":
		s.speaking = false
		if s.waiting {
			return s.speak(ctx)
		}
	}
	return nil
}

/*
Close ends the call.
*/
func (s *session) Close() error {
	return s.conn.Close()
}
