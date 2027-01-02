/*
|--------------------------------------------------------------------------
| Tool Catalog: Narrated Videos
|--------------------------------------------------------------------------
|
| How videos sound and look is chosen by listening and looking, and a
| video is made again from the article it is in. Both are done in the
| dashboard. An agent can only find the videos there are.
|
*/

package mcpserver

import "maps"

/*
unexposedVideoDocs returns the entries of videos and their settings.
*/
func unexposedVideoDocs() map[string]Doc {
	out := unexposedDocsFromVideoSettingsShow()
	maps.Copy(out, unexposedDocsFromVideoPresentersIndex())
	maps.Copy(out, unexposedDocsFromArticleVideosIndex())
	maps.Copy(out, unexposedDocsFromVideoPreferencesIndex())

	return out
}

/*
unexposedDocsFromVideoSettingsShow returns the entries of the settings.
*/
func unexposedDocsFromVideoSettingsShow() map[string]Doc {
	return map[string]Doc{
		"video-settings.show": {
			Title:   "Show the video settings",
			Use:     "Shows how the workspace's narrated videos sound and look, and everything to choose from.",
			Returns: "the settings, the options, and whether this server can make videos and has presenters.",
			Beside:  []string{"videos_available", "presenters_available", "options"},
		},
		"video-settings.update": {
			Title:   "Change the video settings",
			Use:     "Changes the fields sent and leaves the rest. Videos made before keep how they sound and look.",
			Returns: "the settings.",
			Params: map[string]string{
				"voice":              "The narrator's key, such as ethan.",
				"language":           "The code of the language that is spoken, such as en.",
				"backdrop":           "What is behind the product: soft, sunset, night, paper, brand or none.",
				"captions":           "Where captions go: below, box or off.",
				"caption_font":       "The key of the font captions are written in, such as inter.",
				"caption_size":       "How large captions are: small, medium or large.",
				"caption_color":      "The color of the words in captions, such as #ffffff.",
				"caption_box":        "The color of the box behind captions, such as #111827, or none for no box.",
				"accent":             "The color things are pointed out in, such as #2563eb.",
				"music":              "A track's key, own for the uploaded file, or empty for none.",
				"presenter":          "Who is on camera: a presenter's key or id, or empty for nobody.",
				"presenter_place":    "Where the presenter is: studio, office or home.",
				"presenter_style":    "How the presenter appears: desk, panel, beside, front, corner or opening.",
				"presenters_enabled": "Turns presenters on or off. On needs a checked OpenRouter or Meta key.",
				"pronunciations": "Every word of the workspace's own and how it is said, at most 100. Replaces the " +
					"list.",
			},
		},
		"video-settings.music.store": {
			Title:   "Upload music for videos",
			Use:     "Keeps a sound file of up to 15 MB and plays it under the videos from now on.",
			Returns: "the settings.",
		},
		"video-settings.music.show": {
			Title:   "Listen to music",
			Use:     "Plays a track, or the workspace's own music.",
			Returns: "a sound file.",
			Params:  map[string]string{"track": "The track's key, or own."},
		},
		"video-settings.voices.show": {
			Title:   "Listen to a voice",
			Use:     "Plays a voice saying one sentence.",
			Returns: "an MP3.",
			Params: map[string]string{
				"voice": "The voice's key, such as ethan.", "language": "The code of the language it speaks.",
			},
		},
	}
}

