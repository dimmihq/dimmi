package voice_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/voice/wire"
)

/*
stopped is OpenAI's word for a response that was stopped.
*/
const stopped = "cancelled" //nolint:misspell // OpenAI spells it so.

/*
script is the words of a request to read something out.
*/
func script(t *testing.T, sent map[string]any) string {
	t.Helper()
	require.Equal(t, "response.create", sent["type"])
	input, _ := dig(sent, "response", "input").([]any)
	require.Len(t, input, 1, "the voice sees the words and nothing of the conversation")
	content, _ := input[0].(map[string]any)["content"].([]any)
	text, _ := content[0].(map[string]any)["text"].(string)
	return text
}

/*
kinds are the events by kind.
*/
func kinds(events []contracts.VoiceEvent) []contracts.VoiceEventKind {
	out := make([]contracts.VoiceEventKind, len(events))
	for i, e := range events {
		out[i] = e.Kind
	}
	return out
}

func TestOpenAIReadsWordsOut(t *testing.T) {
	t.Parallel()

	t.Run("apart from the conversation, one after another", func(t *testing.T) {
		t.Parallel()
		p, s := openOpenAI(t)
		<-p.sent
		holder, ok := s.(contracts.VoiceHolder)
		require.True(t, ok)
		require.NoError(t, holder.Hold(t.Context(), 0))
		sent := <-p.sent
		assert.Equal(t, "Let me check.", script(t, sent))
		assert.Equal(t, "none", dig(sent, "response", "conversation"))
		assert.Equal(t, "none", dig(sent, "response", "tool_choice"))
		assert.Equal(t, "read it out", dig(sent, "response", "instructions"), "not the call's own instructions")
		assert.Less(t, dig(sent, "response", "max_output_tokens"), 1000.0)

		require.NoError(t, holder.Hold(t.Context(), 1))
		require.NoError(t, s.Reply(t.Context(), "q1", "It ships today."))
		assert.Equal(t, "conversation.item.create", (<-p.sent)["type"])
		p.answer <- `{"type":"response.created","response":{"id":"r1","metadata":{"reading":"1"}}}`
		p.answer <- `{"type":"response.output_audio.delta","response_id":"r1","delta":"AQI="}`
		p.answer <- `{"type":"response.output_audio.delta","response_id":"other","delta":"AQI="}`
		p.answer <- `{"type":"response.output_audio_transcript.delta","response_id":"r1","delta":"Let me check."}`
		p.answer <- `{"type":"response.done","response":{"id":"r1","status":"completed"}}`
		got := next(t, s, 4)
		assert.Equal(t, []contracts.VoiceEventKind{
			contracts.VoiceEventAudio, contracts.VoiceEventSaid, contracts.VoiceEventUsed, contracts.VoiceEventRead,
		}, kinds(got), "sound of the voice's own never reaches the caller")
		assert.Equal(t, contracts.VoiceReadWhole, got[3].End)
		assert.Equal(t, "Let me check.", got[3].Text)
		assert.Equal(t, "It ships today.", script(t, <-p.sent))

		p.answer <- `{"type":"response.created","response":{"id":"r2","metadata":{"reading":"2"}}}`
		p.answer <- `{"type":"response.done","response":{"id":"r2","status":"completed"}}`
		assert.Equal(t, contracts.VoiceEventTurnDone, next(t, s, 3)[2].Kind)
	})

	t.Run("and is cut off when it says something else, then tries once more", func(t *testing.T) {
		t.Parallel()
		p, s := openOpenAI(t)
		<-p.sent
		require.NoError(t, s.Say(t.Context(), "I couldn't find anything on Jimmy."))
		stray := func(id, number string) []contracts.VoiceEvent {
			assert.Equal(t, "I couldn't find anything on Jimmy.", script(t, <-p.sent))
			p.answer <- `{"type":"response.created","response":{"id":"` + id +
				`","metadata":{"reading":"` + number + `"}}}`
			p.answer <- `{"type":"response.output_audio_transcript.delta","response_id":"` + id + `",` +
				`"delta":"Hello there, I am your AI support agent and my knowledge is limited to what "}`
			p.answer <- `{"type":"response.output_audio.delta","response_id":"` + id + `","delta":"AQI="}`
			got := next(t, s, 2)
			assert.Equal(t, contracts.VoiceEventInterrupted, got[1].Kind, "the browser drops what it still has")
			stop := <-p.sent
			assert.Equal(t, "response.cancel", stop["type"])
			assert.Equal(t, id, stop["response_id"])
			p.answer <- `{"type":"response.done","response":{"id":"` + id + `","status":"` + stopped + `"}}`
			return next(t, s, 2)
		}
		assert.Equal(t, contracts.VoiceReadStrayed, stray("r1", "1")[1].End)
		assert.Equal(t, contracts.VoiceReadStrayed, stray("r2", "2")[1].End)
		assert.Equal(t, contracts.VoiceEventTurnDone, next(t, s, 1)[0].Kind)
		assert.Empty(t, p.sent, "it does not try for ever")
	})

	t.Run("and stops when the caller speaks", func(t *testing.T) {
		t.Parallel()
		p, s := openOpenAI(t)
		<-p.sent
		require.NoError(t, s.Say(t.Context(), "It ships today."))
		<-p.sent
		p.answer <- `{"type":"input_audio_buffer.speech_started"}`
		assert.Equal(t, contracts.VoiceEventInterrupted, next(t, s, 1)[0].Kind)
		p.answer <- `{"type":"response.created","response":{"id":"r1","metadata":{"reading":"1"}}}`
		p.answer <- `{"type":"error","error":{"event_id":"stop_reading","message":"no active response"}}`
		p.answer <- `{"type":"response.done","response":{"id":"r1","status":"` + stopped + `"}}`
		assert.Equal(t, contracts.VoiceReadInterrupted, next(t, s, 3)[1].End, "a stop that came late ends no call")
		assert.Equal(t, "response.cancel", (<-p.sent)["type"])
	})

	t.Run("in the language the caller speaks", func(t *testing.T) {
		t.Parallel()
		p, s := openOpenAI(t)
		<-p.sent
		p.answer <- `{"type":"response.function_call_arguments.done","call_id":"q1",` +
			`"arguments":"{\"customer_said\":\"Où ?\",\"heard\":\"clear\",\"language\":\"fr-FR\"}"}`
		next(t, s, 1)
		require.NoError(t, s.Say(t.Context(), "Let me check."))
		assert.Contains(t, dig(<-p.sent, "response", "instructions"), "code: fr.")
	})
}

