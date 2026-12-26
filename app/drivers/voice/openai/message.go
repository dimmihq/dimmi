/*
|--------------------------------------------------------------------------
| OpenAI Realtime Messages
|--------------------------------------------------------------------------
|
| What OpenAI sends during a call. Every message names its type, and the
| types a call has no use for mean nothing to it.
|
*/

package openai

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/voice/wire"
)

/*
errVoice is a refusal OpenAI sent during a call.
*/
var errVoice = errors.New("openai voice")

/*
message is one message from OpenAI. Delta is sound or words by its type.
*/
type message struct {
	Type       string    `json:"type"`
	ResponseID string    `json:"response_id"`
	Delta      string    `json:"delta"`
	Transcript string    `json:"transcript"`
	CallID     string    `json:"call_id"`
	Arguments  string    `json:"arguments"`
	Error      *problem  `json:"error"`
	Response   *response `json:"response"`
}

/*
problem is why OpenAI refused something.
*/
type problem struct {
	EventID string `json:"event_id"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

/*
response is a turn of the voice that ended.
*/
type response struct {
	ID            string            `json:"id"`
	Metadata      map[string]string `json:"metadata"`
	Status        string            `json:"status"`
	StatusDetails struct {
		Error *problem `json:"error"`
	} `json:"status_details"`
	Usage usage `json:"usage"`
}

/*
usage is the tokens a turn spent.
*/
type usage struct {
	Input struct {
		tokens
		Cached tokens `json:"cached_tokens_details"`
	} `json:"input_token_details"`
	Output tokens `json:"output_token_details"`
}

/*
tokens are counted by the kind of content.
*/
type tokens struct {
	Text  int64 `json:"text_tokens"`
	Audio int64 `json:"audio_tokens"`
}

/*
stopEvent names every request to stop a reading.
*/
const stopEvent = "stop_reading"

/*
late reports whether OpenAI refused to stop a reading that had just ended
by itself.
*/
func (m message) late() bool {
	return m.Error != nil && (m.Error.EventID == stopEvent || m.Error.Code == "response_cancel_not_active")
}

/*
failure is the message's error, if it carries one.
*/
func (m message) failure() error {
	p := m.Error
	if m.Response != nil && m.Response.Status == "failed" {
		p = m.Response.StatusDetails.Error
		if p == nil {
			p = &problem{Code: "failed", Message: "the turn failed"}
		}
	}
	if p == nil {
		return nil
	}
	return fmt.Errorf("%w: %s: %s", errVoice, p.Code, p.Message)
}

/*
language is the one the caller speaks by the voice's account, or the one
before when it names none.
*/
func (m message) language(before string) string {
	var args map[string]any
	_ = json.Unmarshal([]byte(m.Arguments), &args)
	code, _ := args[wire.LanguageArgument].(string)
	code, _, _ = strings.Cut(strings.ToLower(strings.TrimSpace(code)), "-")
	if len(code) != languageCode {
		return before
	}
	return code
}

/*
languageCode is the length of an ISO 639-1 code.
*/
const languageCode = 2

/*
events are what the message means for the call, apart from the reading of
words.
*/
func (m message) events() []contracts.VoiceEvent {
	switch m.Type {
	case "conversation.item.input_audio_transcription.completed":
		return one(contracts.VoiceEvent{Kind: contracts.VoiceEventHeard, Text: m.Transcript})
	case "input_audio_buffer.speech_started":
		return one(contracts.VoiceEvent{Kind: contracts.VoiceEventInterrupted})
	case "response.function_call_arguments.done":
		var args map[string]any
		_ = json.Unmarshal([]byte(m.Arguments), &args)
		return one(wire.Asked(m.CallID, args))
	case "response.done":
		return m.Response.events()
	}
	return nil
}

/*
events are what the end of a turn means: what it spent.
*/
func (r *response) events() []contracts.VoiceEvent {
	if r == nil {
		return nil
	}
	in, out := r.Usage.Input, r.Usage.Output
	return one(contracts.VoiceEvent{Kind: contracts.VoiceEventUsed, Usage: contracts.VoiceUsage{
		TextInput: in.Text, AudioInput: in.Audio, CachedTextInput: in.Cached.Text, CachedAudioInput: in.Cached.Audio,
		TextOutput: out.Text, AudioOutput: out.Audio,
	}})
}

/*
one is a list of a single event.
*/
func one(e contracts.VoiceEvent) []contracts.VoiceEvent {
	return []contracts.VoiceEvent{e}
}
