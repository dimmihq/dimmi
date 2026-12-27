package notifications_test

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/httpclient/httpclienttest"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/integrations/phonepush"
	"github.com/dimmihq/dimmi/tests"
)

const phoneEndpoint = "https://trydimmi.com/push/v1/sealed-phone"

/*
phone registers the owner's phone for the purpose.
*/
func (d *desk) phone(endpoint, purpose string) *testkit.Response {
	d.t.Helper()
	k := testkit.BrowserPushKeys(d.t)
	return d.Owner.PostJSON("/api/v1/push-subscriptions", testkit.JSON{
		"endpoint": endpoint, "keys": testkit.JSON{"p256dh": k.P256dh, "auth": k.Auth}, "purpose": purpose,
	})
}

func TestPhonePush(t *testing.T) {
	t.Parallel()

	t.Run("pushes to a phone through dimmi's relay, small enough to pass on", func(t *testing.T) {
		t.Parallel()
		d := newDesk(t)
		api := httpclienttest.New(d.TC.App.HTTP).
			Stub("https://trydimmi.com/push/v1/*", httpclient.Response{Status: fhttp.StatusCreated})
		d.Owner.GetJSON("/api/v1/push-config").AssertOK().
			AssertJSONPath("data.phone_relay_url", "https://trydimmi.com")
		d.phone(phoneEndpoint, "notifications").AssertCreated().AssertJSONPath("data.platform", "dimmi")
		d.phone(phoneEndpoint+"-call", "calls").AssertCreated()

		d.visitor().start(strings.Repeat("My invoice is wrong. ", 40))
		d.TC.DrainLater()

		require.Len(t, api.Sent(), 1)
		sent := api.Sent()[0]
		assert.Equal(t, phoneEndpoint, sent.URL.String())
		assert.LessOrEqual(t, len(sent.Body), phonepush.MaxBody)
	})

	t.Run("shows a phone once and forgets both of its subscriptions", func(t *testing.T) {
		t.Parallel()
		d := newDesk(t)
		d.phone(phoneEndpoint, "notifications").AssertCreated()
		d.phone(phoneEndpoint+"-call", "calls").AssertCreated()
		list := d.Owner.GetJSON("/api/v1/push-subscriptions").AssertOK()
		assert.Equal(t, "1", list.String("data.#"))

		d.Owner.Delete("/api/v1/push-subscriptions/" + list.String("data.0.id")).AssertNoContent()
		d.TC.Table("push_subscriptions").AssertCount(0, nil)
	})

	t.Run("keeps only the newest address of a phone for each purpose", func(t *testing.T) {
		t.Parallel()
		d := newDesk(t)
		d.phone(phoneEndpoint, "notifications").AssertCreated()
		d.phone(phoneEndpoint+"-call", "calls").AssertCreated()
		d.phone(phoneEndpoint+"-again", "notifications").AssertCreated()

		table := d.TC.Table("push_subscriptions")
		table.AssertCount(1, testkit.Row{"purpose": "calls"})
		table.AssertCount(1, testkit.Row{"purpose": "notifications"})
		table.AssertCount(1, testkit.Row{"endpoint": phoneEndpoint + "-again"})
	})

	t.Run("refuses a browser that asks for calls", func(t *testing.T) {
		t.Parallel()
		newDesk(t).phone(pushEndpoint, "calls").AssertStatus(fhttp.StatusUnprocessableEntity)
	})
}

