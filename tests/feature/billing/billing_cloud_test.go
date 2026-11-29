//go:build cloud

package billing_test

import (
	"encoding/json"
	"io"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient/httpclienttest"

	"github.com/dimmihq/dimmi/app/drivers/billing/paystack"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/database/factories"
	"github.com/dimmihq/dimmi/tests"
)

const webhookSecret = "whsec_test_billing"

/*
fakePaystack answers the parts of Paystack's API billing calls, and
records what it was asked.
*/
type fakePaystack struct {
	mu         sync.Mutex
	initialize []map[string]any
	refunds    []string
	charges    []map[string]any
	status     string
	reusable   bool
	declines   map[string]bool
}

func (f *fakePaystack) serve(w fhttp.ResponseWriter, r *fhttp.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if r.Header.Get("Authorization") != "Bearer sk_test_billing" {
		w.WriteHeader(fhttp.StatusUnauthorized)
		return
	}

	write := func(data any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"status": true, "message": "ok", "data": data})
	}

	switch {
	case r.Method == fhttp.MethodPost && r.URL.Path == "/transaction/initialize":
		var body map[string]any
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		f.initialize = append(f.initialize, body)
		write(map[string]any{
			"authorization_url": "https://checkout.paystack.com/abc", "access_code": "ac_test", "reference": body["reference"],
		})
	case r.Method == fhttp.MethodGet && strings.HasPrefix(r.URL.Path, "/transaction/verify/"):
		reference := strings.TrimPrefix(r.URL.Path, "/transaction/verify/")
		started := f.started(reference)
		write(map[string]any{
			"reference": reference, "status": f.status, "amount": started["amount"], "currency": started["currency"],
			"gateway_response": "Approved", "paid_at": "2026-12-01T10:00:00Z", "metadata": started["metadata"],
			"customer": map[string]any{"customer_code": "CUS_test", "email": started["email"]},
			"authorization": map[string]any{
				"authorization_code": "AUTH_" + reference, "signature": "SIG_" + reference,
				"last4": reference[len(reference)-4:], "exp_month": "12",
				"exp_year": "2030", "brand": "visa", "bank": "TEST BANK", "country_code": "NG",
				"reusable": f.reusable, "channel": "card",
			},
		})
	case r.Method == fhttp.MethodPost && r.URL.Path == "/transaction/charge_authorization":
		var body map[string]any
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		f.charges = append(f.charges, body)
		token, _ := body["authorization_code"].(string)
		status, response := "success", "Approved"
		if f.declines[token] {
			status, response = "failed", "Declined"
		}
		write(map[string]any{
			"reference": body["reference"], "status": status, "amount": body["amount"], "currency": body["currency"],
			"gateway_response": response, "paid_at": "2026-11-01T02:00:05Z",
		})
	case r.Method == fhttp.MethodPost && r.URL.Path == "/refund":
		var body map[string]any
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		reference, _ := body["transaction"].(string)
		f.refunds = append(f.refunds, reference)
		write(map[string]any{"status": "pending"})
	default:
		w.WriteHeader(fhttp.StatusNotFound)
	}
}

func (f *fakePaystack) started(reference string) map[string]any {
	for _, body := range f.initialize {
		if body["reference"] == reference {
			return body
		}
	}

	return map[string]any{}
}

func (f *fakePaystack) lastReference() string {
	f.mu.Lock()
	defer f.mu.Unlock()

	reference, _ := f.initialize[len(f.initialize)-1]["reference"].(string)

	return reference
}

func (f *fakePaystack) refundCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return len(f.refunds)
}

func newBillingCase(t *testing.T) (*tests.TestCase, *fakePaystack) {
	t.Helper()

	tc := tests.New(t, tests.WithEnv(
		"DIMMI_BILLING__PAYSTACK__SECRET_KEY=sk_test_billing",
		"DIMMI_BILLING__PAYSTACK__WEBHOOK_SECRET="+webhookSecret,
	))
	gateway := &fakePaystack{status: "success", reusable: true, declines: map[string]bool{}}
	httpclienttest.New(tc.App.HTTP).Serve("https://api.paystack.co/*", fhttp.HandlerFunc(gateway.serve))

	return tc, gateway
}

