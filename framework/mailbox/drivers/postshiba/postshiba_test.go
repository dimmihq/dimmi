package postshiba_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/cache"
	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/config"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/httpclient/httpclienttest"
	"github.com/dimmihq/dimmi/framework/mailbox"
	"github.com/dimmihq/dimmi/framework/mailbox/drivers/postshiba"
	"github.com/dimmihq/dimmi/framework/mailbox/drivers/postshiba/wire"
	"github.com/dimmihq/dimmi/framework/mailbox/drivertest"
	"github.com/dimmihq/dimmi/framework/testkit"
)

const (
	api    = "https://app.postshiba.test"
	box    = "PqRzMn"
	secret = "hook-secret"
	apiKey = "full-key"
)

func now() time.Time {
	return time.Unix(1_800_000_000, 0)
}

type fixture struct {
	source *postshiba.Source
	fake   *httpclienttest.Fake
}

func newFixture(t *testing.T) fixture {
	t.Helper()

	store, err := cache.Open(testkit.NewValkey(t), cache.Options{Keyspace: "cache"})
	require.NoError(t, err)
	t.Cleanup(store.Close)

	client, err := httpclient.New(httpclient.Config{AllowFakes: true})
	require.NoError(t, err)
	fake := httpclienttest.New(client).PreventStrayRequests()

	source := postshiba.New(client, clock.NewFake(now()), mailbox.NewReplays(store), postshiba.Options{
		WebhookSecret: secret, APIKey: apiKey, APIEndpoint: api, MaxWebhookBytes: 1 << 16, MaxMessageBytes: 1 << 20,
	})

	return fixture{source: source, fake: fake}
}

func (f fixture) stubRaw(t *testing.T, id string, raw []byte) {
	t.Helper()

	text := string(raw)
	body, err := json.Marshal(wire.Message{ID: id, Address: box, Raw: &text})
	require.NoError(t, err)

	f.fake.Stub("GET "+api+wire.MessagePath(box, id), httpclient.Response{Status: http.StatusOK, Body: body})
}

func postBody(t *testing.T, d drivertest.Delivery) []byte {
	t.Helper()

	rcpt, err := json.Marshal(d.Recipients)
	require.NoError(t, err)

	post := wire.Post{ID: d.ID, Address: box, To: d.Recipients[0]}
	post.Envelope.MailFrom = d.EnvelopeFrom
	post.Envelope.RcptTo = rcpt
	post.Authentication = json.RawMessage(`{"spf":{"result":"pass","domain":"example.com"},` +
		`"dkim":[{"result":"fail"},{"result":"pass"}],"dmarc":{"result":"pass"}}`)

	body, err := json.Marshal(post)
	require.NoError(t, err)

	return body
}

func signed(key string, at time.Time, body []byte) drivertest.Post {
	timestamp := strconv.FormatInt(at.Unix(), 10)

	return drivertest.Post{
		Header: http.Header{
			"X-Capsule-Timestamp": {timestamp},
			"X-Capsule-Signature": {postshiba.Sign(key, timestamp, body)},
		},
		Body: body,
	}
}

func newHarness(t *testing.T) drivertest.Harness {
	t.Helper()

	f := newFixture(t)

	return drivertest.Harness{
		Source:   f.source,
		MaxBytes: 1 << 20,
		Keyed:    true,
		Payload: func(t *testing.T, d drivertest.Delivery) drivertest.Post {
			t.Helper()

			f.stubRaw(t, d.ID, d.Raw)

			return signed(secret, now(), postBody(t, d))
		},
		Forged: func(t *testing.T, d drivertest.Delivery) drivertest.Post {
			t.Helper()

			return signed("someone-else", now(), postBody(t, d))
		},
		Junk: func(t *testing.T) drivertest.Post {
			t.Helper()

			return signed(secret, now(), []byte("hello"))
		},
	}
}

func TestSource(t *testing.T) {
	t.Parallel()

	drivertest.Run(t, newHarness)
}

func TestDelivery(t *testing.T) {
	t.Parallel()

	t.Run("fetches the raw message with the api key and reads PostShiba's verdicts", func(t *testing.T) {
		t.Parallel()
		f := newFixture(t)
		d := drivertest.NewDelivery()
		f.stubRaw(t, d.ID, d.Raw)

		env, err := f.source.Receive(t.Context(), signed(secret, now(), postBody(t, d)).Delivery())
		require.NoError(t, err)

		f.fake.AssertSent(t, func(req httpclienttest.SentRequest) bool {
			return req.Header.Get("Authorization") == "Bearer "+apiKey
		})
		assert.Equal(t, mailbox.Verdicts{
			SPF: mailbox.VerdictPass, DKIM: mailbox.VerdictPass, DMARC: mailbox.VerdictPass,
		}, env.Verdicts, "any passing DKIM signature passes")
	})

	t.Run("refuses a post signed too long ago", func(t *testing.T) {
		t.Parallel()
		f := newFixture(t)
		d := drivertest.NewDelivery()

		_, err := f.source.Receive(t.Context(), signed(secret, now().Add(-time.Hour), postBody(t, d)).Delivery())

		require.ErrorIs(t, err, mailbox.ErrRejected)
		assert.Equal(t, http.StatusUnauthorized, mailbox.Status(f.source, err))
	})

	t.Run("names the key when PostShiba withholds the raw message", func(t *testing.T) {
		t.Parallel()
		f := newFixture(t)
		d := drivertest.NewDelivery()
		withheld := httpclient.Response{Status: http.StatusOK, Body: []byte(`{"raw":null}`)}
		f.fake.Stub("GET "+api+wire.MessagePath(box, d.ID), withheld)

		_, err := f.source.Receive(t.Context(), signed(secret, now(), postBody(t, d)).Delivery())

		var misconfigured *mailbox.MisconfiguredError
		require.ErrorAs(t, err, &misconfigured)
		assert.Contains(t, misconfigured.Setting, "api_key")
	})

	t.Run("receives on PostShiba's MX host", func(t *testing.T) {
		t.Parallel()

		assert.Equal(t, []string{"inbound.postshiba.com"}, newFixture(t).source.MXHosts())
	})
}

func TestFactory(t *testing.T) {
	t.Parallel()

	client, err := httpclient.New(httpclient.Config{AllowFakes: true})
	require.NoError(t, err)

	factory := postshiba.Factory(client, clock.System(), nil)

	_, err = factory("postshiba", config.Section{"api_key": apiKey})
	require.ErrorIs(t, err, mailbox.ErrMissingOption)

	_, err = factory("postshiba", config.Section{"webhook_secret": secret})
	require.ErrorIs(t, err, mailbox.ErrMissingOption)
}
