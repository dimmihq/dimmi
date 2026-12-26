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
	"strings"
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
session is one open call. Speaking says OpenAI is producing a turn, waiting
that there are words to be spoken after it, and saying the turn asked for
last, kept until OpenAI starts it.
*/
type session struct {
	conn         *wire.Conn
	instructions string

	mu       sync.Mutex
	speaking bool
	waiting  bool
	words    string
	saying   string
}

/*
Open starts a call and waits until OpenAI accepted its settings.
*/
func (d *Driver) Open(ctx context.Context, req contracts.VoiceRequest) (contracts.VoiceSession, error) {
	s, err := d.start(ctx, "?model="+url.QueryEscape(d.opts.Model), req.Languages,
		func(transcription map[string]any) map[string]any { return settings(req, transcription) })
	if err != nil {
		return nil, err
	}
	s.instructions = req.Instructions
	return s, nil
}

/*
transcriptions are the ways to write down what is heard, the best first.
The old model takes one language only, so it gets none when the speaker
may use several.
*/
func transcriptions(languages []string) []map[string]any {
	best, old := map[string]any{"model": transcribeModel}, map[string]any{"model": oldTranscribeModel}
	if len(languages) > 0 {
		best["languages"] = languages
	}
	if len(languages) == 1 {
		old["language"] = languages[0]
	}
	return []map[string]any{best, old}
}

/*
start opens a socket and sets it up. OpenAI refuses the whole session over
a language or a model it does not take, so a refused one is opened again
with the next way to write down: a call matters more than its transcript.
*/
func (d *Driver) start(
	ctx context.Context, query string, languages []string, settings func(transcription map[string]any) map[string]any,
) (*session, error) {
	var refused error
	for _, transcription := range transcriptions(languages) {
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
What the voice does now, put after the call's instructions for one turn:
say the words that follow, say it is checking, or say it still is.
*/
const (
	sayNow = "\n\n# Now\n\nSay these words to the customer, in the language they speak, and nothing else:\n\n"

	holdNow = "\n\n# Now\n\nYour answer takes a moment. Say in two to five words that you are checking, in the " +
		"language the customer speaks, and nothing else."

	holdAgainNow = "\n\n# Now\n\nYour answer takes longer than usual. Thank the customer for waiting and say you are " +
		"still on it, in one short sentence in the language they speak, in other words than before, and nothing else."
)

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
Hold says that the reply is coming, unless the voice is speaking.
*/
func (s *session) Hold(ctx context.Context, said int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.speaking {
		return nil
	}
	if said > 0 {
		return s.turn(ctx, holdAgainNow)
	}
	return s.turn(ctx, holdNow)
}

/*
speak reads the waiting words out. The caller holds the lock.
*/
func (s *session) speak(ctx context.Context) error {
	words := s.words
	s.waiting, s.words = false, ""
	if err := s.turn(ctx, sayNow+words); err != nil {
		return err
	}
	s.saying = words
	return nil
}

/*
turn has the voice speak once. A turn's instructions replace the call's,
so they carry those too. The caller holds the lock.
*/
func (s *session) turn(ctx context.Context, now string) error {
	s.speaking, s.saying = true, ""
	return s.conn.Send(ctx, map[string]any{"type": "response.create", "response": map[string]any{
		"instructions": s.instructions + now, "tool_choice": "none",
	}})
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
		if m.busy() {
			s.putBack()
			return nil, nil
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
putBack keeps words OpenAI refused because the caller's own turn began
at the same moment. They are said after it.
*/
func (s *session) putBack() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.saying == "" {
		return
	}
	s.words = strings.TrimSpace(s.saying + " " + s.words)
	s.speaking, s.waiting, s.saying = true, true, ""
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
