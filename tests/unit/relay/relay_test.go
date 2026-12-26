package relay_test

import (
	"encoding/json"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/clock"
	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/relay"
)

/*
TestSharedSecret checks a credential against one made with openssl:
printf '1767226500:dimmi' | openssl dgst -sha1 -hmac s3cret -binary | base64.
*/
func TestSharedSecret(t *testing.T) {
	t.Parallel()
	r := &relay.SharedSecret{
		URLs: []string{"turn:relay.example.com"}, Secret: "s3cret",
		Clock: clock.NewFake(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
	}
	servers, err := r.Servers(t.Context(), 15*time.Minute)
	require.NoError(t, err)
	//nolint:gosec // The credential is made from the test secret above.
	assert.Equal(t, []contracts.IceServer{{
		URLs: []string{"turn:relay.example.com"}, Username: "1767226500:dimmi",
		Credential: "DwRFSJjZEbEcdn4DNJcO6UvxLTM=",
	}}, servers)
}

func TestCloudflare(t *testing.T) {
	t.Parallel()
	status := fhttp.StatusCreated
	address := testkit.Serve(t, fhttp.HandlerFunc(func(w fhttp.ResponseWriter, r *fhttp.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		assert.Equal(t, "/turn/keys/key1/credentials/generate-ice-servers", r.URL.Path)
		assert.Equal(t, "Bearer secret", r.Header.Get("Authorization"))
		assert.InDelta(t, 900, body["ttl"], 0)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"iceServers":[{"urls":["turn:turn.example.com"],"username":"u","credential":"c"}]}`))
	}))
	client, err := httpclient.New(httpclient.Config{AllowPrivateNetworks: true})
	require.NoError(t, err)
	r := &relay.Cloudflare{KeyID: "key1", APIToken: "secret", Address: address, HTTP: client}

	servers, err := r.Servers(t.Context(), 15*time.Minute)
	require.NoError(t, err)
	assert.Equal(t, []contracts.IceServer{{
		URLs: []string{"turn:turn.example.com"}, Username: "u", Credential: "c",
	}}, servers)

	status = fhttp.StatusForbidden
	_, err = r.Servers(t.Context(), 15*time.Minute)
	require.Error(t, err)
}

/*
TestCloudflareAsksAgainWhenAnAnswerHangs proves one request that hangs
or fails doesn't cost the call.
*/
func TestCloudflareAsksAgainWhenAnAnswerHangs(t *testing.T) {
	t.Parallel()

	var asked atomic.Int32
	address := testkit.Serve(t, fhttp.HandlerFunc(func(w fhttp.ResponseWriter, r *fhttp.Request) {
		switch asked.Add(1) {
		case 1:
			_, _ = io.Copy(io.Discard, r.Body)
			<-r.Context().Done()
		case 2:
			w.WriteHeader(fhttp.StatusBadGateway)
		default:
			w.WriteHeader(fhttp.StatusCreated)
			_, _ = w.Write([]byte(`{"iceServers":[{"urls":["turn:turn.example.com"],"username":"u","credential":"c"}]}`))
		}
	}))
	client, err := httpclient.New(httpclient.Config{AllowPrivateNetworks: true})
	require.NoError(t, err)
	r := &relay.Cloudflare{
		KeyID: "key1", APIToken: "secret", Address: address, Wait: 200 * time.Millisecond, HTTP: client,
	}

	servers, err := r.Servers(t.Context(), 15*time.Minute)
	require.NoError(t, err)
	assert.Len(t, servers, 1)
	assert.Equal(t, int32(3), asked.Load())
}
