/*
|--------------------------------------------------------------------------
| Reading Words Out
|--------------------------------------------------------------------------
|
| OpenAI's speech models are gone from 2027 on, and the voice of the call
| took their place. It is a conversational model, and one that sees a
| question answers it by itself. So words are read in a response of their
| own that gets the words and nothing of the conversation. What it says is
| held against them, and it is stopped when it says something else.
|
| OpenAI stops the responses of the conversation when the caller speaks,
| but not these, so they are stopped here.
|
*/

package openai

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/dimmihq/dimmi/framework/log"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/voice/wire"
)

/*
reading is words being read out. Its number tells OpenAI's responses
apart, and id is OpenAI's own name for it, empty until it starts. End is
how it was stopped, empty while it goes on. Again says that the words
strayed once and are read a second time.
*/
type reading struct {
	number string
	id     string
	script *wire.Script
	end    contracts.VoiceReadEnd
	again  bool
}

/*
readingKey is where a response carries its reading's number.
*/
const readingKey = "reading"

/*
What the caller hears while their answer takes a while: first that it is
being looked up, then each time that it still is.
*/
const (
	checking      = "Let me check."
	stillChecking = "Thanks for waiting. I'm still on it."
	longChecking  = "Sorry, this is taking longer than usual. I'm still looking."
)

/*
otherLanguage follows the way to read for a caller who does not speak
English, since a few lines of a call are always written in it.
*/
const otherLanguage = "\n\n# Language\n\nThe listener speaks the language with this ISO 639-1 code: %s. " +
	"When the script, or a part of it, is in another language, say that part in the listener's language. " +
	"Keep names and codes as they are."

/*
The most a reading may make: OpenAI takes up to mostTokens. A letter takes
about soundTokens of sound, on top of spareTokens for its start.
*/
const (
	mostTokens  = 4096
	soundTokens = 3
	spareTokens = 400
)

/*
Say reads the words out, now or as soon as the voice is silent.
*/
func (s *session) Say(ctx context.Context, text string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next = strings.TrimSpace(s.next + " " + text)
	if s.now != nil {
		return nil
	}
	return s.read(ctx, false)
}

/*
Hold says that the reply is coming, unless the voice is speaking.
*/
func (s *session) Hold(ctx context.Context, said int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.now != nil {
		return nil
	}
	switch said {
	case 0:
		s.next = checking
	case 1:
		s.next = stillChecking
	default:
		s.next = longChecking
	}
	return s.read(ctx, false)
}

/*
read starts reading the next words. The caller holds the lock.
*/
func (s *session) read(ctx context.Context, again bool) error {
	s.readings++
	s.now = &reading{number: strconv.Itoa(s.readings), script: wire.NewScript(s.next), again: again}
	s.next = ""
	how := s.reader
	if s.language != "" && s.language != "en" {
		how += fmt.Sprintf(otherLanguage, s.language)
		s.now.script.Translate()
	}
	settings := map[string]any{
		"conversation": "none", "instructions": how, "tool_choice": "none",
		"metadata": map[string]any{readingKey: s.now.number},
		"input": []any{map[string]any{"type": "message", "role": "user", "content": []any{
			map[string]any{"type": "input_text", "text": s.now.script.Text},
		}}},
	}
	if most := spareTokens + s.now.script.Long()*soundTokens; most <= mostTokens {
		settings["max_output_tokens"] = most
	}
	return s.conn.Send(ctx, map[string]any{"type": "response.create", "response": settings})
}

/*
stop ends the reading going on. The caller holds the lock.
*/
func (s *session) stop(ctx context.Context, end contracts.VoiceReadEnd) error {
	if s.now == nil || s.now.end != "" {
		return nil
	}
	s.now.end = end
	if s.now.id == "" {
		return nil
	}
	return s.cancel(ctx)
}

/*
cancel tells OpenAI to stop the reading. The caller holds the lock.
*/
func (s *session) cancel(ctx context.Context) error {
	return s.conn.Send(ctx, map[string]any{
		"type": "response.cancel", "event_id": stopEvent, "response_id": s.now.id,
	})
}

/*
follow turns a message into events, and keeps the reading going. Sound
that belongs to no reading never reaches the caller: the voice has
nothing to say by itself.
*/
func (s *session) follow(ctx context.Context, m message) ([]contracts.VoiceEvent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch m.Type {
	case "response.created":
		return nil, s.started(ctx, m.Response)
	case "response.output_audio.delta":
		if s.reads(m.ResponseID) {
			return one(contracts.VoiceEvent{Kind: contracts.VoiceEventAudio, Audio: wire.Sound(m.Delta)}), nil
		}
		return nil, nil
	case "response.output_audio_transcript.delta":
		return s.said(ctx, m)
	case "input_audio_buffer.speech_started":
		return m.events(), s.stop(ctx, contracts.VoiceReadInterrupted)
	case "response.done":
		events := m.events()
		if s.now == nil || m.Response == nil || m.Response.ID != s.now.id {
			return events, nil
		}
		more, err := s.finished(ctx)
		return append(events, more...), err
	}
	events := m.events()
	for _, e := range events {
		if e.Kind == contracts.VoiceEventAsked && e.Hearing == contracts.VoiceHearingClear {
			s.language = m.language(s.language)
		}
	}
	return events, nil
}

/*
started notes OpenAI's name for a reading, and stops one that the caller
already spoke over. The caller holds the lock.
*/
func (s *session) started(ctx context.Context, r *response) error {
	if s.now == nil || r == nil || r.Metadata[readingKey] != s.now.number {
		return nil
	}
	s.now.id = r.ID
	if s.now.end != "" {
		return s.cancel(ctx)
	}
	return nil
}

/*
reads reports whether the response is the reading going on, and not
stopped. The caller holds the lock.
*/
func (s *session) reads(response string) bool {
	return s.now != nil && s.now.id != "" && s.now.id == response && s.now.end == ""
}

/*
said holds words the voice said against the script. When it left it, the
voice is stopped and the browser told to drop the sound it still has. The
caller holds the lock.
*/
func (s *session) said(ctx context.Context, m message) ([]contracts.VoiceEvent, error) {
	if !s.reads(m.ResponseID) {
		return nil, nil
	}
	events := one(contracts.VoiceEvent{Kind: contracts.VoiceEventSaid, Text: m.Delta})
	if !s.now.script.Hear(m.Delta) {
		return events, nil
	}
	log.From(ctx).WarnContext(ctx, "the voice left its script", log.Bool("again", s.now.again))
	return append(events, contracts.VoiceEvent{Kind: contracts.VoiceEventInterrupted}),
		s.stop(ctx, contracts.VoiceReadStrayed)
}

/*
finished ends the reading and starts the next. Words that the voice left
are read once more, so that the caller still gets their answer. The caller
holds the lock.
*/
func (s *session) finished(ctx context.Context) ([]contracts.VoiceEvent, error) {
	was := s.now
	s.now = nil
	end := was.end
	if end == "" {
		end = contracts.VoiceReadWhole
	}
	events := one(contracts.VoiceEvent{
		Kind: contracts.VoiceEventRead, Text: was.script.Said(), Script: was.script.Text, End: end,
	})
	again := end == contracts.VoiceReadStrayed && !was.again
	if again {
		s.next = strings.TrimSpace(was.script.Text + " " + s.next)
	}
	if s.next != "" {
		return events, s.read(ctx, again)
	}
	return append(events, contracts.VoiceEvent{Kind: contracts.VoiceEventTurnDone}), nil
}