func TestPhonePushRelay(t *testing.T) {
	t.Parallel()

	token := strings.Repeat("ab12", 16)
	relay := func(t *testing.T) (*tests.TestCase, *httpclienttest.Fake) {
		t.Helper()
		tc := tests.New(t, tests.WithEnv(
			"DIMMI_PHONE_PUSH__APPLE__KEY="+testkit.SigningKeyPEM(t), "DIMMI_PHONE_PUSH__APPLE__KEY_ID=KEY1234567",
			"DIMMI_PHONE_PUSH__APPLE__TEAM_ID=TEAM123456",
		))
		return tc, httpclienttest.New(tc.App.HTTP).PreventStrayRequests()
	}
	register := func(t *testing.T, tc *tests.TestCase, kind string) string {
		t.Helper()
		endpoint := tc.Client().PostJSON("/push/v1/phones", testkit.JSON{"kind": kind, "token": token}).
			AssertCreated().String("endpoint")
		assert.NotContains(t, endpoint, token)
		_, address, ok := strings.Cut(endpoint, phonepush.Path)
		require.True(t, ok)
		return phonepush.Path + address
	}
	push := func(tc *tests.TestCase, path, body string) *testkit.Response {
		return tc.Client().WithHeader("Content-Encoding", "aes128gcm").WithHeader("TTL", "60").
			WithHeader("Topic", "about-this").Send(fhttp.MethodPost, path, body)
	}

	t.Run("passes an encrypted push on to Apple", func(t *testing.T) {
		t.Parallel()
		tc, api := relay(t)
		api.Stub("https://api.push.apple.com/3/device/*", httpclient.Response{Status: fhttp.StatusOK})
		push(tc, register(t, tc, "apple"), "secret").AssertCreated()

		require.Len(t, api.Sent(), 1)
		sent := api.Sent()[0]
		assert.Equal(t, "/3/device/"+token, sent.URL.Path)
		assert.Equal(t, "com.trydimmi.app", sent.Header.Get("apns-topic"))
		assert.Equal(t, "about-this", sent.Header.Get("apns-collapse-id"))
		var body struct {
			Dimmi string `json:"dimmi"`
			APS   struct {
				Mutable int `json:"mutable-content"` //nolint:tagliatelle // Apple's own field name.
			} `json:"aps"`
		}
		require.NoError(t, json.Unmarshal(sent.Body, &body))
		assert.Equal(t, base64.StdEncoding.EncodeToString([]byte("secret")), body.Dimmi)
		assert.Equal(t, 1, body.APS.Mutable)
	})

	t.Run("rings on the calling token and keeps nothing for later", func(t *testing.T) {
		t.Parallel()
		tc, api := relay(t)
		api.Stub("https://api.push.apple.com/3/device/*", httpclient.Response{Status: fhttp.StatusOK})
		push(tc, register(t, tc, "apple_call"), "ring").AssertCreated()

		sent := api.Sent()[0]
		assert.Equal(t, "voip", sent.Header.Get("apns-push-type"))
		assert.Equal(t, "com.trydimmi.app.voip", sent.Header.Get("apns-topic"))
		assert.Equal(t, "0", sent.Header.Get("apns-expiration"))
	})

	t.Run("says when a phone is gone, busy or never came from here", func(t *testing.T) {
		t.Parallel()
		tc, api := relay(t)
		path := register(t, tc, "apple")
		api.StubSequence("https://api.push.apple.com/3/device/*",
			httpclient.Response{Status: fhttp.StatusGone, Body: []byte(`{"reason":"Unregistered"}`)},
			httpclient.Response{Status: fhttp.StatusTooManyRequests},
			httpclient.Response{Status: fhttp.StatusForbidden, Body: []byte(`{"reason":"InvalidProviderToken"}`)})
		push(tc, path, "x").AssertNotFound()
		push(tc, path, "x").AssertStatus(fhttp.StatusTooManyRequests)
		push(tc, path, "x").AssertStatus(fhttp.StatusBadGateway)
		push(tc, "/push/v1/made-up", "x").AssertNotFound()
		push(tc, path, strings.Repeat("x", phonepush.MaxBody+1)).AssertStatus(fhttp.StatusRequestEntityTooLarge)
	})

	t.Run("reaches no phone without keys", func(t *testing.T) {
		t.Parallel()
		tests.New(t).Client().PostJSON("/push/v1/phones", testkit.JSON{"kind": "apple", "token": token}).
			AssertStatus(fhttp.StatusServiceUnavailable).AssertJSONPath("code", "phone_push_unavailable")
	})
}
