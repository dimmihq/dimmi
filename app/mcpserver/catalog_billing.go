package mcpserver

/*
billingDocs returns the entries for a workspace's billing on dimmi Cloud:
its account and currency, and the card check that saves a card.
*/
func billingDocs() map[string]Doc {
	return map[string]Doc{
		"billing.show": {
			Title: "Read the workspace's billing",
			Use: "Reads the currency and price book the workspace is billed on, where its billing stands, " +
				"and its saved cards.",
			Returns: "the billing account with its cards, each by brand and last four digits.",
		},
		"billing.update": {
			Title:   "Change the billing currency",
			Use:     "Changes the currency the workspace is billed in, USD or NGN. Takes an owner or an admin.",
			Returns: "the billing account as it is now.",
			Risk:    new(RiskWrite),
		},
		"billing.card-checks.store": {
			Title: "Start saving a card",
			Use: "Opens a hosted card checkout for a small card check, refunded once the card is verified. " +
				"Send the teammate to the page it returns.",
			Returns: "the checkout page's address.",
			Risk:    new(RiskWrite),
		},
		"billing.card-check-confirmations.store": {
			Title: "Finish saving a card",
			Use: "Finishes the card check the teammate came back from: saves the card when it succeeded and " +
				"refunds the check.",
			Returns: "the billing account with the saved card.",
			Risk:    new(RiskWrite),
		},
	}
}
