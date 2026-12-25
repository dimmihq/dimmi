package llm_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fhttp "github.com/dimmihq/dimmi/framework/http"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/llm/google"
	"github.com/dimmihq/dimmi/app/drivers/llm/meta"
	"github.com/dimmihq/dimmi/app/drivers/llm/openrouter"
	"github.com/dimmihq/dimmi/app/support/aimodels"
)

const (
	routerChat     = "POST https://openrouter.ai/api/v1/chat/completions"
	routerMessages = "POST https://openrouter.ai/api/v1/messages*"
	routerKey      = "GET https://openrouter.ai/api/v1/key"
	routerModels   = "GET https://openrouter.ai/api/v1/models*"
	googleChat     = "POST https://generativelanguage.googleapis.com/v1beta/openai/chat/completions"
	metaChat       = "POST https://api.meta.ai/v1/chat/completions"

	doneReply = `{"id":"c1","object":"chat.completion","created":1,"model":"m","choices":[{"index":0,` +
		`"message":{"role":"assistant","content":"Hello"},"finish_reason":"stop"}],` +
		`"usage":{"prompt_tokens":12,"completion_tokens":5,"total_tokens":17}}`
	claudeReply = `{"id":"m1","type":"message","role":"assistant","model":"anthropic/claude-haiku-5.5",` +
		`"content":[{"type":"text","text":"Hello"}],"stop_reason":"end_turn",` +
		`"usage":{"input_tokens":12,"output_tokens":5}}`
)

/*
sentBody is a request body read back as JSON.
*/
func sentBody(t *testing.T, body []byte) map[string]any {
	t.Helper()
	var out map[string]any
	require.NoError(t, json.Unmarshal(body, &out))
	return out
}

func TestOpenRouterDriver(t *testing.T) {
	t.Parallel()

	t.Run("asks for each model under openrouter's own name", func(t *testing.T) {
		t.Parallel()
		hc, f := fakeHTTP(t)
		f.Stub(routerChat, jsonResponse(fhttp.StatusOK, doneReply))
		drv := openrouter.New(openrouter.Options{APIKey: "sk-or-test", HTTP: hc.StdClient()})

		res, err := drv.Chat(t.Context(), request("gemini-3.8-flash"))

		require.NoError(t, err)
		assert.Equal(t, "Hello", res.Text)
		require.Len(t, f.Sent(), 1)
		assert.Equal(t, "Bearer sk-or-test", f.Sent()[0].Header.Get("Authorization"))
		assert.Equal(t, "google/gemini-3.8-flash", sentBody(t, f.Sent()[0].Body)["model"])
	})

	t.Run("sends claude through the messages endpoint", func(t *testing.T) {
		t.Parallel()
		hc, f := fakeHTTP(t)
		f.Stub(routerMessages, jsonResponse(fhttp.StatusOK, claudeReply))
		drv := openrouter.New(openrouter.Options{APIKey: "sk-or-test", HTTP: hc.StdClient()})

		res, err := drv.Chat(t.Context(), request("claude-haiku-5-5"))

		require.NoError(t, err)
		assert.Equal(t, "Hello", res.Text)
		assert.Equal(t, "anthropic/claude-haiku-5.5", sentBody(t, f.Sent()[0].Body)["model"])
	})

	t.Run("lists the models dimmi supports, once the key is accepted", func(t *testing.T) {
		t.Parallel()
		hc, f := fakeHTTP(t)
		f.Stub(routerKey, jsonResponse(fhttp.StatusOK, `{"data":{"label":"sk-or"}}`))
		f.Stub(routerModels, jsonResponse(fhttp.StatusOK,
			`{"data":[{"id":"openai/gpt-6-luna"},{"id":"anthropic/claude-haiku-5.5"}]}`))
		drv := openrouter.New(openrouter.Options{APIKey: "sk-or-test", HTTP: hc.StdClient()})

		listed, err := drv.ListModels(t.Context())

		require.NoError(t, err)
		ids := make([]string, 0, len(listed))
		for _, m := range listed {
			ids = append(ids, m.ID)
		}
		assert.ElementsMatch(t, []string{"gpt-6-luna", "claude-haiku-5-5"}, ids)
	})

	t.Run("refuses a bad key, though the model list is public", func(t *testing.T) {
		t.Parallel()
		hc, f := fakeHTTP(t)
		f.Stub(routerKey, jsonResponse(fhttp.StatusUnauthorized, `{"error":{"message":"User not found.","code":401}}`))
		f.Stub(routerModels, jsonResponse(fhttp.StatusOK, `{"data":[{"id":"openai/gpt-6-luna"}]}`))
		drv := openrouter.New(openrouter.Options{APIKey: "sk-or-bad", HTTP: hc.StdClient()})

		_, err := drv.ListModels(t.Context())

		assert.Equal(t, contracts.LLMErrorAuth, llmError(t, err).Kind)
	})

	t.Run("knows openrouter's name for every model offered on it", func(t *testing.T) {
		t.Parallel()
		for _, e := range aimodels.OpenRouter() {
			assert.True(t, openrouter.Serves(e.ID), e.ID)
		}
		assert.False(t, openrouter.Serves("subq-savant-1.4"))
	})
}

