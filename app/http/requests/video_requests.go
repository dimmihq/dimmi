/*
|--------------------------------------------------------------------------
| Video Requests
|--------------------------------------------------------------------------
|
| The inputs of the video settings endpoints.
|
*/

package requests

import (
	fhttp "github.com/dimmihq/dimmi/framework/http"
)

/*
VideoPronunciationInput is a word of the workspace's own and how it is said.
*/
type VideoPronunciationInput struct {
	Word string `json:"word" validate:"required,max=60"`
	Say  string `json:"say"  validate:"required,max=60"`
}

/*
UpdateVideoSettingsRequest is the input of PATCH /video-settings. Fields
left out stay as they are; an empty music plays none and an empty presenter
puts nobody on camera. The caption box is a color, or none for words
without a box. Presenters are turned on once a key for their clips passed its
check.
*/
type UpdateVideoSettingsRequest struct {
	Body struct {
		Voice          *string                    `json:"voice,omitempty"          validate:"omitempty,max=40"`
		Language       *string                    `json:"language,omitempty"       validate:"omitempty,max=10"`
		Backdrop       *string                    `json:"backdrop,omitempty"       validate:"omitempty,max=40"`
		Captions       *string                    `json:"captions,omitempty"       validate:"omitempty,max=40"`
		Accent         *string                    `json:"accent,omitempty"         validate:"omitempty,max=7"`
		Music          *string                    `json:"music,omitempty"          validate:"omitempty,max=40"`
		CaptionFont    *string                    `json:"caption_font,omitempty"   validate:"omitempty,max=40"`
		CaptionSize    *string                    `json:"caption_size,omitempty"   validate:"omitempty,max=40"`
		CaptionColor   *string                    `json:"caption_color,omitempty"  validate:"omitempty,max=7"`
		CaptionBox     *string                    `json:"caption_box,omitempty"    validate:"omitempty,max=7"`
		Pronunciations *[]VideoPronunciationInput `json:"pronunciations,omitempty" validate:"omitempty,max=100,dive"`
		Presenter      *string                    `json:"presenter,omitempty"      validate:"omitempty,max=60"`
		PresenterPlace *string                    `json:"presenter_place,omitempty" validate:"omitempty,max=40"`
		PresenterStyle *string                    `json:"presenter_style,omitempty" validate:"omitempty,max=40"`
		Presenters     *bool                      `json:"presenters_enabled,omitempty"`
	}
}

/*
StoreVideoMusicRequest is the input of POST /video-settings/music: a
multipart form with the sound file in the music field.
*/
type StoreVideoMusicRequest struct {
	RawBody fhttp.MultipartForm
}

/*
VideoTrackRequest names music to listen to: a track, or own.
*/
type VideoTrackRequest struct {
	Track string `path:"track"`
}

/*
VideoVoiceRequest names a voice to listen to and the language it speaks.
*/
type VideoVoiceRequest struct {
	Voice    string `path:"voice"`
	Language string `query:"language"`
}
