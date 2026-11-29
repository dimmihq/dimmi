/*
Package paystack is the Paystack driver for billing's Gateway: hosted
card checkout, verification, refunds and signed webhooks. Paystack has
no Go SDK, so this is a thin client over its REST API.
*/
package paystack

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/hashing"
	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient"

	"github.com/dimmihq/dimmi/app/billing"
)

/*
Name is the gateway's name as billing rows store it.
*/
const Name = "paystack"

/*
The headers Paystack signs webhooks with. SignatureHeader is the current
scheme, keyed by the webhook secret over the timestamp and body;
LegacySignatureHeader is the older one, keyed by the secret key over the
body alone.
*/
const (
	SignatureHeader       = "Paystack-Signature"
	LegacySignatureHeader = "X-Paystack-Signature"
)

/*
signatureTolerance is how far a signed timestamp may be from now.
*/
const signatureTolerance = 5 * time.Minute

/*
Gateway charges cards through Paystack.
*/
type Gateway struct {
	http          *httpclient.Client
	base          string
	secretKey     string
	webhookSecret string
	now           func() time.Time
}

var _ billing.Gateway = (*Gateway)(nil)

/*
Options configure the gateway: the API's base URL, the secret key it
calls with, the webhook secret it checks events with, and the clock
signatures are timed by.
*/
type Options struct {
	URL           string
	SecretKey     string
	WebhookSecret string
	Now           func() time.Time
}

/*
New returns the Paystack gateway.
*/
func New(client *httpclient.Client, opts Options) *Gateway {
	return &Gateway{
		http:          client,
		base:          strings.TrimRight(opts.URL, "/"),
		secretKey:     opts.SecretKey,
		webhookSecret: opts.WebhookSecret,
		now:           opts.Now,
	}
}

/*
Name returns "paystack".
*/
func (g *Gateway) Name() string {
	return Name
}

/*
BrowserOrigins allows Paystack's inline script and the checkout it
frames.
*/
func (g *Gateway) BrowserOrigins() billing.BrowserOrigins {
	return billing.BrowserOrigins{
		Scripts: []string{"https://js.paystack.co"},
		Frames:  []string{"https://checkout.paystack.com"},
		Connect: []string{"https://api.paystack.co"},
	}
}

/*
StartCheckout opens a card-only checkout with transaction/initialize.
*/
func (g *Gateway) StartCheckout(ctx context.Context, checkout billing.CheckoutRequest) (billing.Checkout, error) {
	var out struct {
		AuthorizationURL string `json:"authorization_url"`
		AccessCode       string `json:"access_code"`
	}

	err := g.post(ctx, "/transaction/initialize", map[string]any{
		"email":        checkout.Email,
		"amount":       checkout.AmountMinor,
		"currency":     string(checkout.Currency),
		"reference":    checkout.Reference,
		"callback_url": checkout.ReturnURL,
		"channels":     []string{"card"},
		"metadata":     checkout.Metadata,
	}, &out)
	if err != nil {
		return billing.Checkout{}, err
	}

	return billing.Checkout{URL: out.AuthorizationURL, ClientToken: out.AccessCode}, nil
}

/*
Verify reads the transaction with transaction/verify.
*/
func (g *Gateway) Verify(ctx context.Context, reference string) (billing.Payment, error) {
	var tx transaction
	if err := g.get(ctx, "/transaction/verify/"+url.PathEscape(reference), &tx); err != nil {
		return billing.Payment{}, err
	}

	return tx.payment(), nil
}

/*
Charge charges a saved card with transaction/charge_authorization. A
charge Paystack pauses for the customer comes back pending, with the
page they finish it on.
*/
func (g *Gateway) Charge(ctx context.Context, charge billing.ChargeRequest) (billing.Payment, error) {
	var tx struct {
		transaction

		Paused           bool   `json:"paused"`
		AuthorizationURL string `json:"authorization_url"`
	}

	err := g.post(ctx, "/transaction/charge_authorization", map[string]any{
		"authorization_code": charge.Token,
		"email":              charge.Email,
		"amount":             charge.AmountMinor,
		"currency":           string(charge.Currency),
		"reference":          charge.Reference,
		"metadata":           charge.Metadata,
	}, &tx)
	if err != nil {
		return billing.Payment{}, err
	}

	payment := tx.payment()
	if tx.Paused {
		payment.Status = billing.PaymentPending
		payment.CheckoutURL = tx.AuthorizationURL
	}

	return payment, nil
}

/*
Refund refunds the whole transaction.
*/
func (g *Gateway) Refund(ctx context.Context, reference string) (billing.Refund, error) {
	var out struct {
		Status string `json:"status"`
	}

	if err := g.post(ctx, "/refund", map[string]any{"transaction": reference}, &out); err != nil {
		return billing.Refund{}, err
	}

	return billing.Refund{Reference: reference, Status: refundStatus(out.Status)}, nil
}