func TestGoogleAndMetaDrivers(t *testing.T) {
	t.Parallel()

	t.Run("sends gemini to google", func(t *testing.T) {
		t.Parallel()
		hc, f := fakeHTTP(t)
		f.Stub(googleChat, jsonResponse(fhttp.StatusOK, doneReply))
		drv := google.New(google.Options{APIKey: "g-test", HTTP: hc.StdClient()})

		res, err := drv.Chat(t.Context(), request("gemini-3.8-flash"))

		require.NoError(t, err)
		assert.Equal(t, "Hello", res.Text)
		assert.Equal(t, "gemini-3.8-flash", sentBody(t, f.Sent()[0].Body)["model"])
	})

	t.Run("reads google's 400 for a bad key as a refused key", func(t *testing.T) {
		t.Parallel()
		hc, f := fakeHTTP(t)
		f.Stub("GET https://generativelanguage.googleapis.com/v1beta/openai/models*",
			jsonResponse(fhttp.StatusBadRequest,
				`{"error":{"code":400,"message":"Please pass a valid API key","status":"INVALID_ARGUMENT"}}`))
		drv := google.New(google.Options{APIKey: "bad", HTTP: hc.StdClient()})

		_, err := drv.ListModels(t.Context())

		assert.Equal(t, contracts.LLMErrorAuth, llmError(t, err).Kind)
	})

	t.Run("leaves out what muse refuses", func(t *testing.T) {
		t.Parallel()
		hc, f := fakeHTTP(t)
		f.Stub(metaChat, jsonResponse(fhttp.StatusOK, doneReply))
		drv := meta.New(meta.Options{APIKey: "m-test", HTTP: hc.StdClient()})
		req := request("muse-ember-1.1")
		req.StopSequences = []string{"END"}

		_, err := drv.Chat(t.Context(), req)

		require.NoError(t, err)
		body := sentBody(t, f.Sent()[0].Body)
		assert.NotContains(t, body, "stop")
		assert.NotEqual(t, "none", body["reasoning_effort"])
	})
}

func TestStreamedToolCalls(t *testing.T) {
	t.Parallel()

	t.Run("keeps two whole calls apart when neither is numbered, and counts usage once", func(t *testing.T) {
		t.Parallel()
		chunk := func(id, args string) string {
			return `{"id":"c","object":"chat.completion.chunk","created":1,"model":"m","choices":[{"index":0,` +
				`"delta":{"tool_calls":[{"id":"` + id + `","type":"function","function":{"name":"look",` +
				`"arguments":"` + args + `"}}]}}],` +
				`"usage":{"prompt_tokens":10,"completion_tokens":4,"total_tokens":20}}`
		}
		hc, f := fakeHTTP(t)
		f.Stub(googleChat, sse("", chunk("a", `{\"q\":\"one\"}`), "", chunk("b", `{\"q\":\"two\"}`), "",
			`{"id":"c","object":"chat.completion.chunk","created":1,"model":"m",`+
				`"choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}],`+
				`"usage":{"prompt_tokens":10,"completion_tokens":4,"total_tokens":20}}`, "", "[DONE]"))
		drv := google.New(google.Options{APIKey: "g-test", HTTP: hc.StdClient()})

		stream, err := drv.Stream(t.Context(), request("gemini-3.8-flash"))
		require.NoError(t, err)
		events := drain(t, stream)

		var calls []string
		usages := 0
		for _, e := range events {
			if e.ToolCall != nil {
				calls = append(calls, e.ToolCall.ID+string(e.ToolCall.Arguments))
			}
			if e.Usage != nil {
				usages++
			}
		}
		assert.Equal(t, []string{`a{"q":"one"}`, `b{"q":"two"}`}, calls)
		assert.Equal(t, 1, usages)
	})
}
