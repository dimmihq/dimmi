package billing

import (
	"context"
	"errors"

	fhttp "github.com/dimmihq/dimmi/framework/http"
)

/*
Gateway is a payment gateway dimmi charges cards through. Paystack is the
first; every gateway sits behind this interface, so billing never names
one and switching is a matter of adding a driver.
*/
type Gateway interface {
	Payments
	Webhooks

	// Name is the gateway's name as rows store it, such as "paystack".
	Name() string
}

/*
Payments is how a gateway takes money: a hosted checkout, asking how a
payment ended, and refunding it.
*/
type Payments interface {
	// StartCheckout opens a hosted card checkout for the amount and
	// returns the page the customer pays on.
	StartCheckout(ctx context.Context, checkout CheckoutRequest) (Checkout, error)

	// Verify asks the gateway how the payment with the reference ended.
	// Billing never trusts a webhook or a redirect without it.
	Verify(ctx context.Context, reference string) (Payment, error)

	// Refund returns the whole of a payment to the card.
	Refund(ctx context.Context, reference string) (Refund, error)

	// Charge charges a saved card. A card that needs the customer, such
	// as for a one-time code, comes back pending with a CheckoutURL.
	Charge(ctx context.Context, charge ChargeRequest) (Payment, error)
}

/*
ChargeRequest is a charge to a saved card: its token and the email it is
bound to, how much, in what currency, and the charge's reference.
*/
type ChargeRequest struct {
	Token       string
	Email       string
	AmountMinor int64
	Currency    Currency
	Reference   string
	Metadata    map[string]string
}

/*
Webhooks is how a gateway talks to dimmi and the browser: the events it
sends, and the origins its checkout opens from.
*/
type Webhooks interface {
	// ReadEvent checks a webhook's signature and reads it. It returns
	// ErrUnsigned when the signature is missing or wrong.
	ReadEvent(header fhttp.Header, body []byte) (Event, error)

	// BrowserOrigins are the outside origins the dashboard loads the
	// gateway's checkout popup from.
	BrowserOrigins() BrowserOrigins
}

/*
BrowserOrigins are what a page must allow for the gateway's checkout to
open over it: the script that opens it, the frames it draws, and where
it connects.
*/
type BrowserOrigins struct {
	Scripts []string
	Frames  []string
	Connect []string
}

/*
ErrUnsigned is returned by ReadEvent for a webhook that is not signed by
the gateway.
*/
var ErrUnsigned = errors.New("billing: webhook signature is missing or wrong")

/*
ErrGateway wraps every failure of a call to the gateway: it refused the
request or could not be reached.
*/
var ErrGateway = errors.New("billing: the payment gateway failed")

/*
CheckoutRequest is a hosted checkout to open: who pays, how much, in what
currency, and where the customer comes back to. Metadata travels with
the payment and returns on its events.
*/
type CheckoutRequest struct {
	Reference   string
	Email       string
	AmountMinor int64
	Currency    Currency
	ReturnURL   string
	Metadata    map[string]string
}

/*
Checkout is an opened hosted checkout: the page to send the customer to,
and the token the gateway's own script opens it with over the page.
*/
type Checkout struct {
	URL         string
	ClientToken string
}