/*
ReadEvent checks the webhook's signature, then reads the event.
*/
func (g *Gateway) ReadEvent(header fhttp.Header, body []byte) (billing.Event, error) {
	if !g.signed(header, body) {
		return billing.Event{}, billing.ErrUnsigned
	}

	var envelope struct {
		Event string          `json:"event"`
		Data  json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil || envelope.Event == "" {
		return billing.Event{}, fmt.Errorf("read paystack event: %w", err)
	}

	var data eventData
	_ = json.Unmarshal(envelope.Data, &data)

	event := billing.Event{
		Kind:      billing.EventOther,
		Name:      envelope.Event,
		DedupeKey: envelope.Event + ":" + data.ID.String() + ":" + data.Status,
		Reference: data.Reference,
		Metadata:  metadata(data.Metadata),
		Payload:   json.RawMessage(body),
	}

	classify(&event, data)

	if data.ID == "" {
		event.DedupeKey = envelope.Event + ":" + hashing.SHA256Hex(body)
	}

	return event, nil
}

/*
eventData is the part of a webhook's data billing reads.
*/
type eventData struct {
	ID                   json.Number     `json:"id"`
	Reference            string          `json:"reference"`
	Metadata             json.RawMessage `json:"metadata"`
	Status               string          `json:"status"`
	Amount               json.RawMessage `json:"amount"`
	Resolution           string          `json:"resolution"`
	TransactionReference string          `json:"transaction_reference"`
	Transaction          struct {
		Reference string `json:"reference"`
	} `json:"transaction"`
}

/*
classify says what the event means to billing, by its name.
*/
func classify(event *billing.Event, data eventData) {
	switch {
	case event.Name == "charge.success":
		event.Kind = billing.EventPaymentSucceeded
	case strings.HasPrefix(event.Name, "refund."):
		event.Kind = billing.EventRefundUpdated
		event.Reference = data.TransactionReference
		event.RefundStatus = refundStatus(data.Status)
		event.Amount = minorUnits(data.Amount)
	case strings.HasPrefix(event.Name, "charge.dispute."):
		event.Kind = billing.EventDispute
		event.Reference = data.Transaction.Reference
		event.Dispute = disputeStatus(data.Resolution)
	}
}

/*
signed reports whether the webhook carries a valid signature, in the
current scheme when the webhook secret is set, else the legacy one.
*/
func (g *Gateway) signed(header fhttp.Header, body []byte) bool {
	if value := header.Get(SignatureHeader); value != "" && g.webhookSecret != "" {
		return g.signedCurrent(value, body)
	}

	value := header.Get(LegacySignatureHeader)
	if value == "" || g.secretKey == "" {
		return false
	}

	return hashing.Equal([]byte(hexHMAC(g.secretKey, body)), []byte(strings.ToLower(value)))
}

/*
signedCurrent checks a "t=<unix>,v1=whk_<id>:<hex>" signature: HMAC-SHA512 over
"<t>.<body>" under the webhook secret, made within the tolerance.
*/
func (g *Gateway) signedCurrent(value string, body []byte) bool {
	var stamp string
	var signatures []string
	for part := range strings.SplitSeq(value, ",") {
		key, val, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		switch key {
		case "t":
			stamp = val
		case "v1":
			// Paystack names the signing key before the digest:
			// "whk_<id>:<hex>". Only the digest is compared.
			if _, digest, ok := strings.Cut(val, ":"); ok {
				val = digest
			}
			signatures = append(signatures, strings.ToLower(val))
		}
	}

	seconds, err := strconv.ParseInt(stamp, 10, 64)
	if err != nil || len(signatures) == 0 {
		return false
	}

	if age := g.now().Sub(time.Unix(seconds, 0)); age > signatureTolerance || age < -signatureTolerance {
		return false
	}

	want := []byte(hexHMAC(g.webhookSecret, append([]byte(stamp+"."), body...)))
	for _, signature := range signatures {
		if hashing.Equal(want, []byte(signature)) {
			return true
		}
	}

	return false
}

/*
Sign returns the current-scheme signature header for a body, made at the
time: what Paystack sends, for tests.
*/
func Sign(webhookSecret string, at time.Time, body []byte) string {
	stamp := strconv.FormatInt(at.Unix(), 10)
	return "t=" + stamp + ",v1=whk_test:" + hexHMAC(webhookSecret, append([]byte(stamp+"."), body...))
}

func hexHMAC(key string, message []byte) string {
	return hex.EncodeToString(hashing.HMACSHA512([]byte(key), message))
}

/*
Error is a request Paystack refused, with its message.
*/
type Error struct {
	Status  int
	Message string
	Code    string
}

func (e *Error) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("paystack: %d %s (%s)", e.Status, e.Message, e.Code)
	}

	return fmt.Sprintf("paystack: %d %s", e.Status, e.Message)
}

func (g *Gateway) get(ctx context.Context, path string, out any) error {
	resp, err := g.http.New().WithToken(g.secretKey).Get(ctx, g.base+path)
	if err != nil {
		return fmt.Errorf("paystack get %s: %w", path, err)
	}

	return decode(resp, out)
}

