/*
|--------------------------------------------------------------------------
| Written Argument Texts: Billing
|--------------------------------------------------------------------------
|
| The arguments of the tools for the workspace's billing on dimmi Cloud:
| the details its invoices print, its saved cards and the card check
| that saves one.
|
*/

package mcpserver

/*
billingTexts returns the texts written for these tools.
*/
func billingTexts() map[string]map[string]string {
	return map[string]map[string]string{
		"create_billing_card_check_confirmation": {
			"reference": "The reference of the card check the payment page finished, as the card check " +
				"returned it, such as cc_0b1c..._0c2d.... The check is verified with the payment provider " +
				"and the card saved; confirming one already finished changes nothing.",
		},
		"update_billing": {
			"address": "The postal address invoices print, on as many lines as it needs. An empty string " +
				"clears it.",
			"billing_email": "Where receipts and invoice notices go, such as billing@company.com. An empty " +
				"string sends them to the workspace's owners and admins instead.",
			"country": "The country invoices print, as a two-letter code such as NG or US. An empty " +
				"string clears it.",
			"legal_name": "The company name invoices print, such as Lumen Labs Ltd. An empty string " +
				"clears it.",
			"tax_id": "The tax number invoices print, such as a VAT or TIN number. An empty string " +
				"clears it.",
		},
		"update_billing_card": {
			"is_default": "true makes this card the one invoices are charged to first; the other cards " +
				"are tried after it.",
		},
	}
}
