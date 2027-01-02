/*
|--------------------------------------------------------------------------
| Billing Settings
|--------------------------------------------------------------------------
|
| dimmi Cloud bills each workspace on the 1st through Paystack, its plan
| for the month ahead and its usage of the month before: Paystack keeps
| the card and charges it, dimmi meters, rates and invoices. Self-hosted
| installs never bill, so these settings only take effect on the cloud
| edition.
|
| The keys are secrets: set them in the environment, such as
| DIMMI_BILLING__PAYSTACK__SECRET_KEY, or name a file that holds the
| value with DIMMI_BILLING__PAYSTACK__SECRET_KEY_FILE.
|
*/

package config

/*
BillingConfig holds the payment gateway dimmi Cloud charges through.
Gateway names the one in use; each gateway keeps its own keys beside it,
so switching is a setting, not a rewrite. PriceBook is the price book a
new workspace is billed on, one of resources/billing/price-books; a
workspace keeps the book it started on until it is moved.
FreeWorkspaces are the ids, such as ws_01jc4xk8e2f3n9v5w7y0z1a2b3, of
workspaces dimmi never bills, such as its own and the one app stores
review with: no plan, no invoices, and a dashboard that never waits for a
card. Only the install sets it, never a workspace.
*/
type BillingConfig struct {
	Gateway        string         `koanf:"gateway"    default:"paystack"`
	PriceBook      string         `koanf:"price_book" default:"2027-02"`
	FreeWorkspaces []string       `koanf:"free_workspaces"`
	Issuer         IssuerConfig   `koanf:"issuer"`
	Paystack       PaystackConfig `koanf:"paystack"`
}

/*
IssuerConfig is who issues dimmi Cloud's invoices, printed at the top of
each: the legal name, the address as lines, and the tax ID.
*/
type IssuerConfig struct {
	Name    string `koanf:"name"    default:"dimmi"`
	Address string `koanf:"address"`
	TaxID   string `koanf:"tax_id"`
}

/*
PaystackConfig is dimmi's Paystack integration. SecretKey calls the API
and may be a restricted key; WebhookSecret checks the Paystack-Signature
header on events. URL is the API's base address, changed only in tests.
*/
type PaystackConfig struct {
	SecretKey     string `koanf:"secret_key"     secret:"true"`
	WebhookSecret string `koanf:"webhook_secret" secret:"true"`
	URL           string `koanf:"url"            default:"https://api.paystack.co"`
}

/*
Configured reports whether dimmi can charge cards through Paystack.
*/
func (c PaystackConfig) Configured() bool {
	return c.SecretKey != ""
}
