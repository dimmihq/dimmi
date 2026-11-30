package mcpserver

import "maps"

/*
billingDocs returns the entries for a workspace's billing on dimmi Cloud:
its account and currency, and the card check that saves a card. They
describe the operations in the API document; none is a tool, since
billing is the dashboard's own (see excluded).
*/
func billingDocs() map[string]Doc {
	out := billingUsageDocs()
	maps.Copy(out, map[string]Doc{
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
	})

	return out
}

/*
billingUsageDocs returns the entries for what a workspace used this
month and its invoices.
*/
func billingUsageDocs() map[string]Doc {
	return map[string]Doc{
		"billing.usage.show": {
			Title: "Read this month's usage",
			Use: "Reads what the workspace used so far this month and what it comes to, line by line, on its " +
				"price book and in its currency.",
			Returns: "the counts, the bill's lines and its total so far.",
		},
		"billing.invoices.index": {
			Title:   "List invoices",
			Use:     "Lists the workspace's monthly invoices, newest first.",
			Returns: "each invoice's number, month, total and whether it is paid.",
		},
		"billing.invoices.pdf.show": {
			Title:   "Download an invoice",
			Use:     "Downloads one invoice as a PDF, with the details it prints and every line.",
			Returns: "the invoice as a PDF file.",
			Params:  map[string]string{"invoice": "The invoice (bivc_...) to download."},
		},
		"billing.invoices.payments.store": {
			Title:   "Pay an invoice now",
			Use:     "Charges an unpaid invoice to the workspace's cards straight away, the default first.",
			Returns: "the invoice as it stands after the charge.",
			Params:  map[string]string{"invoice": "The invoice (bivc_...) to pay."},
			Risk:    new(RiskWrite),
		},
		"billing.invoices.show": {
			Title:   "Read an invoice",
			Use:     "Reads one invoice with its lines.",
			Returns: "the invoice with every line.",
			Params:  map[string]string{"invoice": "The invoice (bivc_...) to read."},
		},
	}
}
