package mcpserver

/*
schemaTextsFromBilling describes a workspace's billing account, its saved
cards and a hosted card checkout.
*/
func schemaTextsFromBilling() map[string]map[string]string {
	return map[string]map[string]string{
		"BillingAccount": {
			"billing_email": "Where receipts and invoices go. Null sends them to the teammate who saved the card.",
			"card_required_at": "When the workspace passed its free allowance without a saved card, as a UTC " +
				"time. Null when no card is needed.",
			"cards":    "The saved cards, the default first.",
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
			"url": "The hosted checkout page to send the teammate to.",
		},
		"BillingUpdateBody": {
			"currency": "The currency to bill the workspace in: USD or NGN.",
		},
		"BillingCardCheckConfirmationBody": {
			"reference": "The reference the checkout returned with, from the page's reference query parameter.",
		},
	}
}
