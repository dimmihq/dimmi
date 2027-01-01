/*
|--------------------------------------------------------------------------
| Tool Catalog: Products And Article Screenshots
|--------------------------------------------------------------------------
|
| Connecting a product takes the password of its test account, which never
| passes through an AI model, and marking a screenshot takes a person who
| looks at it. Both are done in the dashboard. An agent only sees which
| products are connected, to know whether Operator can take pictures.
|
*/

package mcpserver

import "maps"

/*
unexposedProductDocs returns the entries of products and screenshots.
*/
func unexposedProductDocs() map[string]Doc {
	out := unexposedDocsFromProductConnectionsIndex()
	maps.Copy(out, unexposedDocsFromArticleCapturesIndex())

	return out
}

/*
unexposedDocsFromProductConnectionsIndex returns the entries of the
products Operator takes screenshots of.
*/
func unexposedDocsFromProductConnectionsIndex() map[string]Doc {
	connection := map[string]string{
		"connection": "The product connection's id, such as pcn_01h2xcejqtf2nbrexx3vqjhp41.",
	}
	changed := productFields()
	maps.Copy(changed, connection)

	return map[string]Doc{
		"product-connections.index": {
			Title: "List connected products",
			Use: "Lists the products Operator can visit to take an article's screenshots and record its videos, " +
				"and whether this server has a browser to visit them with. Connecting one is done by a person " +
				"in the dashboard, under Settings, Screenshots.",
			Returns: "the connections, each with how its last sign-in went, never the password.",
			Hides:   []string{"username", "has_password", "instructions"},
			Beside:  []string{"browser_available"},
		},
		"product-connections.store": {
			Title:   "Connect a product",
			Use:     "Connects a product and the test account Operator signs in with to take screenshots.",
			Returns: "the connection, without its password.",
			Params:  productFields(),
		},
		"product-connections.update": {
			Title: "Change a connected product",
			Use: "Changes the fields sent and leaves the rest. Moving the product to another host needs the " +
				"password again.",
			Returns: "the connection, without its password.",
			Params:  changed,
		},
		"product-connections.destroy": {
			Title:   "Remove a connected product",
			Use:     "Forgets the product's address and password. Screenshots already in articles stay.",
			Returns: "nothing.",
			Params:  connection,
		},
		"product-connections.tests.store": {
			Title:   "Test a product's sign-in",
			Use:     "Signs in to the product with its test account, which can take a minute.",
			Returns: "the connection, with last_error saying why when the sign-in failed.",
			Params:  connection,
		},
	}
}

/*
productFields explains the fields of a product connection.
*/
func productFields() map[string]string {
	return map[string]string{
		"name":            "What teammates call the product, up to 60 characters.",
		"address":         "Where the product opens in a browser, such as https://app.example.com.",
		"sign_in_address": "The sign-in page, when address does not lead there. Empty clears it.",
		"username":        "The email or username of the test account. Empty clears it.",
		"password":        "The test account's password. It is stored encrypted and never returned; empty clears it.",
		"authenticator_key": "The setup key for the test account's six-digit codes. It is never returned; " +
			"empty clears it.",
		"instructions":  "Notes on signing in or getting around, up to 2000 characters.",
		"hosts":         "Other hosts the product needs, such as login.example.com, at most 20.",
		"allow_changes": "Whether Operator may fill in forms and save in the test account. Off by default.",
	}
}

/*
unexposedDocsFromArticleCapturesIndex returns the entries of the
screenshots in articles.
*/
func unexposedDocsFromArticleCapturesIndex() map[string]Doc {
	capture := "The screenshot's id, such as acap_01h2xcejqtf2nbrexx3vqjhp41."

	return map[string]Doc{
		"article-captures.index": {
			Title:   "Find the screenshots among pictures",
			Use:     "Finds which of an article's pictures Operator took, so their marks can be changed.",
			Returns: "the screenshots, each with its marks, crop and earlier pictures.",
			Params: map[string]string{
				"paths": "The pictures' addresses in the article, such as /help-images/1b2c.png.",
			},
		},
		"article-captures.update": {
			Title:   "Mark a screenshot",
			Use:     "Draws a screenshot again with other marks and another crop, as a new picture.",
			Returns: "the screenshot, with the new picture's address in path.",
			Params: map[string]string{
				"capture": capture,
				"marks":   "Every mark to draw, at most 20, placed in the picture's own size.",
				"crop":    "The part of the picture readers see. Leave it out to show all of it.",
			},
		},
		"article-captures.original.show": {
			Title:   "Show a screenshot without its marks",
			Use:     "Shows the clean picture the marks are drawn on, which can hold what a blur hides.",
			Returns: "a PNG.",
			Params:  map[string]string{"capture": capture},
		},
		"article-captures.retakes.store": {
			Title:   "Take a screenshot again",
			Use:     "Goes back to the same page of the product and takes the picture again, marks included.",
			Returns: "the screenshot, with the new picture's address in path.",
			Params:  map[string]string{"capture": capture},
		},
	}
}
