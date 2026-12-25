package auth_test

import (
	"crypto/sha256"
	"encoding/base64"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/database/factories"
	"github.com/dimmihq/dimmi/tests"
)

/*
appSecret is the secret a mobile app keeps while its browser is open.
*/
var appSecret = strings.Repeat("s", 43)

/*
handOver has the browser hand its sign-in to the app with the secret and
returns the address that opens the app.
*/
func handOver(t *testing.T, browser *testkit.Client, secret string) *url.URL {
	t.Helper()

	sum := sha256.Sum256([]byte(secret))
	res := browser.PostJSON("/api/v1/app-sign-ins", testkit.JSON{
		"challenge": base64.RawURLEncoding.EncodeToString(sum[:]), "state": "from-the-app",
	}).AssertCreated()

	to, err := url.Parse(res.String("data.redirect_to"))
	require.NoError(t, err)

	return to
}

/*
withAppCode trades the code in the address for a session, as the app
does.
*/
func withAppCode(tc *tests.TestCase, to *url.URL, secret string) *testkit.Response {
	return tc.Client().PostJSON("/api/v1/sessions", testkit.JSON{
		"grant": "app_code", "token": to.Query().Get("code"), "code_verifier": secret,
	})
}

func TestAppSignIn(t *testing.T) {
	t.Parallel()

	t.Run("signs the app in as the browser's person, once", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t)
		browser := tc.Browser(tc.Client().PostJSON("/api/v1/sessions", login(tc.Owner.Email, factories.Password)))

		to := handOver(t, browser, appSecret)
		assert.Equal(t, "dimmi://sign-in", to.Scheme+"://"+to.Host)
		assert.Equal(t, "from-the-app", to.Query().Get("state"))

		phone := tc.Browser(withAppCode(tc, to, appSecret).AssertCreated().
			AssertJSONPath("data.user.email", tc.Owner.Email))
		phone.GetJSON("/api/v1/me").AssertOK()
		browser.GetJSON("/api/v1/me").AssertOK()

		withAppCode(tc, to, appSecret).AssertStatus(fhttp.StatusUnprocessableEntity).
			AssertJSONPath("code", "invalid_code")
	})

	t.Run("uses the code up when the secret is wrong", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t)
		to := handOver(t, tc.ActingAsOwner(), appSecret)

		withAppCode(tc, to, strings.Repeat("x", 43)).AssertStatus(fhttp.StatusUnprocessableEntity)
		withAppCode(tc, to, appSecret).AssertStatus(fhttp.StatusUnprocessableEntity)
	})

	t.Run("refuses a code after two minutes", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t)
		to := handOver(t, tc.ActingAsOwner(), appSecret)

		tc.Clock.Advance(2 * time.Minute)

		withAppCode(tc, to, appSecret).AssertStatus(fhttp.StatusUnprocessableEntity)
	})

	t.Run("counts as no fresher and lasts no longer than the browser's sign-in", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t)
		browser := tc.Browser(tc.Client().PostJSON("/api/v1/sessions", login(tc.Owner.Email, factories.Password)))
		first := browser.GetJSON("/api/v1/sessions").AssertOK()

		tc.Clock.Advance(24 * time.Hour)
		phone := tc.Browser(withAppCode(tc, handOver(t, browser, appSecret), appSecret).AssertCreated())

		list := phone.GetJSON("/api/v1/sessions").AssertOK()
		for _, field := range []string{"authenticated_at", "expires_at", "auth_method"} {
			assert.Equal(t, first.String("data.0."+field), list.String("data.0."+field))
			assert.Equal(t, first.String("data.0."+field), list.String("data.1."+field))
		}

		phone.GetJSON("/api/v1/user/confirmation").AssertStatus(fhttp.StatusNotFound)
	})

	t.Run("is only for a signed-in browser", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t)

		tc.Client().PostJSON("/api/v1/app-sign-ins", testkit.JSON{
			"challenge": strings.Repeat("c", 43), "state": "s",
		}).AssertStatus(fhttp.StatusUnauthorized)
	})
}
