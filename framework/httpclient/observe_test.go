package httpclient_test

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/httpclient"
)

/*
lines collects what a logger wrote, one JSON object per line.
*/
type lines struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (l *lines) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	return l.buf.Write(p)
}

func (l *lines) all(t *testing.T) []map[string]any {
	t.Helper()
	l.mu.Lock()
	defer l.mu.Unlock()

	var out []map[string]any
	for line := range strings.SplitSeq(strings.TrimSpace(l.buf.String()), "\n") {
		if line == "" {
			continue
		}
		var m map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &m))
		out = append(out, m)
	}

	return out
}

/*
observedServe starts a server for the handler and a client logging to
the lines returned.
*/
func observedServe(t *testing.T, handler http.Handler) (*httptest.Server, *httpclient.Client, *lines) {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	out := &lines{}
	client := newClient(t, httpclient.Config{
		AllowHosts: []string{hostOf(t, server)},
		Logger:     slog.New(slog.NewJSONHandler(out, nil)),
	})

	return server, client, out
}

func TestObservedCalls(t *testing.T) {
	t.Parallel()

	t.Run("logs a refusal with where it went and what the provider said", func(t *testing.T) {
		t.Parallel()
		server, client, out := observedServe(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"message":"Unsupported get request","code":100}}`))
		}))

		resp, err := client.New().Get(t.Context(), server.URL+"/v25.0/123/phone_numbers?access_token=abc")
		require.NoError(t, err)

		assert.Equal(t, http.StatusBadRequest, resp.Status)
		assert.Contains(t, string(resp.Body), "Unsupported get request", "the caller still reads the whole body")
		got := out.all(t)
		require.Len(t, got, 1)
		assert.Equal(t, "WARN", got[0]["level"])
		assert.Equal(t, "external call returned an error", got[0]["msg"])
		assert.Equal(t, "GET", got[0]["method"])
		assert.Equal(t, "/v25.0/123/phone_numbers", got[0]["path"])
		assert.InDelta(t, http.StatusBadRequest, got[0]["status"], 0)
		assert.Contains(t, got[0]["body"], "Unsupported get request")
		assert.NotContains(t, out.buf.String(), "abc", "the query string never reaches the log")
	})

	t.Run("logs a server error at error level", func(t *testing.T) {
		t.Parallel()
		server, client, out := observedServe(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusBadGateway)
		}))

		_, err := client.New().Post(t.Context(), server.URL+"/send", map[string]string{"a": "b"})
		require.NoError(t, err)

		got := out.all(t)
		require.Len(t, got, 1)
		assert.Equal(t, "ERROR", got[0]["level"])
	})

	t.Run("logs what a provider said when it compressed the body", func(t *testing.T) {
		t.Parallel()
		said := `{"error":{"message":"(#100) Invalid parameter","code":100}}`
		server, client, out := observedServe(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			var packed bytes.Buffer
			gz := gzip.NewWriter(&packed)
			_, _ = gz.Write([]byte(said))
			_ = gz.Close()
			w.Header().Set("Content-Encoding", "gzip")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write(packed.Bytes())
		}))

		resp, err := client.New().WithHeader("Accept-Encoding", "gzip").Get(t.Context(), server.URL+"/messages")
		require.NoError(t, err)

		got := out.all(t)
		require.Len(t, got, 1)
		assert.Equal(t, said, got[0]["body"])
		assert.NotEmpty(t, resp.Body, "the caller still reads the body")
	})

	t.Run("masks secrets a provider echoes back", func(t *testing.T) {
		t.Parallel()
		server, client, out := observedServe(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"access_token":"sk-live-123","error":"bad"}`))
		}))

		_, err := client.New().Get(t.Context(), server.URL+"/token")
		require.NoError(t, err)

		assert.NotContains(t, out.buf.String(), "sk-live-123")
		assert.Contains(t, out.buf.String(), "[redacted]")
	})

	t.Run("logs a call that never got a response", func(t *testing.T) {
		t.Parallel()
		server, client, out := observedServe(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		server.Close()

		_, err := client.New().Get(t.Context(), server.URL+"/gone")
		require.Error(t, err)

		got := out.all(t)
		require.NotEmpty(t, got)
		assert.Equal(t, "external call failed", got[0]["msg"])
		assert.Equal(t, "/gone", got[0]["path"])
	})

	t.Run("stays quiet on success", func(t *testing.T) {
		t.Parallel()
		server, client, out := observedServe(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))

		_, err := client.New().Get(t.Context(), server.URL+"/ok")
		require.NoError(t, err)

		assert.Empty(t, out.all(t))
	})
}
