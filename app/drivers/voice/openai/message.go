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
	Code    string `json:"code"`
	Message string `json:"message"`
}

/*
response is a turn of the voice that ended.
*/
type response struct {
	Status        string `json:"status"`
	StatusDetails struct {
		Error *problem `json:"error"`
	} `json:"status_details"`
	Output []struct {
		Type string `json:"type"`
	} `json:"output"`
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
busyCode is OpenAI's refusal to start a turn during another.
*/
const busyCode = "conversation_already_has_active_response"

/*
busy reports whether OpenAI refused a turn because one is going on.
*/
func (m message) busy() bool {
	return m.Error != nil && m.Error.Code == busyCode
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
events are what the message means for the call.
*/
func (m message) events() []contracts.VoiceEvent {
	switch m.Type {
	case "response.output_audio.delta":
		return one(contracts.VoiceEvent{Kind: contracts.VoiceEventAudio, Audio: wire.Sound(m.Delta)})
	case "response.output_audio_transcript.delta":
		return one(contracts.VoiceEvent{Kind: contracts.VoiceEventSaid, Text: m.Delta})
	case "conversation.item.input_audio_transcription.completed":
		return one(contracts.VoiceEvent{Kind: contracts.VoiceEventHeard, Text: m.Transcript})
	case "input_audio_buffer.speech_started":
		return one(contracts.VoiceEvent{Kind: contracts.VoiceEventInterrupted})
	case "response.function_call_arguments.done":
		var args map[string]string
		_ = json.Unmarshal([]byte(m.Arguments), &args)
		return one(contracts.VoiceEvent{
			Kind: contracts.VoiceEventAsked, AskID: m.CallID, Text: args[wire.AskArgument],
		})
	case "response.done":
		return m.Response.events()
	}
	return nil
}

/*
events are what the end of a turn means: what it spent, and that the
voice is silent unless it is waiting for the agent.
*/
func (r *response) events() []contracts.VoiceEvent {
	if r == nil {
		return nil
	}
	in, out := r.Usage.Input, r.Usage.Output
	events := one(contracts.VoiceEvent{Kind: contracts.VoiceEventUsed, Usage: contracts.VoiceUsage{
		TextInput: in.Text, AudioInput: in.Audio, CachedTextInput: in.Cached.Text, CachedAudioInput: in.Cached.Audio,
		TextOutput: out.Text, AudioOutput: out.Audio,
	}})
	for _, item := range r.Output {
		if item.Type == "function_call" {
			return events
		}
	}
	return append(events, contracts.VoiceEvent{Kind: contracts.VoiceEventTurnDone})
}

/*
one is a list of a single event.
*/
func one(e contracts.VoiceEvent) []contracts.VoiceEvent {
	return []contracts.VoiceEvent{e}
}
