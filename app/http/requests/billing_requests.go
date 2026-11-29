/*
|--------------------------------------------------------------------------
| Billing Requests
|--------------------------------------------------------------------------
|
| A workspace on dimmi Cloud picks the currency it is billed in and saves
| a card with a card check: a small charge on a hosted checkout, refunded
| once the card is verified.
|
*/

package requests

/*
BillingUpdateBody is the body of PATCH /billing: the currency the
workspace is billed in, USD or NGN.
*/
type BillingUpdateBody struct {
	Currency string `json:"currency" validate:"required,oneof=USD NGN"`
}

/*
BillingUpdateRequest is the input of PATCH /billing.
*/
type BillingUpdateRequest struct {
	Body BillingUpdateBody
}

/*
BillingCardCheckConfirmationBody is the body of POST
/billing/card-check-confirmations: the reference of the card check the
teammate came back from.
*/
type BillingCardCheckConfirmationBody struct {
	Reference string `json:"reference" validate:"required,max=100"`
}

/*
BillingCardCheckConfirmationRequest is the input of POST
/billing/card-check-confirmations.
*/
type BillingCardCheckConfirmationRequest struct {
	Body BillingCardCheckConfirmationBody
}
