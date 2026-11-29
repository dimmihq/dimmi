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
			Title: "Change the workspace's billing",
			Use: "Changes the currency the workspace is billed in, USD or NGN, and the details its invoices " +
				"print. Takes an owner or an admin.",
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
		"billing.cards.update": {
			Title:   "Make a card the default",
			Use:     "Makes a saved card the one invoices are charged to first. Takes an owner or an admin.",
			Returns: "the billing account with its cards.",
			Params:  map[string]string{"card": "The saved card (bpm_...) to charge first."},
			Risk:    new(RiskWrite),
		},
		"billing.cards.destroy": {
			Title: "Remove a saved card",
			Use: "Removes a saved card. The workspace keeps at least one; removing the default moves it to " +
				"another card.",
			Returns: "the billing account with the cards left.",
			Params:  map[string]string{"card": "The saved card (bpm_...) to remove."},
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
