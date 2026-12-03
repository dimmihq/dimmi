package channels_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient/httpclienttest"

	"github.com/dimmihq/dimmi/tests"
)

func TestWhatsAppSignup(t *testing.T) {
	t.Parallel()

	signupCase := func(t *testing.T) (*tests.TestCase, *fakeGraph) {
		t.Helper()

		tc := tests.New(t, tests.WithEnv(
			"DIMMI_SERVICES__WHATSAPP__APP_ID="+waAppID, "DIMMI_SERVICES__WHATSAPP__APP_SECRET="+waSecret,
			"DIMMI_SERVICES__WHATSAPP__VERIFY_TOKEN="+waVerify,
		))
		graph := &fakeGraph{}
		httpclienttest.New(tc.App.HTTP).Serve("https://graph.facebook.com/*", fhttp.HandlerFunc(graph.serve))

		return tc, graph
	}

	t.Run("follows Meta's steps: registers the number with a PIN and subscribes the app", func(t *testing.T) {
		t.Parallel()
		tc, graph := signupCase(t)

		res := tc.ActingAsOwner().PostJSON("/api/v1/channels/whatsapp/signups", map[string]any{
			"code": "c0de", "waba_id": waShared, "phone_number_id": waNumber, "business_id": "B1",
		}).AssertCreated()

		assert.Equal(t, "Acme Support", res.String("data.verified_name"))
		register := graph.call("POST", waNumber+"/register")
		require.NotNil(t, register)
		assert.Equal(t, "whatsapp", register.Body["messaging_product"])
		assert.Len(t, register.Body["pin"], 6)
		assert.True(t, graph.called("POST", waShared+"/subscribed_apps"))
		assert.False(t, graph.called("GET", "debug_token"), "the account and number come from the signup alone")
	})

	t.Run("does not register a number onboarded from the WhatsApp Business app", func(t *testing.T) {
		t.Parallel()
		tc, graph := signupCase(t)

		tc.ActingAsOwner().PostJSON("/api/v1/channels/whatsapp/signups", map[string]any{
			"code": "c0de", "waba_id": waShared, "phone_number_id": waNumber, "coexistence": true,
		}).AssertCreated()

		assert.False(t, graph.called("POST", waNumber+"/register"))
	})

	t.Run("refuses a signup that does not name the account and number", func(t *testing.T) {
		t.Parallel()
		tc, graph := signupCase(t)

		tc.ActingAsOwner().PostJSON("/api/v1/channels/whatsapp/signups", map[string]any{"code": "c0de"}).
			AssertStatus(fhttp.StatusUnprocessableEntity).AssertJSONPath("code", "whatsapp_signup_incomplete")

		assert.False(t, graph.called("GET", "oauth/access_token"))
	})

	t.Run("fails with Meta's reason when Meta will not register the number", func(t *testing.T) {
		t.Parallel()
		tc, _ := signupCase(t)

		tc.ActingAsOwner().PostJSON("/api/v1/channels/whatsapp/signups", map[string]any{
			"code": "c0de", "waba_id": waShared, "phone_number_id": "PN404",
		}).AssertStatus(fhttp.StatusUnprocessableEntity).AssertJSONPath("code", "whatsapp_number_not_registered")
	})
}
