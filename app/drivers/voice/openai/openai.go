/*
|--------------------------------------------------------------------------
| OpenAI Realtime Voice
|--------------------------------------------------------------------------
|
| A call is one Realtime socket. OpenAI greets it, the driver sends the
| call's settings, and sound flows once they are accepted.
|
| The voice must call its tool on every turn of the caller, so it can't
| answer by itself, and is then told word for word what to say.
|
| OpenAI refuses to start speaking while it already is, so a reply that
| arrives during the voice's "let me check" waits until that is over.
|
*/

package openai

import (
	"cmp"
	"context"
	"encoding/base64"
	"errors"
	"net/url"
	"sync"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/log"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/voice/wire"
)

/*
DefaultAddress is OpenAI's public Realtime API.
*/
const DefaultAddress = "wss://api.openai.com/v1/realtime"

/*
The model of a driver configured without one, the model that writes down
what the caller says, and the one before it, which OpenAI shuts down on
2027-02-26.
*/
const (
	DefaultModel       = "gpt-realtime-2.1-mini"
	transcribeModel    = "gpt-transcribe"
	oldTranscribeModel = "gpt-4o-mini-transcribe"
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
session is one open call. It holds two things apart: the conversation, in
which OpenAI listens and asks the agent, and the reading of words, which
knows nothing of it. Reader says how to read, language is what the
customer speaks, now the reading going on and next the words after it.
*/
type session struct {
	conn   *wire.Conn
	reader string

	mu       sync.Mutex
	language string
	now      *reading
	next     string
	readings int
}

/*
Open starts a call and waits until OpenAI accepted its settings.
*/
func (d *Driver) Open(ctx context.Context, req contracts.VoiceRequest) (contracts.VoiceSession, error) {
	s, err := d.start(ctx, "?model="+url.QueryEscape(d.opts.Model), req.Expect,
		func(transcription map[string]any) map[string]any { return settings(req, transcription) })
	if err != nil {
		return nil, err
	}
	s.reader = req.Reading
	if len(req.Expect.Languages) > 0 {
		s.language = req.Expect.Languages[0]
	}
	return s, nil
}

/*
transcriptions are the ways to write down what is heard, the best first.
The old model takes one language only, so it gets none when the speaker
may use several.
*/
func transcriptions(expect contracts.VoiceExpectation) []map[string]any {
	best, old := map[string]any{"model": transcribeModel}, map[string]any{"model": oldTranscribeModel}
	if len(expect.Languages) > 0 {
		best["languages"] = expect.Languages
	}
	if len(expect.Names) > 0 {
		best["keywords"] = expect.Names
	}
	if len(expect.Languages) == 1 {
		old["language"] = expect.Languages[0]
	}
	return []map[string]any{best, old}
}

/*
start opens a socket and sets it up. OpenAI refuses the whole session over
a language or a model it does not take, so a refused one is opened again
with the next way to write down: a call matters more than its transcript.
*/
func (d *Driver) start(
	ctx context.Context, query string, expect contracts.VoiceExpectation,
	settings func(transcription map[string]any) map[string]any,
) (*session, error) {
	var refused error
	for _, transcription := range transcriptions(expect) {
		s, err := d.connect(ctx, query, settings(transcription))
		if !errors.Is(err, errVoice) {
			return s, err
		}
		log.From(ctx).WarnContext(ctx, "openai refused a session",
			log.Any("transcription", transcription), log.Err(err))
		refused = err
	}
	return nil, refused
}

/*
connect opens a socket with the settings.
*/
func (d *Driver) connect(ctx context.Context, query string, settings map[string]any) (*session, error) {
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
func settings(req contracts.VoiceRequest, transcription map[string]any) map[string]any {
	format := map[string]any{"type": "audio/pcm", "rate": contracts.VoiceSampleRate}
	return map[string]any{
		"type":         "realtime",
		"instructions": req.Instructions,
		"tool_choice":  "required",
		"tools": []any{map[string]any{
			"type": "function", "name": wire.AskTool, "description": wire.AskDescription,
			"parameters": wire.AskSchema(),
		}},
		"audio": map[string]any{
			"input":  map[string]any{"format": format, "transcription": transcription},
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
say it now or as soon as it is silent.
*/
func (s *session) Reply(ctx context.Context, askID, text string) error {
	item := map[string]any{"type": "function_call_output", "call_id": askID, "output": cmp.Or(text, wire.NothingToSay)}
	if err := s.conn.Send(ctx, map[string]any{"type": "conversation.item.create", "item": item}); err != nil {
		return err
	}
	if text == "" {
		return nil
	}
	return s.Say(ctx, text)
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
		if m.late() {
			return nil, nil
		}
		if err := m.failure(); err != nil {
			return nil, err
		}
		return s.follow(ctx, m)
	})
}

/*
Close ends the call.
*/
func (s *session) Close() error {
	return s.conn.Close()
}
