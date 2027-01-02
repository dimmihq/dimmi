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
			"accent": "The color of the videos, such as #2563eb: highlights, clicks and the presenter's set." +
				" Starts as the help center's color.",
			"backdrop":      "What is behind the product: soft, sunset, night, paper, brand or none.",
			"captions":      "Where captions go: below the product, box for on the video, or off.",
			"caption_font":  "The key of the font captions are written in.",
			"caption_size":  "How large captions are: small, medium or large.",
			"caption_color": "The color of the words in captions, such as #ffffff.",
			"caption_box":   "The color of the box behind captions, such as #111827, or none for no box.",
			"language":      "The language narration is spoken in, as a code such as en.",
			"music":         "The key of the track that plays; own for the uploaded file, empty for none.",
			"music_name":    "The name of the uploaded file; empty when there is none.",
			"presenter": "Who is on camera: the key of a presenter that comes with dimmi, the id of one of your own, " +
				"or empty for nobody.",
			"presenter_place": "Where the presenter is: studio, office or home.",
			"presenter_style": "How the presenter appears: desk, panel, beside, front, corner or opening.",
			"pronunciations":  "The words the voice says another way than they are written.",
			"voice":           "The key of the voice that narrates.",
		},
		"VideoSettingsOutputBody": videoServerTexts(),
		"VideoOptions":            videoOptionTexts(),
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

/*
videoServerTexts says what the server and the workspace can make.
*/
func videoServerTexts() map[string]string {
	return map[string]string{
		"presenters_available": "Whether this server can put a presenter on camera.",
		"presenters_enabled":   "Whether presenters are turned on for the workspace.",
		"presenters_key_ready": "Whether there is a key that makes clips of a presenter and passed its check.",
		"presenter_video_fee_usd": "The flat price of a video with a presenter in US dollars, on top of what its " +
			"models cost; 0 on a self-hosted server.",
		"videos_available": "Whether this server has a recorder and a voice to make videos with.",
	}
}

/*
videoOptionTexts says what there is to choose from.
*/
func videoOptionTexts() map[string]string {
	return map[string]string{
		"backdrops":        "What can be behind the product, the default first.",
		"captions":         "Where captions can go, the default first.",
		"caption_fonts":    "The fonts captions can be written in, the default first.",
		"caption_sizes":    "How large captions can be, the default first.",
		"languages":        "The languages narration can be spoken in, the default first.",
		"presenters":       "The presenters that come with dimmi.",
		"presenter_places": "Where a presenter can be, the default first.",
		"presenter_styles": "The ways a presenter can appear, the default first.",
		"tracks":           "The background tracks that come with dimmi.",
		"voices":           "The voices to pick from, the default first.",
	}
}

/*
schemaTextsPresenters says what the parts of a presenter and of the other
things to choose from are.
*/
func schemaTextsPresenters() map[string]map[string]string {
	return map[string]map[string]string{
		"VideoChoice": {
			"about":  "A few words on what it is like. Left out when there are none.",
			"key":    "What the setting is set to when it is picked.",
			"name":   "What it is called.",
			"sample": "What a voice says as its sample in this language. Left out for anything but a language.",
		},
		"VideoPresenterChoice": {
			"key":   "What the setting is set to when they are picked.",
			"name":  "What they are called.",
			"voice": "The key of the voice that suits them.",
		},
		"VideoPresenter": {
			"description": "What they look like, as a teammate described them.",
			"failure":     "Why they could not be drawn; null when they were.",
			"name":        "What they are called; empty until a picture is chosen.",
			"picture":     "Which picture was chosen, counted from 0; null until one is.",
			"pictures":    "How many pictures there are to choose from.",
			"status":      "Where they are: drawing, choosing, ready or failed.",
		},
	}
}

func videoPreferenceTexts() map[string]string {
	return map[string]string{
		"accent":          "The color of highlights for this kind; empty follows the settings.",
		"backdrop":        "What is behind the product for this kind; empty follows the settings.",
		"captions":        "Where captions go for this kind; empty follows the settings.",
		"caption_font":    "The font of captions for this kind; empty follows the settings.",
		"caption_size":    "How large captions are for this kind; empty follows the settings.",
		"caption_color":   "The color of the words in captions for this kind; empty follows the settings.",
		"caption_box":     "The color of the box behind captions for this kind, or none; empty follows the settings.",
		"kind":            "The kind of video it is for, or every for all of them.",
		"language":        "The language this kind is spoken in; empty follows the settings.",
		"music":           "The track for this kind, or none; empty follows the settings.",
		"presenter":       "Who presents this kind on camera, or none; empty follows the settings.",
		"presenter_place": "Where the presenter stands for this kind; empty follows the settings.",
		"presenter_style": "How the presenter appears for this kind; empty follows the settings.",
		"voice":           "The voice for this kind; empty follows the settings.",
		"wishes":          "What the workspace wants, in the words Operator keeps to.",
	}
}
