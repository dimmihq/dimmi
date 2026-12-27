/*
|--------------------------------------------------------------------------
| Video Preference Resource
|--------------------------------------------------------------------------
|
| How the dashboard sees what Operator keeps to for a kind of video.
|
*/

package resources

import "github.com/dimmihq/dimmi/app/actions/videos"

/*
VideoPreference is what Operator keeps to when it makes a kind of video:
what a teammate said, and what looks or sounds different from the
settings. Its fields are empty where the settings hold.
*/
type VideoPreference struct {
	Object   string `json:"object"`
	Kind     string `json:"kind"`
	Wishes   string `json:"wishes"`
	Voice    string `json:"voice"`
	Language string `json:"language"`
	Backdrop string `json:"backdrop"`
	Captions string `json:"captions"`
	Accent   string `json:"accent"`
	Music    string `json:"music"`

	Presenter      string `json:"presenter"`
	PresenterPlace string `json:"presenter_place"`
	PresenterStyle string `json:"presenter_style"`
	CaptionFont    string `json:"caption_font"`
	CaptionSize    string `json:"caption_size"`
	CaptionColor   string `json:"caption_color"`
	CaptionBox     string `json:"caption_box"`
}

/*
NewVideoPreference shapes a preference for the dashboard.
*/
func NewVideoPreference(p videos.Preset) VideoPreference {
	return VideoPreference{
		Object: "video_preference", Kind: p.Kind, Wishes: p.Wishes, Voice: p.Look.Voice, Language: p.Look.Language,
		Backdrop: p.Look.Backdrop, Captions: p.Look.Captions, Accent: p.Look.Accent, Music: p.Look.Music,
		Presenter: p.Look.Presenter, PresenterPlace: p.Look.PresenterPlace, PresenterStyle: p.Look.PresenterStyle,
		CaptionFont: p.Look.CaptionFont, CaptionSize: p.Look.CaptionSize, CaptionColor: p.Look.CaptionColor,
		CaptionBox: p.Look.CaptionBox,
	}
}