func TestScript(t *testing.T) {
	t.Parallel()

	heard := func(text, said string) bool {
		s := wire.NewScript(text)
		for _, r := range said {
			if s.Hear(string(r)) {
				return true
			}
		}
		return false
	}
	rambling := "Sorry, as an AI agent I have no information about that company, and I cannot say anything about it. " +
		"I am here to help you with whatever you need today, so please tell me."

	for name, c := range map[string]struct{ text, said string }{
		"word for word": {"Open Settings, then choose Export.", "Open settings, then choose export."},
		"amounts":       {"That is $42.50.", "That is forty-two dollars and fifty cents."},
		"a long code": {
			"Your code is 4921-7630-1582.",
			"Your code is four nine two one, seven six three zero, one five eight two.",
		},
		"an apostrophe": {"I couldn't find it.", "I couldn’t find it."},
		"no spaces":     {"您的订单今天发货。", "您的订单今天发货。"},
		"a small slip":  {"It ships today and arrives on Friday.", "Okay, it ships today and it arrives on Friday."},
	} {
		assert.False(t, heard(c.text, c.said), name)
	}
	assert.True(t, heard("I couldn't find anything on Jimmy. I'll see if a teammate can help.", rambling))
	assert.True(t, heard("Let me check.", rambling), "a short line has no room for a speech")

	french := wire.NewScript("Let me check.")
	french.Translate()
	assert.False(t, french.Hear("Un instant, je vérifie."))
	assert.True(t, french.Hear(rambling), "nor has it in another language")
}
