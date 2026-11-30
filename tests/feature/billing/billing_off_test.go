package billing_test

import (
	"testing"

	"github.com/dimmihq/dimmi/tests"
)

func TestBillingOff(t *testing.T) {
	t.Parallel()

	t.Run("answers that billing is unavailable without a gateway, and takes no events", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t)

		tc.ActingAsOwner().GetJSON("/api/v1/billing").AssertNotFound().
			AssertJSONPath("code", "billing_unavailable")
		tc.Client().Send("POST", "/webhooks/billing", []byte(`{}`)).AssertNotFound()
	})
}
