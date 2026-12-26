package voice_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/testkit"
	"github.com/dimmihq/dimmi/framework/websocket"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/voice/gemini"
	"github.com/dimmihq/dimmi/app/drivers/voice/openai"
)

/*
provider is a voice provider's side of one call: what the driver sent,
and a way to answer it.
*/
type provider struct {
	address string
	header  chan fhttp.Header
	sent    chan map[string]any
	answer  chan string
}

/*
bye ends the last answer of a call; the next one goes to the next call.
*/
const bye = "bye"

/*
startProvider serves WebSocket calls, one after another.
*/
func startProvider(t *testing.T) *provider {
	t.Helper()
	p := &provider{
		header: make(chan fhttp.Header, 2), sent: make(chan map[string]any, 32), answer: make(chan string, 32),
	}
	address := testkit.Serve(t, fhttp.HandlerFunc(func(w fhttp.ResponseWriter, r *fhttp.Request) {
		conn, err := websocket.Accept(w, r, websocket.AcceptOptions{})
		if err != nil {
			return
		}
		p.header <- r.Header
		go func() {
			for text := range p.answer {
				text, last := strings.CutSuffix(text, bye)
				_ = conn.Write(r.Context(), websocket.Text, []byte(text))
				if last {
					return
				}
			}
		}()
		for {
			_, raw, err := conn.Read(r.Context())
			if err != nil {
				return
			}
			var m map[string]any
			_ = json.Unmarshal(raw, &m)
			p.sent <- m
		}
	}))
	p.address = "ws" + strings.TrimPrefix(address, "http")
	return p
}

func client(t *testing.T) *httpclient.Client {
	t.Helper()
	hc, err := httpclient.New(httpclient.Config{AllowPrivateNetworks: true})
	require.NoError(t, err)
	return hc
}

/*
dig walks nested objects by key.
*/
func dig(m map[string]any, keys ...string) any {
	var at any = m
	for _, k := range keys {
		next, _ := at.(map[string]any)
		at = next[k]
	}
	return at
}

/*
next reads events until n arrived.
*/
func next(t *testing.T, s contracts.VoiceSession, n int) []contracts.VoiceEvent {
	t.Helper()
	out := make([]contracts.VoiceEvent, 0, n)
	for range n {
		e, err := s.Next(t.Context())
		require.NoError(t, err)
		out = append(out, e)
	}
	return out
}

func openGemini(t *testing.T) (*provider, contracts.VoiceSession) {
	t.Helper()
	p := startProvider(t)
	p.answer <- `{"setupComplete":{}}`
	s, err := gemini.New(gemini.Options{Address: p.address, APIKey: "g-key", HTTP: client(t)}).
		Open(t.Context(), contracts.VoiceRequest{Instructions: "be brief"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() })
	return p, s
}

func openOpenAI(t *testing.T) (*provider, contracts.VoiceSession) {
	t.Helper()
	p := startProvider(t)
	p.answer <- `{"type":"session.created"}`
	p.answer <- `{"type":"session.updated"}`
	s, err := openai.New(openai.Options{Address: p.address, APIKey: "o-key", HTTP: client(t)}).
		Open(t.Context(), contracts.VoiceRequest{Instructions: "be brief"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() })
	return p, s
}

