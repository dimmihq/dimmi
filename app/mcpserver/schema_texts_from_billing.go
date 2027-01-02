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
			"ai_paused_at": "When the AI agent stopped because the free conversations ran out without a saved " +
				"card, as a UTC time. Null while it may answer.",
			"cards":    "The saved cards, the default first.",
			"gateway":  "The payment gateway that keeps the cards and charges them, such as paystack.",
			"currency": "The currency the workspace is billed in: USD or NGN.",
			"price_book": "The price book the workspace is billed on, such as 2027-02. It stays the same " +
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

/*
schemaTextsFromBillingUsage describes a month's usage and a bill's lines.
*/
func schemaTextsFromBillingUsage() map[string]map[string]string {
	return map[string]map[string]string{
		"BillingLine": {
			"amount_minor": "The line's amount in the currency's minor unit, cents or kobo. A free " +
				"allowance is negative.",
			"description": "What the line is for, such as AI conversations, 101–500.",
			"kind": "What the line counts: plan, conversations_ai, conversations_human, free_conversations, " +
				"included_conversations, credits, free_credits, videos, included_videos, email, " +
				"voice_calls or carried.",
			"quantity": "How many units the line prices.",
			"rate":     "The price of one unit, written for a reader, such as $0.15 or ₦100, or included.",
		},
		"BillingUsageCounts": {
			"ai_conversations": "Conversations the AI agent replied in on dimmi's models.",
			"ai_on_own_key":    "Conversations the AI agent replied in on the workspace's own model key.",
			"credit_runs":      "Operator, routine and simulation runs on dimmi's models.",
			"emails":           "Broadcast and series emails sent.",
			"extra_ai_units": "Further units from long AI threads: one for every 10 AI replies or " +
				"10 US cents of AI use, whichever adds up to more.",
			"human_conversations": "Conversations only the team replied in.",
			"videos":              "Tutorial videos made, each new recording of one too.",
		},
		"BillingUsage": {
			"included_videos": "How many of this month's videos cost nothing: the plan's, or what was left of " +
				"the free start's when the month began.",
			"counts":             "What the workspace used, counted by the published rules.",
			"currency":           "The currency the bill is in: USD or NGN.",
			"free_conversations": "How many conversations the workspace's price book gives free.",
			"free_conversations_once": "Always true: the free conversations are given once per workspace " +
				"and don't come back.",
			"free_conversations_used": "How many of the free conversations are used, since the workspace began.",
			"free_ended":              "Whether the free start ended.",
			"free_ends_at": "When the free start ends at the latest, or when it did, as a UTC time. It ends " +
				"sooner once the free conversations are used up.",
			"included_conversations":      "How many conversations the monthly plan includes.",
			"included_conversations_used": "How many of the plan's conversations this month used.",
			"plan_amount_minor": "The monthly plan's fee, in the currency's minor unit. It is charged for the " +
				"month ahead, so total_minor leaves it out.",
			"plan_billed_until": "Until when the plan is charged, as a UTC time. Null before it starts.",
			"plan_started_at":   "When the plan started, as a UTC time. Null before it starts.",
			"lines":             "The bill so far, line by line.",
			"period_end":        "When the month ends, as a UTC time.",
			"period_start":      "When the month began, as a UTC time.",
			"price_book":        "The price book the bill is rated on.",
			"total_minor":       "What the month comes to so far, in the currency's minor unit.",
		},
	}
}

/*
schemaTextsFromBillingInvoice describes the workspace's invoices.
*/
func schemaTextsFromBillingInvoice() map[string]map[string]string {
	return map[string]map[string]string{
		"BillingInvoice": {
			"checkout_url": "Where to finish paying when the card needed the customer, such as for a one-time " +
				"code. Null otherwise.",
			"currency": "The currency the invoice is in: USD or NGN.",
			"lines":    "The invoice's lines, when one invoice is read.",
			"next_attempt_at": "When a past-due invoice is charged again, as a UTC time. Null when no retry " +
				"is scheduled.",
			"number":  "The invoice number, such as DIM-000042.",
			"paid_at": "When the invoice was paid, as a UTC time. Null until then.",
			"refunded_minor": "How much of the invoice was refunded, in the currency's minor unit. 0 when " +
				"nothing was.",
			"refunded_at": "When the latest refund on the invoice finished, as a UTC time. Null when none did.",
			"dispute_status": "Where a dispute on the invoice's payment stands: none, open, won (the payment " +
				"stands) or lost (it was returned).",
			"period_end":   "When the month the invoice covers ended.",
			"period_start": "When the month the invoice covers began.",
			"status": "Where the invoice stands: open, paid, carried (under the minimum and rolled into the " +
				"next invoice), or past_due once every card failed.",
			"total_minor": "What the invoice comes to, in the currency's minor unit.",
		},
	}
}
