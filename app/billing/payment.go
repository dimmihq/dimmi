package billing

import "time"

/*
PaymentStatus is how a payment stands at the gateway.
*/
type PaymentStatus string

/*
The ways a payment can stand.
*/
const (
	PaymentPending   PaymentStatus = "pending"
	PaymentSucceeded PaymentStatus = "succeeded"
	PaymentFailed    PaymentStatus = "failed"
	PaymentAbandoned PaymentStatus = "abandoned"
)

/*
Payment is what the gateway knows about one payment. Card is set when the
payment saved a card that can be charged again; CheckoutURL when the
customer must finish it themselves.
*/
type Payment struct {
	Reference       string
	Status          PaymentStatus
	AmountMinor     int64
	Currency        Currency
	GatewayResponse string
	CustomerID      string
	PaidAt          *time.Time
	Metadata        map[string]string
	Card            *Card
	CheckoutURL     string
}

/*
Card is a saved card. Token charges it again and is a secret; Fingerprint
is the same for the same card, so it is saved once.
*/
type Card struct {
	Token       string
	Fingerprint string
	Email       string
	Brand       string
	Last4       string
	ExpMonth    string
	ExpYear     string
	Bank        string
	CountryCode string
	Reusable    bool
}

/*
RefundStatus is how a refund stands at the gateway.
*/
type RefundStatus string

/*
The ways a refund can stand.
*/
const (
	RefundPending   RefundStatus = "pending"
	RefundProcessed RefundStatus = "processed"
	RefundFailed    RefundStatus = "failed"
)

/*
Refund is a refund the gateway accepted. Amount, in minor units, is
what it returned when the gateway says; 0 means all of it.
*/
type Refund struct {
	Reference string
	Status    RefundStatus
	Amount    int64
}