func (g *Gateway) post(ctx context.Context, path string, body, out any) error {
	resp, err := g.http.New().WithToken(g.secretKey).WithHeader("Content-Type", "application/json").
		Post(ctx, g.base+path, body)
	if err != nil {
		return fmt.Errorf("paystack post %s: %w", path, err)
	}

	return decode(resp, out)
}

/*
decode reads Paystack's {status, message, data} envelope into out, or
returns its refusal as an *Error.
*/
func decode(resp *httpclient.Response, out any) error {
	var envelope struct {
		Status  bool            `json:"status"`
		Message string          `json:"message"`
		Code    string          `json:"code"`
		Data    json.RawMessage `json:"data"`
	}
	_ = json.Unmarshal(resp.Body, &envelope)

	if resp.Status < 200 || resp.Status > 299 || !envelope.Status {
		return &Error{Status: resp.Status, Message: envelope.Message, Code: envelope.Code}
	}

	if out == nil || len(envelope.Data) == 0 {
		return nil
	}

	if err := json.Unmarshal(envelope.Data, out); err != nil {
		return fmt.Errorf("read paystack response: %w", err)
	}

	return nil
}

/*
transaction is a Paystack transaction as verify returns it.
*/
type transaction struct {
	Reference       string          `json:"reference"`
	Status          string          `json:"status"`
	Amount          int64           `json:"amount"`
	Currency        string          `json:"currency"`
	GatewayResponse string          `json:"gateway_response"`
	PaidAt          *time.Time      `json:"paid_at"`
	Metadata        json.RawMessage `json:"metadata"`
	Customer        struct {
		CustomerCode string `json:"customer_code"`
		Email        string `json:"email"`
	} `json:"customer"`
	Authorization *struct {
		AuthorizationCode string `json:"authorization_code"`
		Signature         string `json:"signature"`
		Last4             string `json:"last4"`
		ExpMonth          string `json:"exp_month"`
		ExpYear           string `json:"exp_year"`
		CardType          string `json:"card_type"`
		Brand             string `json:"brand"`
		Bank              string `json:"bank"`
		CountryCode       string `json:"country_code"`
		Reusable          bool   `json:"reusable"`
		Channel           string `json:"channel"`
	} `json:"authorization"`
}

func (t transaction) payment() billing.Payment {
	payment := billing.Payment{
		Reference:       t.Reference,
		Status:          paymentStatus(t.Status),
		AmountMinor:     t.Amount,
		Currency:        billing.Currency(t.Currency),
		GatewayResponse: t.GatewayResponse,
		CustomerID:      t.Customer.CustomerCode,
		PaidAt:          t.PaidAt,
		Metadata:        metadata(t.Metadata),
	}

	if a := t.Authorization; a != nil && a.AuthorizationCode != "" && a.Channel == "card" {
		brand := a.Brand
		if brand == "" {
			brand = strings.TrimSpace(a.CardType)
		}
		payment.Card = &billing.Card{
			Token:       a.AuthorizationCode,
			Fingerprint: a.Signature,
			Email:       t.Customer.Email,
			Brand:       brand,
			Last4:       a.Last4,
			ExpMonth:    a.ExpMonth,
			ExpYear:     a.ExpYear,
			Bank:        a.Bank,
			CountryCode: a.CountryCode,
			Reusable:    a.Reusable,
		}
	}

	return payment
}

/*
metadata reads Paystack's metadata, an object of strings when dimmi set
it, or an empty string when nobody did.
*/
func metadata(raw json.RawMessage) map[string]string {
	var values map[string]any
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil
	}

	out := make(map[string]string, len(values))
	for key, value := range values {
		if text, ok := value.(string); ok {
			out[key] = text
		}
	}

	return out
}

func paymentStatus(status string) billing.PaymentStatus {
	switch status {
	case "success":
		return billing.PaymentSucceeded
	case "failed", "reversed":
		return billing.PaymentFailed
	case "abandoned":
		return billing.PaymentAbandoned
	default:
		return billing.PaymentPending
	}
}

/*
minorUnits reads an amount Paystack sends as a number or a string.
*/
func minorUnits(raw json.RawMessage) int64 {
	amount, err := strconv.ParseInt(strings.Trim(string(raw), `"`), 10, 64)
	if err != nil {
		return 0
	}

	return amount
}

/*
disputeStatus reads a dispute's resolution: none yet is open, "declined"
means the merchant's evidence won, and any other resolution returned
the payment.
*/
func disputeStatus(resolution string) billing.DisputeStatus {
	switch resolution {
	case "":
		return billing.DisputeOpen
	case "declined":
		return billing.DisputeWon
	default:
		return billing.DisputeLost
	}
}

func refundStatus(status string) billing.RefundStatus {
	switch status {
	case "processed":
		return billing.RefundProcessed
	case "failed":
		return billing.RefundFailed
	default:
		return billing.RefundPending
	}
}
