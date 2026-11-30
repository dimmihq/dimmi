package billing

import "encoding/json"

/*
EventKind is what a gateway event means to billing.
*/
type EventKind string

/*
The events billing acts on. Anything else is EventOther and kept only.
*/
const (
	EventPaymentSucceeded EventKind = "payment_succeeded"
	EventRefundUpdated    EventKind = "refund_updated"
	EventDispute          EventKind = "dispute"
	EventOther            EventKind = "other"
)

/*
DisputeStatus is where a dispute on a payment stands: open while the
gateway decides, won when the payment stands, lost when it was returned.
*/
type DisputeStatus string

/*
The dispute statuses.
*/
const (
	DisputeOpen DisputeStatus = "open"
	DisputeWon  DisputeStatus = "won"
	DisputeLost DisputeStatus = "lost"
)

/*
Event is a signed gateway webhook, read. Name is the gateway's own name
for it, DedupeKey tells a resend from a new event, Reference names the
payment it is about and Metadata is what the checkout carried.
RefundStatus and Amount, in minor units, are set on refund events;
Dispute on dispute events.
*/
type Event struct {
	Kind         EventKind
	Name         string
	DedupeKey    string
	Reference    string
	RefundStatus RefundStatus
	Amount       int64
	Dispute      DisputeStatus
	Metadata     map[string]string
	Payload      json.RawMessage
}
