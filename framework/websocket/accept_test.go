package websocket_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/websocket"
)

func TestAccept(t *testing.T) {
	t.Parallel()

	offered := make(chan []string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		offered <- websocket.Offered(r)

		conn, err := websocket.Accept(w, r, websocket.AcceptOptions{Subprotocols: []string{"call.v1"}, ReadLimit: 8})
		if err != nil {
			return
		}

		defer func() { _ = conn.Close() }()

		for {
			kind, data, err := conn.Read(r.Context())
			if err != nil {
				return
			}

			_ = conn.Write(r.Context(), kind, data)
		}
	}))
	t.Cleanup(srv.Close)

	conn := dial(t, "ws"+strings.TrimPrefix(srv.URL, "http"), websocket.Options{
		Subprotocols: []string{"call.v1", "a-token"},
	})
	assert.Equal(t, []string{"call.v1", "a-token"}, <-offered)
	assert.Equal(t, "call.v1", conn.Subprotocol())

	require.NoError(t, conn.Write(t.Context(), websocket.Binary, []byte("sound")))
	kind, data, err := conn.Read(t.Context())
	require.NoError(t, err)
	assert.Equal(t, websocket.Binary, kind)
	assert.Equal(t, "sound", string(data))

	require.NoError(t, conn.Write(t.Context(), websocket.Text, []byte("longer than allowed")))
	_, _, err = conn.Read(t.Context())
	require.Error(t, err)
}
