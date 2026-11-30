//go:build cloud

package billing_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/mail"
	"github.com/dimmihq/dimmi/framework/testkit"

	appmail "github.com/dimmihq/dimmi/app/mail"
)

func TestBillingIsDashboardOnly(t *testing.T) {
	t.Parallel()

	tc, _ := newBillingCase(t)
	token := tc.ActingAsToken(tc.Workspace.Owner, "billing:read", "billing:write")

	token.GetJSON("/api/v1/billing").AssertStatus(403).AssertJSONPath("code", "first_party_only")
	token.GetJSON("/api/v1/billing/usage").AssertStatus(403)
	token.PostJSON("/api/v1/billing/card-checks", map[string]any{}).AssertStatus(403)
	tc.ActingAsOwner().GetJSON("/api/v1/billing").AssertOK()
}

func TestCardGate(t *testing.T) {
	t.Parallel()

	t.Run("closes the dashboard past the free conversations and opens it once a card is added", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		owner := tc.ActingAsOwner()
		token := tc.ActingAsToken(tc.Workspace.Owner, "conversations:read")
		outbox := tc.Mail()
		seedOctober(t, tc, owner, 150)
		tc.Clock.Freeze(time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC))

		closed, err := tc.App.Billing.GateCards(t.Context())
		require.NoError(t, err)
		assert.Equal(t, 1, closed)
		closed, err = tc.App.Billing.GateCards(t.Context())
		require.NoError(t, err)
		assert.Equal(t, 0, closed, "a workspace already asked is not asked again")
		tc.Drain()
		mail.AssertSent(t, outbox, func(m appmail.BillingCardRequiredMail) bool { return m.Workspace != "" })

		owner.GetJSON("/api/v1/tags").AssertStatus(402).AssertJSONPath("code", "card_required")
		owner.PostJSON("/api/v1/tags", testkit.JSON{"name": "vip"}).AssertStatus(402)
		owner.GetJSON("/api/v1/billing").AssertOK().AssertJSONPath("data.status", "free")
		owner.GetJSON("/api/v1/workspace").AssertOK()
		owner.GetJSON("/api/v1/me").AssertOK()
		token.GetJSON("/api/v1/tags").AssertOK()

		owner.PostJSON("/api/v1/billing/card-checks", map[string]any{}).AssertCreated()
		owner.PostJSON("/api/v1/billing/card-check-confirmations", map[string]any{
			"reference": gateway.lastReference(),
		}).AssertOK().AssertJSONPath("data.card_required_at", nil)
		owner.GetJSON("/api/v1/tags").AssertOK()
	})

	t.Run("leaves a workspace inside its free conversations open", func(t *testing.T) {
		t.Parallel()
		tc, _ := newBillingCase(t)
		owner := tc.ActingAsOwner()
		owner.PatchJSON("/api/v1/billing", map[string]any{"billing_email": "accounts@example.com"}).AssertOK()
		outbox := tc.Mail()
		seedOctober(t, tc, owner, 50)
		tc.Clock.Freeze(time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC))

		for range 2 {
			closed, err := tc.App.Billing.GateCards(t.Context())
			require.NoError(t, err)
			assert.Equal(t, 0, closed)
		}
		tc.Drain()
		owner.GetJSON("/api/v1/tags").AssertOK()

		notices := freeNotices(outbox)
		require.Len(t, notices, 1, "each share is told once a month")
		assert.Equal(t, appmail.BillingFreeUsedMail{
			Name: notices[0].Name, Workspace: tc.Workspace.Workspace.Name, Used: 50, Free: 100,
			BillingURL: notices[0].BillingURL,
		}, notices[0])
		for _, sent := range outbox.Sent() {
			for _, to := range sent.Message.To {
				assert.NotEqual(t, "accounts@example.com", to.Email, "only owners and admins hear about cards")
			}
		}
		owner.GetJSON("/api/v1/billing/usage").AssertOK().AssertJSONPath("data.free_conversations", float64(100))
	})

	t.Run("says the last free conversation is used at 100", func(t *testing.T) {
		t.Parallel()
		tc, _ := newBillingCase(t)
		owner := tc.ActingAsOwner()
		outbox := tc.Mail()
		seedOctober(t, tc, owner, 100)
		tc.Clock.Freeze(time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC))

		closed, err := tc.App.Billing.GateCards(t.Context())
		require.NoError(t, err)
		assert.Equal(t, 0, closed, "the 100th conversation is still free")
		tc.Drain()

		notices := freeNotices(outbox)
		require.Len(t, notices, 1, "only the largest share passed is told")
		assert.Equal(t, int64(100), notices[0].Used)
	})

	t.Run("asks for a card before the first broadcast", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		owner := tc.ActingAsOwner()
		id := owner.PostJSON("/api/v1/broadcasts", testkit.JSON{"name": "News", "channel": "chat"}).
			AssertCreated().String("data.id")

		owner.PostJSON("/api/v1/broadcasts/"+id+"/send", nil).
			AssertStatus(402).AssertJSONPath("code", "card_required")
		owner.GetJSON("/api/v1/tags").AssertStatus(402)

		owner.PostJSON("/api/v1/billing/card-checks", map[string]any{}).AssertCreated()
		owner.PostJSON("/api/v1/billing/card-check-confirmations", map[string]any{
			"reference": gateway.lastReference(),
		}).AssertOK()
		owner.GetJSON("/api/v1/tags").AssertOK()
	})
}

/*
freeNotices returns the free conversation notices sent.
*/
func freeNotices(outbox *mail.Fake) []appmail.BillingFreeUsedMail {
	var out []appmail.BillingFreeUsedMail

	for _, sent := range outbox.Sent() {
		if notice, ok := sent.Mailable.(appmail.BillingFreeUsedMail); ok {
			out = append(out, notice)
		}
	}

	return out
}
