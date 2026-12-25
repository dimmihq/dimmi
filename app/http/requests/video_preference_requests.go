/*
|--------------------------------------------------------------------------
| Video Preference Requests
|--------------------------------------------------------------------------
|
| The inputs of the endpoints of what Operator keeps to for videos.
|
*/

package requests

/*
VideoPreferencesRequest is the empty input of GET /video-preferences.
*/
type VideoPreferencesRequest struct{}

/*
VideoPreferenceRequest names a kind of video, or every for all of them.
*/
type VideoPreferenceRequest struct {
	Kind string `path:"kind"`
}

/*
UpdateVideoPreferenceRequest is the input of PATCH
/video-preferences/{kind}: what the workspace wants, in words.
*/
type UpdateVideoPreferenceRequest struct {
	Kind string `path:"kind"`
	Body struct {
		Wishes string `json:"wishes" validate:"max=2000"`
	}
}
