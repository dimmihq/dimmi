//go:build cloud

package ai_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/ai/voicecalls"
	"github.com/dimmihq/dimmi/app/drivers/voice/fake"
	"github.com/dimmihq/dimmi/tests"
)

func TestCallsNeedACard(t *testing.T) {
	billed := tests.WithEnv(
		"DIMMI_BILLING__PAYSTACK__SECRET_KEY=sk_test_billing", "DIMMI_BILLING__PAYSTACK__WEBHOOK_SECRET=whsec_test_billing",
	)
	settings := func(d *callDesk) (available, needsCard string) {
		res := d.d.Owner.GetJSON("/api/v1/widget-settings").AssertOK()
		return res.String("data.0.calls_available"), res.String("data.0.calls_need_card")
	}
	config := func(d *callDesk, offered bool) {
		d.d.TC.Client().GetJSON("/widget/v1/apps/"+d.widget+"/config").AssertOK().
			AssertJSONPath("data.features.calls", offered)
	}

	t.Run("hidden and refused until a card is saved, even where they were on", func(t *testing.T) {
		d := newCallDesk(t, billed)
		available, needsCard := settings(d)
		assert.Equal(t, "false", available)
		assert.Equal(t, "true", needsCard)
		config(d, false)
		d.visitor.PostJSON("/widget/v1/calls", testkit.JSON{}).AssertStatus(503)

		d.operator(`INSERT INTO billing_payment_methods (workspace_id, gateway, token_encrypted, fingerprint, email, currency)
			VALUES ($1, 'paystack', '\x00', 'card', 'owner@example.com', 'USD')`, d.d.TC.Workspace.Workspace.ID)
		d.setCalls(testkit.JSON{"calls_voice": "warm"}).AssertOK() // Drops the config kept in memory for a minute.
		available, needsCard = settings(d)
		assert.Equal(t, "true", available)
		assert.Equal(t, "false", needsCard)
		config(d, true)
		d.visitor.PostJSON("/widget/v1/calls", testkit.JSON{}).AssertCreated()
	})

	t.Run("never on the workspace's own key", func(t *testing.T) {
		d := newCallDesk(t, billed, tests.Before(func(a *app.App) {
			a.CallLines = voicecalls.Shared{Line: voicecalls.Line{Voice: fake.New(), Scribe: fake.Scribe{}, Own: true}}
		}))
		available, needsCard := settings(d)
		assert.Equal(t, "true", available)
		assert.Equal(t, "false", needsCard)
		config(d, true)
		d.visitor.PostJSON("/widget/v1/calls", testkit.JSON{}).AssertCreated()
	})
}
