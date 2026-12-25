/*
|--------------------------------------------------------------------------
| Written Schema Texts: Narrated Videos
|--------------------------------------------------------------------------
|
| What each field of these records means, by schema and field.
|
*/

package mcpserver

/*
schemaTextsVideos returns the texts of narrated videos and of how they
sound and look.
*/
func schemaTextsVideos() map[string]map[string]string {
	return map[string]map[string]string{
		"VideoPreference": videoPreferenceTexts(),
		"ArticleVideo": {
			"can_remake": "Whether the video can be recorded again; false once its product is disconnected.",
			"kind": "What kind of video it is: guide, launch, walkthrough, explainer, comparison, overview " +
				"or teaser.",
			"failure": "Why the last recording did not work; null when it did.",
			"path":    "Where readers load the newest video from; empty before there is one.",
			"paths":   "Every address the video has had, oldest first.",
			"seconds": "How long the video is.",
			"status": "Where the making of it is: rehearsing, waiting, recording, writing, speaking, rendering, " +
				"ready or failed.",
			"title": "What the video is called in its article.",
		},
		"VideoSettings": {
			"accent":         "The color of highlights and clicks, such as #2563eb.",
			"backdrop":       "What is behind the product: soft, sunset, night, paper, brand or none.",
			"captions":       "Where captions go: below the product, box for on the video, or off.",
			"caption_font":   "The key of the font captions are written in.",
			"caption_size":   "How large captions are: small, medium or large.",
			"caption_color":  "The color of the words in captions, such as #ffffff.",
			"caption_box":    "The color of the box behind captions, such as #111827, or none for no box.",
			"language":       "The language narration is spoken in, as a code such as en.",
			"music":          "The key of the track that plays; own for the uploaded file, empty for none.",
			"music_name":     "The name of the uploaded file; empty when there is none.",
			"pronunciations": "The words the voice says another way than they are written.",
			"voice":          "The key of the voice that narrates.",
		},
		"VideoSettingsOutputBody": {
			"videos_available": "Whether this server has a recorder and a voice to make videos with.",
		},
		"VideoOptions": videoOptionTexts(),
		"VideoChoice": {
			"about":  "A few words on what it is like. Left out when there are none.",
			"key":    "What the setting is set to when it is picked.",
			"name":   "What it is called.",
			"sample": "What a voice says as its sample in this language. Left out for anything but a language.",
		},
		"VideoPronunciation": {
			"say":  "How the word sounds, spelled the way it is read.",
			"word": "The word as it is written.",
		},
		"VideoPronunciationInput": {
			"say":  "How the word sounds, spelled the way it is read.",
			"word": "The word as it is written.",
		},
	}
}

func videoPreferenceTexts() map[string]string {
	return map[string]string{
		"accent":        "The color of highlights for this kind; empty follows the settings.",
		"backdrop":      "What is behind the product for this kind; empty follows the settings.",
		"captions":      "Where captions go for this kind; empty follows the settings.",
		"caption_font":  "The font of captions for this kind; empty follows the settings.",
		"caption_size":  "How large captions are for this kind; empty follows the settings.",
		"caption_color": "The color of the words in captions for this kind; empty follows the settings.",
		"caption_box":   "The color of the box behind captions for this kind, or none; empty follows the settings.",
		"kind":          "The kind of video it is for, or every for all of them.",
		"language":      "The language this kind is spoken in; empty follows the settings.",
		"music":         "The track for this kind, or none; empty follows the settings.",
		"voice":         "The voice for this kind; empty follows the settings.",
		"wishes":        "What the workspace wants, in the words Operator keeps to.",
	}
}

func videoOptionTexts() map[string]string {
	return map[string]string{
		"backdrops":     "What can be behind the product, the default first.",
		"captions":      "Where captions can go, the default first.",
		"caption_fonts": "The fonts captions can be written in, the default first.",
		"caption_sizes": "How large captions can be, the default first.",
		"languages":     "The languages narration can be spoken in, the default first.",
		"tracks":        "The background tracks that come with dimmi.",
		"voices":        "The voices to pick from, the default first.",
	}
}
