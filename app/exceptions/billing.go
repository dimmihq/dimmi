/*
|--------------------------------------------------------------------------
| Billing Errors
|--------------------------------------------------------------------------
|
| What can go wrong while a workspace manages its billing on dimmi Cloud.
| A workspace is billed in a currency dimmi supports, and a card check
| must leave a card that can be charged again. Billing does not exist on
| a self-hosted install.
|
*/

package exceptions

import "github.com/dimmihq/dimmi/framework/fault"

/*
Billing failures.

ErrBillingCurrency refuses a currency dimmi does not bill in.
ErrBillingCardNotReusable answers a card check whose card cannot be
charged again; the check is refunded. ErrBillingUnavailable answers on
an install that does not bill. ErrBillingGateway answers when the
payment gateway refused or could not be reached.
*/
var (
	ErrBillingCurrency = fault.New(fault.Invalid, "billing_currency_unsupported",
		"dimmi bills in USD or NGN.")
	ErrBillingCardNotReusable = fault.New(fault.Invalid, "billing_card_not_reusable",
		"This card can't be charged again. Your check was refunded; try another card.")
	ErrBillingUnavailable = fault.New(fault.NotFound, "billing_unavailable",
		"Billing isn't available on this server.")
	ErrBillingGateway = fault.New(fault.Unavailable, "billing_gateway_unavailable",
		"The payment provider couldn't take this request. Try again in a minute.")
)