/*
unexposedDocsFromVideoPresentersIndex returns the entries of the people
who present videos.
*/
func unexposedDocsFromVideoPresentersIndex() map[string]Doc {
	one := "The presenter's id, such as vprs_01h2xcejqtf2nbrexx3vqjhp41."

	return map[string]Doc{
		"video-presenters.index": {
			Title:   "List your own presenters",
			Use:     "Lists the people the workspace had drawn to present its videos.",
			Returns: "the presenters, oldest first.",
		},
		"video-presenters.store": {
			Title:   "Describe a presenter",
			Use:     "Has four pictures of a described person drawn to choose from, which takes about a minute.",
			Returns: "the presenter, whose status changes to choosing once the pictures are there.",
			Params:  map[string]string{"description": "What the person looks like, in 10 to 600 letters."},
		},
		"video-presenters.update": {
			Title:   "Choose a presenter's picture",
			Use:     "Keeps one of the pictures and gives the presenter a name.",
			Returns: "the presenter.",
			Params: map[string]string{
				"presenter": one, "picture": "Which picture to keep, counted from 0.",
				"name": "What the presenter is called.",
			},
		},
		"video-presenters.destroy": {
			Title:   "Delete a presenter",
			Use:     "Deletes one of your own presenters. Videos made before keep them.",
			Returns: "nothing.",
			Params:  map[string]string{"presenter": one},
		},
		"video-presenters.pictures.show": {
			Title:   "Show a presenter's picture",
			Use:     "Shows one picture of a presenter.",
			Returns: "a JPEG.",
			Params: map[string]string{
				"presenter": "The presenter's id, or the key of one that comes with dimmi.",
				"picture":   "Which picture, counted from 0.",
			},
		},
	}
}

/*
unexposedDocsFromVideoPreferencesIndex returns the entries of what
Operator keeps to for each kind of video.
*/
func unexposedDocsFromVideoPreferencesIndex() map[string]Doc {
	kind := "The kind of video, such as launch, or every for all kinds."

	return map[string]Doc{
		"video-preferences.index": {
			Title:   "Show how videos are wanted",
			Use:     "Shows what Operator keeps to for each kind of video, as teammates told it.",
			Returns: "the preferences, one for each kind something was said about.",
		},
		"video-preferences.update": {
			Title:   "Reword how videos are wanted",
			Use:     "Changes what is kept in words for a kind of video, and leaves how it looks and sounds.",
			Returns: "the preference.",
			Params:  map[string]string{"kind": kind, "wishes": "Everything the workspace wants, in plain words."},
		},
		"video-preferences.destroy": {
			Title:   "Forget how videos are wanted",
			Use:     "Forgets what is kept for a kind of video. The next one follows the usual form and the settings.",
			Returns: "nothing.",
			Params:  map[string]string{"kind": kind},
		},
	}
}

/*
unexposedDocsFromArticleVideosIndex returns the entries of the videos in
articles.
*/
func unexposedDocsFromArticleVideosIndex() map[string]Doc {
	video := map[string]string{"video": "The video's id, such as avid_01h2xcejqtf2nbrexx3vqjhp41."}

	return map[string]Doc{
		"article-videos.index": {
			Title:   "Find the videos Operator made",
			Use:     "Finds which of an article's videos Operator made, so they can be recorded again.",
			Returns: "the videos, each with its earlier versions.",
			Params: map[string]string{
				"paths": "The videos' addresses in the article, such as /help-videos/1b2c.mp4.",
			},
		},
		"article-videos.show": {
			Title:   "Show a video",
			Use:     "Shows where the making of a video is.",
			Returns: "the video, with failure saying why when it could not be made.",
			Params:  video,
		},
		"article-videos.recordings.store": {
			Title:   "Record a video again",
			Use:     "Records the same steps again with today's product and settings, which takes a few minutes.",
			Returns: "the video, whose path changes once the new version is there.",
			Params:  video,
		},
	}
}

/*
excludedVideos names what makes a video or settles how one will be, which
is no tool at all.
*/
func excludedVideos() map[string]string {
	const reason = "Videos, voices and presenters are made and set up in the dashboard: Claude's store lists no " +
		"connector that makes them or prepares them."

	return map[string]string{
		"article-videos.recordings.store": reason,
		"video-presenters.index":          reason,
		"video-presenters.store":          reason,
		"video-presenters.update":         reason,
		"video-presenters.destroy":        reason,
		"video-presenters.pictures.show":  reason,
		"video-preferences.index":         reason,
		"video-preferences.update":        reason,
		"video-preferences.destroy":       reason,
		"video-settings.show":             reason,
		"video-settings.update":           reason,
		"video-settings.music.store":      reason,
		"video-settings.music.show":       reason,
		"video-settings.voices.show":      reason,
	}
}