func TestGemini(t *testing.T) {
	t.Parallel()

	t.Run("sets the call up with the agent as its only tool and forgets old turns", func(t *testing.T) {
		t.Parallel()
		p, _ := openGemini(t)
		assert.Equal(t, "g-key", (<-p.header).Get("X-Goog-Api-Key"))
		setup, _ := (<-p.sent)["setup"].(map[string]any)
		assert.Equal(t, "models/gemini-live-1", setup["model"])
		assert.Greater(t, dig(setup, "contextWindowCompression", "triggerTokens"), 1200.0)
		assert.Contains(t, jsonOf(t, setup["tools"]), "find_answer")
		assert.Contains(t, jsonOf(t, setup["systemInstruction"]), "be brief")
	})

	t.Run("passes sound and replies on without naming the tool again", func(t *testing.T) {
		t.Parallel()
		p, s := openGemini(t)
		<-p.sent
		require.NoError(t, s.Hear(t.Context(), []byte{1, 2}))
		assert.Equal(t, "AQI=", dig(<-p.sent, "realtimeInput", "audio", "data"))
		require.NoError(t, s.Reply(t.Context(), "q1", "It ships today."))
		assert.JSONEq(t, `{"toolResponse":{"functionResponses":[{"id":"q1","response":{"result":"It ships today."}}]}}`,
			jsonOf(t, <-p.sent))
	})

	t.Run("reads what happened in order", func(t *testing.T) {
		t.Parallel()
		p, s := openGemini(t)
		p.answer <- `{"serverContent":{"inputTranscription":{"text":"Where is it?"}}}`
		p.answer <- `{"toolCall":{"functionCalls":[{"id":"q1","name":"find_answer","args":{"customer_said":"where"}}]}}`
		p.answer <- `{"serverContent":{"modelTurn":{"parts":[{"inlineData":{"data":"AQI="}}]},` +
			`"outputTranscription":{"text":"Today."},"turnComplete":true},` +
			`"usageMetadata":{"promptTokensDetails":[{"modality":"AUDIO","tokenCount":9},` +
			`{"modality":"TEXT","tokenCount":4}],` +
			`"responseTokensDetails":[{"modality":"AUDIO","tokenCount":7}],"thoughtsTokenCount":2}}`
		assert.Equal(t, []contracts.VoiceEvent{
			{Kind: contracts.VoiceEventHeard, Text: "Where is it?"},
			{Kind: contracts.VoiceEventAsked, AskID: "q1", Text: "where"},
			{Kind: contracts.VoiceEventAudio, Audio: []byte{1, 2}},
			{Kind: contracts.VoiceEventSaid, Text: "Today."},
			{Kind: contracts.VoiceEventTurnDone},
			{Kind: contracts.VoiceEventUsed, Usage: contracts.VoiceUsage{
				TextInput: 4, AudioInput: 9, TextOutput: 2, AudioOutput: 7,
			}},
		}, next(t, s, 6))
	})

	t.Run("drops the sound of a turn the caller cut off", func(t *testing.T) {
		t.Parallel()
		p, s := openGemini(t)
		p.answer <- `{"serverContent":{"interrupted":true,"modelTurn":{"parts":[{"inlineData":{"data":"AQI="}}]}}}`
		p.answer <- `{"serverContent":{"turnComplete":true}}`
		got := next(t, s, 2)
		assert.Equal(t, contracts.VoiceEventInterrupted, got[0].Kind)
		assert.Equal(t, contracts.VoiceEventTurnDone, got[1].Kind)
	})
}

