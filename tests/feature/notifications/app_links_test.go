package notifications_test

import (
	"testing"

	fhttp "github.com/dimmihq/dimmi/framework/http"

	"github.com/dimmihq/dimmi/tests"
)

func TestAppLinks(t *testing.T) {
	t.Parallel()
	const apple, google = "/.well-known/apple-app-site-association", "/.well-known/assetlinks.json"

	t.Run("lets the app open links to conversations and tickets", func(t *testing.T) {
		t.Parallel()
		client := tests.New(t, tests.WithEnv(
			"DIMMI_PHONE_PUSH__APPLE__TEAM_ID=TEAM123456", "DIMMI_PHONE_PUSH__GOOGLE__CERTIFICATES=AA:BB,CC:DD",
		)).Client()
		client.GetJSON(apple).AssertOK().
			AssertJSONPath("applinks.details.0.appIDs.0", "TEAM123456.com.trydimmi.app").
			AssertJSONPath("applinks.details.0.components.0./", "/d/*/conv_*")
		client.GetJSON(google).AssertOK().
			AssertJSONPath("0.target.package_name", "com.trydimmi.app").
			AssertJSONPath("0.target.sha256_cert_fingerprints.1", "CC:DD")
	})

	t.Run("says nothing on a server that doesn't publish the app", func(t *testing.T) {
		t.Parallel()
		client := tests.New(t).Client()
		client.GetJSON(apple).AssertStatus(fhttp.StatusNotFound)
		client.GetJSON(google).AssertStatus(fhttp.StatusNotFound)
	})
}
