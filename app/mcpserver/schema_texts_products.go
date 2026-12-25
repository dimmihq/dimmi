/*
|--------------------------------------------------------------------------
| Written Schema Texts: Products
|--------------------------------------------------------------------------
|
| What each field of these records means, by schema and field.
|
*/

package mcpserver

/*
schemaTextsProducts returns the texts of connected products.
*/
func schemaTextsProducts() map[string]map[string]string {
	return map[string]map[string]string{
		"ProductConnection": {
			"address":         "Where the product opens in a browser.",
			"allow_changes":   "Whether Operator may fill in forms and save in the test account.",
			"has_password":    "Whether a password is stored. The password itself is never returned.",
			"hosts":           "Other hosts the product needs, besides those of its addresses.",
			"instructions":    "The admin's notes on signing in or getting around.",
			"last_error":      "Why the last sign-in failed; null once one works.",
			"last_error_at":   "When the last sign-in failed; null when none has.",
			"name":            "What teammates call the product.",
			"sign_in_address": "The sign-in page, when address does not lead there; otherwise null.",
			"signed_in_at":    "When Operator last signed in; null before the first time.",
			"username":        "The email or username of the test account; null when it has none.",
		},
		"ProductConnectionsOutputBody": {
			"browser_available": "Whether this server has a browser to visit products with.",
			"data":              "The connected products.",
			"links":             "Optional URLs for this list. Left out when there are none.",
		},
	}
}