func TestOpenAI(t *testing.T) {
	t.Parallel()

	t.Run("sets the call up with the agent as its only tool", func(t *testing.T) {
		t.Parallel()
		p, _ := openOpenAI(t)
		assert.Equal(t, "Bearer o-key", (<-p.header).Get("Authorization"))
		sent := <-p.sent
		assert.Equal(t, "be brief", dig(sent, "session", "instructions"))
		assert.Contains(t, jsonOf(t, dig(sent, "session", "tools")), "find_answer")
		assert.Equal(t, "required", dig(sent, "session", "tool_choice"), "the voice may never answer by itself")
		assert.Equal(t, "marin", dig(sent, "session", "audio", "output", "voice"))
	})

	t.Run("holds a reply back until the voice is silent", func(t *testing.T) {
		t.Parallel()
		p, s := openOpenAI(t)
		<-p.sent
		p.answer <- `{"type":"response.created"}`
		p.answer <- `{"type":"response.function_call_arguments.done","call_id":"q1",` +
			`"arguments":"{\"customer_said\":\"where\",\"heard\":\"unclear\"}"}`
		assert.Equal(t, []contracts.VoiceEvent{{
			Kind: contracts.VoiceEventAsked, AskID: "q1", Text: "where", Hearing: contracts.VoiceHearingUnclear,
		}}, next(t, s, 1))
		require.NoError(t, s.Reply(t.Context(), "q1", "Today."))
		assert.Equal(t, "conversation.item.create", (<-p.sent)["type"])
		assert.Empty(t, p.sent)

		p.answer <- `{"type":"response.done","response":{"status":"completed","output":[{"type":"function_call"}],` +
			`"usage":{"input_token_details":{"text_tokens":4,"audio_tokens":9,` +
			`"cached_tokens_details":{"text_tokens":3,"audio_tokens":1}},` +
			`"output_token_details":{"text_tokens":2,"audio_tokens":7}}}}`
		assert.Equal(t, []contracts.VoiceEvent{{Kind: contracts.VoiceEventUsed, Usage: contracts.VoiceUsage{
			TextInput: 4, AudioInput: 9, CachedTextInput: 3, CachedAudioInput: 1, TextOutput: 2, AudioOutput: 7,
		}}}, next(t, s, 1))
		sent := <-p.sent
		assert.Equal(t, "response.create", sent["type"])
		assert.Contains(t, dig(sent, "response", "instructions"), "Today.")
		assert.Contains(t, dig(sent, "response", "instructions"), "be brief", "a turn keeps the call's instructions")
		assert.Equal(t, "none", dig(sent, "response", "tool_choice"))
	})

	t.Run("says nothing for an empty reply", func(t *testing.T) {
		t.Parallel()
		p, s := openOpenAI(t)
		<-p.sent
		require.NoError(t, s.Reply(t.Context(), "q1", ""))
		assert.Contains(t, dig(<-p.sent, "item", "output"), "Say nothing")
		require.NoError(t, s.Hear(t.Context(), []byte{1, 2}))
		assert.Equal(t, "input_audio_buffer.append", (<-p.sent)["type"])
	})

	t.Run("says it is checking, then the reply", func(t *testing.T) {
		t.Parallel()
		p, s := openOpenAI(t)
		<-p.sent
		holder, ok := s.(contracts.VoiceHolder)
		require.True(t, ok)
		require.NoError(t, holder.Hold(t.Context(), 0))
		assert.Contains(t, dig(<-p.sent, "response", "instructions"), "checking")
		require.NoError(t, holder.Hold(t.Context(), 0))
		require.NoError(t, s.Reply(t.Context(), "q1", "Today."))
		assert.Equal(t, "conversation.item.create", (<-p.sent)["type"])
		p.answer <- `{"type":"response.done","response":{"status":"completed"}}`
		next(t, s, 1)
		assert.Contains(t, dig(<-p.sent, "response", "instructions"), "Today.")
	})

	t.Run("says a refused reply again once the caller's turn is over", func(t *testing.T) {
		t.Parallel()
		p, s := openOpenAI(t)
		<-p.sent
		require.NoError(t, s.Say(t.Context(), "Today."))
		<-p.sent
		p.answer <- `{"type":"error","error":{"code":"conversation_already_has_active_response","message":"busy"}}`
		p.answer <- `{"type":"response.done","response":{"status":"completed"}}`
		next(t, s, 1)
		assert.Contains(t, dig(<-p.sent, "response", "instructions"), "Today.")
	})

	t.Run("speaks a reply at once when silent", func(t *testing.T) {
		t.Parallel()
		p, s := openOpenAI(t)
		<-p.sent
		require.NoError(t, s.Reply(t.Context(), "q1", "Today."))
		assert.Equal(t, "conversation.item.create", (<-p.sent)["type"])
		assert.Equal(t, "response.create", (<-p.sent)["type"])
	})

	t.Run("ends the call when a turn fails", func(t *testing.T) {
		t.Parallel()
		p, s := openOpenAI(t)
		p.answer <- `{"type":"response.done","response":{"status":"failed",` +
			`"status_details":{"error":{"code":"rate_limit_exceeded","message":"slow down"}}}}`
		_, err := s.Next(t.Context())
		require.ErrorContains(t, err, "rate_limit_exceeded")
	})
}

