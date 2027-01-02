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
ErrBillingEmail refuses a billing email that is not an address.
ErrBillingCountry refuses a country that is not a two-letter code.
ErrBillingLastCard refuses removing the workspace's only card.
ErrBillingCardNotReusable answers a card check whose card cannot be
charged again; the check is refunded. ErrBillingUnavailable answers on
an install that does not bill. ErrBillingGateway answers when the
payment gateway refused or could not be reached. ErrCardRequired
answers a dashboard request, or a broadcast about to send, while a
workspace that started owing money has no card. ErrFreeVideosUsed answers
a video past the free ones, while there is no card.
*/
var (
	ErrBillingCurrency = fault.New(fault.Invalid, "billing_currency_unsupported",
		"dimmi bills in USD or NGN.")
	ErrBillingEmail = fault.New(fault.Invalid, "billing_email_invalid",
		"Enter a billing email like billing@company.com, or leave it empty.")
	ErrBillingCountry = fault.New(fault.Invalid, "billing_country_invalid",
		"Enter the country as a two-letter code, such as NG or US.")
	ErrBillingLastCard = fault.New(fault.Invalid, "billing_last_card",
		"Add another card before removing this one: invoices need a card to charge.")
	ErrBillingCardNotReusable = fault.New(fault.Invalid, "billing_card_not_reusable",
		"This card can't be charged again. Your check was refunded; try another card.")
	ErrBillingUnavailable = fault.New(fault.NotFound, "billing_unavailable",
		"Billing isn't available on this server.")
	ErrBillingGateway = fault.New(fault.Unavailable, "billing_gateway_unavailable",
		"The payment provider couldn't take this request. Try again in a minute.")
	ErrCardRequired = fault.New(fault.PaymentRequired, "card_required",
		"This workspace now uses paid features, so it needs a card on file. "+
			"Customers can still write to you, and their messages wait in your inbox.")

	ErrFreeVideosUsed = fault.New(fault.PaymentRequired, "free_videos_used",
		"The free videos are used. An admin can add a card under Settings, Billing, to make more.")
)
