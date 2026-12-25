/*
|--------------------------------------------------------------------------
| Written Schema Texts: Products And Article Screenshots
|--------------------------------------------------------------------------
|
| What each field of these records means, by schema and field.
|
*/

package mcpserver

/*
schemaTextsProducts returns the texts of connected products and of the
screenshots taken of them.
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
		"ArticleCapture": {
			"can_retake":  "Whether the picture can be taken again; false once its product is disconnected.",
			"description": "What the picture was taken to show, in plain words.",
			"height":      "The clean picture's height in CSS pixels.",
			"marks":       "The marks drawn on the picture, placed in the clean picture's own size.",
			"page_title":  "The title of the product's page when the picture was taken.",
			"path":        "Where readers load the newest picture from, marks included.",
			"paths":       "Every address the picture has had, oldest first.",
			"status":      "How taking it went: pending, ready or failed.",
			"taken_at":    "When the picture was taken; null until it was.",
			"width":       "The clean picture's width in CSS pixels.",
		},
		"Mark": {
			"height": "The height of what the mark is about, in CSS pixels.",
			"kind":   "What is drawn: box, arrow, number or blur.",
			"number": "What a number mark shows, from 1 to 99. Left out for other kinds.",
			"width":  "The width of what the mark is about, in CSS pixels.",
			"x":      "How far what the mark is about is from the picture's left edge, in CSS pixels.",
			"y":      "How far what the mark is about is from the picture's top edge, in CSS pixels.",
		},
		"Crop": {
			"height": "The height of the part shown, in CSS pixels, at least 80.",
			"width":  "The width of the part shown, in CSS pixels, at least 80.",
			"x":      "How far the part shown starts from the picture's left edge, in CSS pixels.",
			"y":      "How far the part shown starts from the picture's top edge, in CSS pixels.",
		},
	}
}