func TestCardCheck(t *testing.T) {
	t.Parallel()

	t.Run("saves the card, refunds the check, and does it once", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		owner := tc.ActingAsOwner()

		owner.GetJSON("/api/v1/billing").AssertOK().
			AssertJSONPath("data.currency", "USD").
			AssertJSONPath("data.price_book", "2026-12").
			AssertJSONPath("data.status", "free")

		owner.PostJSON("/api/v1/billing/card-checks", map[string]any{}).AssertCreated().
			AssertJSONPath("data.url", "https://checkout.paystack.com/abc").
			AssertJSONPath("data.gateway", "paystack").
			AssertJSONPath("data.client_token", "ac_test")

		started := gateway.initialize[0]
		assert.InDelta(t, 200, started["amount"], 0)
		assert.Equal(t, "USD", started["currency"])
		assert.Equal(t, []any{"card"}, started["channels"])

		reference := gateway.lastReference()
		owner.PostJSON("/api/v1/billing/card-check-confirmations", map[string]any{"reference": reference}).
			AssertOK().
			AssertJSONPath("data.status", "card_on_file").
			AssertJSONPath("data.cards.0.last4", reference[len(reference)-4:]).
			AssertJSONPath("data.cards.0.is_default", true).
			AssertJSONMissing("data.cards.0.token")

		tc.Table("billing_charges").AssertCount(1, map[string]any{
			"reference": reference, "status": "succeeded", "refund_status": "pending",
		})
		tc.Table("billing_accounts").AssertCount(1, map[string]any{"gateway_customer_id": "CUS_test"})
		assert.Equal(t, 1, gateway.refundCount())

		owner.PostJSON("/api/v1/billing/card-check-confirmations", map[string]any{"reference": reference}).AssertOK()
		assert.Equal(t, 1, gateway.refundCount(), "a finished check is not refunded twice")
		tc.Table("billing_payment_methods").AssertCount(1)
	})

	t.Run("checks the card in naira once the workspace bills in naira", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		owner := tc.ActingAsOwner()

		owner.PatchJSON("/api/v1/billing", map[string]any{"currency": "NGN"}).AssertOK().
			AssertJSONPath("data.currency", "NGN")
		owner.PatchJSON("/api/v1/billing", map[string]any{"currency": "EUR"}).AssertValidationError("currency")

		owner.PostJSON("/api/v1/billing/card-checks", map[string]any{}).AssertCreated()
		assert.InDelta(t, 10000, gateway.initialize[0]["amount"], 0)
		assert.Equal(t, "NGN", gateway.initialize[0]["currency"])
	})

	t.Run("keeps invoice details, and sends receipts to the teammate once the email is cleared", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		owner := tc.ActingAsOwner()

		owner.PatchJSON("/api/v1/billing", map[string]any{
			"billing_email": "billing@acme.example", "legal_name": "Acme Ltd", "address": "1 Way\nLagos",
			"country": "NG", "tax_id": "TIN-1",
		}).AssertOK().
			AssertJSONPath("data.billing_email", "billing@acme.example").
			AssertJSONPath("data.legal_name", "Acme Ltd").
			AssertJSONPath("data.country", "NG").
			AssertJSONPath("data.currency", "USD")
		owner.PatchJSON("/api/v1/billing", map[string]any{"country": "ng"}).
			AssertStatus(fhttp.StatusUnprocessableEntity).AssertJSONPath("code", "billing_country_invalid")
		owner.PatchJSON("/api/v1/billing", map[string]any{"billing_email": "not an email"}).
			AssertStatus(fhttp.StatusUnprocessableEntity).AssertJSONPath("code", "billing_email_invalid")

		owner.PostJSON("/api/v1/billing/card-checks", map[string]any{}).AssertCreated()
		assert.Equal(t, "billing@acme.example", gateway.initialize[0]["email"])

		owner.PatchJSON("/api/v1/billing", map[string]any{"billing_email": ""}).AssertOK().
			AssertJSONPath("data.billing_email", nil).
			AssertJSONPath("data.legal_name", "Acme Ltd")
	})

	t.Run("keeps several cards, charges the default first, and never drops the last", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		owner := tc.ActingAsOwner()
		save := func() {
			owner.PostJSON("/api/v1/billing/card-checks", map[string]any{}).AssertCreated()
			owner.PostJSON("/api/v1/billing/card-check-confirmations", map[string]any{
				"reference": gateway.lastReference(),
			}).AssertOK()
		}

		save()
		save()
		account := owner.GetJSON("/api/v1/billing").AssertOK()
		older, newer := account.String("data.cards.1.id"), account.String("data.cards.0.id")
		account.AssertJSONPath("data.cards.0.is_default", true).AssertJSONPath("data.cards.1.is_default", false)

		owner.PatchJSON("/api/v1/billing/cards/"+older, map[string]any{"is_default": true}).AssertOK().
			AssertJSONPath("data.cards.0.id", older).
			AssertJSONPath("data.cards.0.is_default", true).
			AssertJSONPath("data.cards.1.is_default", false)

		owner.Delete("/api/v1/billing/cards/"+older).AssertOK().
			AssertJSONPath("data.cards.0.id", newer).
			AssertJSONPath("data.cards.0.is_default", true)
		owner.Delete("/api/v1/billing/cards/"+newer).
			AssertStatus(fhttp.StatusUnprocessableEntity).AssertJSONPath("code", "billing_last_card")
		owner.Delete("/api/v1/billing/cards/bpm_unknown").AssertNotFound()
	})

	t.Run("refunds a card that cannot be charged again and keeps nothing", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		gateway.reusable = false
		owner := tc.ActingAsOwner()

		owner.PostJSON("/api/v1/billing/card-checks", map[string]any{}).AssertCreated()
		owner.PostJSON("/api/v1/billing/card-check-confirmations", map[string]any{
			"reference": gateway.lastReference(),
		}).AssertStatus(fhttp.StatusUnprocessableEntity).AssertJSONPath("code", "billing_card_not_reusable")

		tc.Table("billing_payment_methods").AssertCount(0)
		assert.Equal(t, 1, gateway.refundCount())
	})

	t.Run("records a failed check without saving a card", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		gateway.status = "failed"
		owner := tc.ActingAsOwner()

		owner.PostJSON("/api/v1/billing/card-checks", map[string]any{}).AssertCreated()
		owner.PostJSON("/api/v1/billing/card-check-confirmations", map[string]any{
			"reference": gateway.lastReference(),
		}).AssertOK().AssertJSONPath("data.status", "free")

		tc.Table("billing_charges").AssertCount(1, map[string]any{"status": "failed"})
		assert.Equal(t, 0, gateway.refundCount())
	})

	t.Run("is for those who manage billing", func(t *testing.T) {
		t.Parallel()
		tc, _ := newBillingCase(t)
		user := tc.CreateUser()
		_, err := factories.Member(t.Context(), tc.App, factories.Membership{
			Workspace: tc.Workspace.Workspace, User: user, Role: enums.RoleMember,
		})
		require.NoError(t, err)

		tc.ActingAs(user).GetJSON("/api/v1/billing").AssertForbidden()
		tc.ActingAs(user).PostJSON("/api/v1/billing/card-checks", map[string]any{}).AssertForbidden()
	})
}

