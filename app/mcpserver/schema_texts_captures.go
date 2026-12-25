/*
|--------------------------------------------------------------------------
| Written Schema Texts: Article Screenshots
|--------------------------------------------------------------------------
|
| What each field of these records means, by schema and field.
|
*/

package mcpserver

/*
schemaTextsCaptures returns the texts of the screenshots taken for
articles and of the marks on them.
*/
func schemaTextsCaptures() map[string]map[string]string {
	return map[string]map[string]string{
		"ArticleCapture": {
			"can_retake":  "Whether the picture can be taken again; false once its product is disconnected.",
			"description": "What the picture was taken to show, in plain words.",
			"elements":    "Where the page's buttons, fields and texts are in the picture, for placing marks on them.",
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
			"at":     "The middle of a number's disc. Without it, it goes where it covers the least.",
			"color":  "The mark's color: red, orange, green, blue or black. Red when left out.",
			"from":   "Where an arrow starts. Give both ends or none; without them it goes where it covers the least.",
			"height": "The height of what the mark is about, in CSS pixels.",
			"kind":   "What is drawn: box, arrow, number, blur or text.",
			"number": "What a number mark shows, from 1 to 99. Left out for other kinds.",
			"size":   "How large the mark is drawn: small, medium or large. Medium when left out.",
			"text":   "What a text label says, up to 60 characters. Left out for other kinds.",
			"to":     "What an arrow points at.",
			"width":  "The width of what the mark is about, in CSS pixels.",
			"x":      "How far what the mark is about is from the picture's left edge, in CSS pixels.",
			"y":      "How far what the mark is about is from the picture's top edge, in CSS pixels.",
		},
		"Spot": {
			"x": "How far the point is from the picture's left edge, in CSS pixels.",
			"y": "How far the point is from the picture's top edge, in CSS pixels.",
		},
		"Crop": {
			"height": "The height of the part shown, in CSS pixels, at least 80.",
			"width":  "The width of the part shown, in CSS pixels, at least 80.",
			"x":      "How far the part shown starts from the picture's left edge, in CSS pixels.",
			"y":      "How far the part shown starts from the picture's top edge, in CSS pixels.",
		},
	}
}
