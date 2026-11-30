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
workspace is billed in, USD or NGN, and the details its invoices print.
A field left out stays as it is; an empty billing email sends receipts
to the teammate who saves the card.
*/
type BillingUpdateBody struct {
	Currency     *string `json:"currency,omitempty"      validate:"omitempty,oneof=USD NGN"`
	BillingEmail *string `json:"billing_email,omitempty" validate:"omitempty,max=320"`
	LegalName    *string `json:"legal_name,omitempty"    validate:"omitempty,max=200"`
	Address      *string `json:"address,omitempty"       validate:"omitempty,max=500"`
	Country      *string `json:"country,omitempty"       validate:"omitempty,max=2"`
	TaxID        *string `json:"tax_id,omitempty"        validate:"omitempty,max=50"`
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