func jsonOf(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(t, err)
	return string(raw)
}

func TestSayingWordsNobodyAskedFor(t *testing.T) {
	t.Parallel()

	t.Run("gemini is told to read them out", func(t *testing.T) {
		t.Parallel()
		p, s := openGemini(t)
		<-p.sent
		require.NoError(t, s.Say(t.Context(), "Hello."))
		assert.Equal(t, "SAY: Hello.", dig(<-p.sent, "realtimeInput", "text"))
	})

	t.Run("openai reads them out once it is silent", func(t *testing.T) {
		t.Parallel()
		p, s := openOpenAI(t)
		<-p.sent
		require.NoError(t, s.Say(t.Context(), "Hello."))
		sent := <-p.sent
		assert.Equal(t, "response.create", sent["type"])
		assert.Contains(t, dig(sent, "response", "instructions"), "Hello.")
	})
}

func TestScribes(t *testing.T) {
	t.Parallel()

	t.Run("gemini", func(t *testing.T) {
		t.Parallel()
		p := startProvider(t)
		p.answer <- `{"setupComplete":{}}`
		s, err := gemini.New(gemini.Options{Address: p.address, APIKey: "k", HTTP: client(t)}).
			Listen(t.Context(), []string{"en", "fr"})
		require.NoError(t, err)
		t.Cleanup(func() { _ = s.Close() })
		p.answer <- `{"serverContent":{"interimInputTranscription":{"text":"My or"}}}`
		p.answer <- `{"serverContent":{"inputTranscription":{"text":"My order is late."}}}`
		said, err := s.Next(t.Context())
		require.NoError(t, err)
		assert.Equal(t, "My order is late.", said)
		assert.Equal(t, []any{"en", "fr"}, dig(<-p.sent, "setup", "inputAudioTranscription", "languageCodes"))
	})

	t.Run("openai", func(t *testing.T) {
		t.Parallel()
		p := startProvider(t)
		p.answer <- `{"type":"session.created"}`
		p.answer <- `{"type":"session.updated"}`
		s, err := openai.New(openai.Options{Address: p.address, APIKey: "k", HTTP: client(t)}).
			Listen(t.Context(), []string{"en", "fr"})
		require.NoError(t, err)
		t.Cleanup(func() { _ = s.Close() })
		p.answer <- `{"type":"conversation.item.input_audio_transcription.completed","transcript":"My order is late."}`
		said, err := s.Next(t.Context())
		require.NoError(t, err)
		assert.Equal(t, "My order is late.", said)
		assert.Equal(t, []any{"en", "fr"},
			dig(<-p.sent, "session", "audio", "input", "transcription", "languages"))
	})

	t.Run("openai opens the session without languages it refuses", func(t *testing.T) {
		t.Parallel()
		p := startProvider(t)
		p.answer <- `{"type":"error","error":{"code":"invalid_value","message":"unsupported language"}}` + bye
		p.answer <- `{"type":"session.updated"}`
		s, err := openai.New(openai.Options{Address: p.address, APIKey: "k", HTTP: client(t)}).
			Listen(t.Context(), []string{"xx", "yy"})
		require.NoError(t, err)
		t.Cleanup(func() { _ = s.Close() })
		<-p.sent
		assert.Equal(t, map[string]any{"model": "gpt-4o-mini-transcribe"},
			dig(<-p.sent, "session", "audio", "input", "transcription"))
	})
}
