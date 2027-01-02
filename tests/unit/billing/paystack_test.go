package billing_test

import (
	"encoding/hex"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/hashing"
	fhttp "github.com/dimmihq/dimmi/framework/http"

	"github.com/dimmihq/dimmi/app/billing"
	"github.com/dimmihq/dimmi/app/drivers/billing/paystack"
)

func TestPaystackEvents(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	gateway := paystack.New(nil, paystack.Options{
		URL: "https://api.paystack.co", SecretKey: "sk_test_key", WebhookSecret: "whsec_test",
		Now: func() time.Time { return now },
	})
	body := []byte(`{"event":"charge.success","data":{"id":42,"reference":"cc_ref","status":"success",` +
		`"metadata":{"workspace_id":"ws","kind":"card_check"}}}`)

	t.Run("reads a signed event in the current scheme", func(t *testing.T) {
		t.Parallel()
		header := fhttp.Header{}
		header.Set(paystack.SignatureHeader, paystack.Sign("whsec_test", now, body))

		event, err := gateway.ReadEvent(header, body)
		require.NoError(t, err)
		assert.Equal(t, billing.EventPaymentSucceeded, event.Kind)
		assert.Equal(t, "cc_ref", event.Reference)
		assert.Equal(t, "card_check", event.Metadata["kind"])
		assert.Equal(t, "charge.success:42:success", event.DedupeKey)
	})

	t.Run("refuses a stale, forged or missing signature", func(t *testing.T) {
		t.Parallel()
		for _, signature := range []string{
			paystack.Sign("whsec_test", now.Add(-10*time.Minute), body),
			paystack.Sign("whsec_other", now, body),
			"",
		} {
			header := fhttp.Header{}
			header.Set(paystack.SignatureHeader, signature)
			_, err := gateway.ReadEvent(header, body)
			assert.ErrorIs(t, err, billing.ErrUnsigned)
		}
	})

	t.Run("accepts the legacy signature keyed by the secret key", func(t *testing.T) {
		t.Parallel()
		header := fhttp.Header{}
		header.Set(paystack.LegacySignatureHeader, hex.EncodeToString(hashing.HMACSHA512([]byte("sk_test_key"), body)))

		_, err := gateway.ReadEvent(header, body)
		assert.NoError(t, err)
	})
}

func TestPriceBook(t *testing.T) {
	t.Parallel()

	book, err := billing.LoadPriceBook("2027-02")
	require.NoError(t, err)
	assert.Equal(t, "plan", book.Model)

	naira, err := book.In(billing.NGN)
	require.NoError(t, err)
	assert.Equal(t, int64(10000), naira.CardCheck)
	assert.InDelta(t, 10000, naira.Bands[0].AI, 0)

	dollars, err := book.In(billing.USD)
	require.NoError(t, err)
	assert.Equal(t, int64(200), dollars.CardCheck)
	assert.Equal(t, int64(1900), dollars.MonthlyFee)
	assert.Equal(t, int64(1250000), naira.MonthlyFee)
	assert.Equal(t, int64(300), dollars.IncludedConversations)

	// The last book without a monthly plan is gone for good.
	_, err = billing.LoadPriceBook("2027-01")
	require.ErrorIs(t, err, billing.ErrUnknownPriceBook)

	_, err = billing.LoadPriceBook("../secrets")
	assert.ErrorIs(t, err, billing.ErrUnknownPriceBook)
}