func TestBillingWebhook(t *testing.T) {
	t.Parallel()

	t.Run("finishes a card check from a signed event, once, and refuses an unsigned one", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		tc.ActingAsOwner().PostJSON("/api/v1/billing/card-checks", map[string]any{}).AssertCreated()
		reference := gateway.lastReference()

		raw, err := json.Marshal(map[string]any{
			"event": "charge.success",
			"data": map[string]any{
				"id": 4099, "reference": reference, "status": "success",
				"metadata": gateway.initialize[0]["metadata"],
			},
		})
		require.NoError(t, err)

		send := func(signature string) {
			tc.Client().WithHeader("Content-Type", "application/json").
				WithHeader(paystack.SignatureHeader, signature).Send("POST", "/webhooks/billing", raw).AssertOK()
		}

		tc.Client().WithHeader(paystack.SignatureHeader, "t=1,v1=bad").Send("POST", "/webhooks/billing", raw).
			AssertUnauthorized()

		send(paystack.Sign(webhookSecret, tc.Clock.Now(), raw))
		send(paystack.Sign(webhookSecret, tc.Clock.Now(), raw))
		tc.Drain()

		tc.Table("billing_gateway_events").AssertCount(1, map[string]any{"status": "processed"})
		tc.Table("billing_payment_methods").AssertCount(1)
		tc.Table("billing_accounts").AssertCount(1, map[string]any{"status": "card_on_file"})
		assert.Equal(t, 1, gateway.refundCount())
	})

	t.Run("records a refund the gateway finished", func(t *testing.T) {
		t.Parallel()
		tc, gateway := newBillingCase(t)
		owner := tc.ActingAsOwner()
		owner.PostJSON("/api/v1/billing/card-checks", map[string]any{}).AssertCreated()
		reference := gateway.lastReference()
		owner.PostJSON("/api/v1/billing/card-check-confirmations", map[string]any{"reference": reference}).AssertOK()

		raw, err := json.Marshal(map[string]any{
			"event": "refund.processed",
			"data":  map[string]any{"id": 77, "status": "processed", "transaction_reference": reference},
		})
		require.NoError(t, err)

		tc.Client().WithHeader(paystack.SignatureHeader, paystack.Sign(webhookSecret, tc.Clock.Now(), raw)).
			Send("POST", "/webhooks/billing", raw).AssertOK()
		tc.Drain()

		tc.Table("billing_charges").AssertCount(1, map[string]any{"reference": reference, "refund_status": "processed"})
	})
}
