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
Event is a signed gateway webhook, read. Name is the gateway's own name
for it, DedupeKey tells a resend from a new event, Reference names the
payment it is about and Metadata is what the checkout carried.
RefundStatus is set on refund events.
*/
type Event struct {
	Kind         EventKind
	Name         string
	DedupeKey    string
	Reference    string
	RefundStatus RefundStatus
	Metadata     map[string]string
	Payload      json.RawMessage
}
