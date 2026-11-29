package mcpserver

/*
schemaTextsFromBilling describes a workspace's billing account, its saved
cards and a hosted card checkout.
*/
func schemaTextsFromBilling() map[string]map[string]string {
	return map[string]map[string]string{
		"BillingAccount": {
			"address":       "The postal address invoices print, as lines of text. Empty prints none.",
			"country":       "The country invoices print, as a two-letter ISO code such as NG. Empty prints none.",
			"legal_name":    "The company name invoices print. Empty prints the workspace's name.",
			"tax_id":        "The tax ID invoices print, such as a TIN or VAT number. Empty prints none.",
			"billing_email": "Where receipts and invoices go. Null sends them to the teammate who saved the card.",
			"card_required_at": "When the workspace passed its free allowance without a saved card, as a UTC " +
				"time. Null when no card is needed.",
			"cards":    "The saved cards, the default first.",
			"gateway":  "The payment gateway that keeps the cards and charges them, such as paystack.",
			"currency": "The currency the workspace is billed in: USD or NGN.",
			"price_book": "The price book the workspace is billed on, such as 2026-12. It stays the same " +
				"when prices change.",
			"status": "Where billing stands: free, card_on_file, past_due or suspended.",
		},
		"BillingCard": {
			"bank":       "The bank that issued the card, when the gateway knows it.",
			"brand":      "The card's brand, such as visa or mastercard.",
			"currency":   "The currency the card was saved in: USD or NGN.",
			"exp_month":  "The month the card expires, from 01 to 12.",
			"exp_year":   "The year the card expires.",
			"is_default": "Whether invoices are charged to this card first.",
			"last4":      "The card number's last four digits.",
		},
		"BillingCheckout": {
			"client_token": "The token the gateway's own script opens the checkout with over the page, " +
				"such as a Paystack access code.",
			"gateway": "The payment gateway the checkout is at, such as paystack.",
			"url":     "The hosted checkout page to send the teammate to.",
		},
		"BillingUpdateBody": {
			"address": "The postal address invoices print. An empty string removes it.",
			"billing_email": "Where receipts and invoices go. An empty string sends them to the teammate " +
				"who saves the card.",
			"country":    "The country invoices print, as a two-letter ISO code. An empty string removes it.",
			"currency":   "The currency to bill the workspace in: USD or NGN.",
			"legal_name": "The company name invoices print. An empty string removes it.",
			"tax_id":     "The tax ID invoices print. An empty string removes it.",
		},
		"BillingCardUpdateBody": {
			"is_default": "Send true to make the card the one invoices are charged to first.",
		},
		"BillingCardCheckConfirmationBody": {
			"reference": "The reference the checkout returned with, from the page's reference query parameter.",
		},
	}
}
