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
	// Name is the gateway's name as rows store it, such as "paystack".
	Name() string

	// StartCheckout opens a hosted card checkout for the amount and
	// returns the page the customer pays on.
	StartCheckout(ctx context.Context, checkout CheckoutRequest) (Checkout, error)

	// Verify asks the gateway how the payment with the reference ended.
	// Billing never trusts a webhook or a redirect without it.
	Verify(ctx context.Context, reference string) (Payment, error)

	// Refund returns the whole of a payment to the card.
	Refund(ctx context.Context, reference string) (Refund, error)

	// ReadEvent checks a webhook's signature and reads it. It returns
	// ErrUnsigned when the signature is missing or wrong.
	ReadEvent(header fhttp.Header, body []byte) (Event, error)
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
Checkout is an opened hosted checkout.
*/
type Checkout struct {
	URL string
}
