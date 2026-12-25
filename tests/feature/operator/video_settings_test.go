package operator_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/tests"
)

const videoSettings = "/api/v1/video-settings"

func TestVideoSettings(t *testing.T) {
	t.Parallel()

	t.Run("start with a voice and a look, and change one at a time", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)

		start := d.Owner.GetJSON(videoSettings).AssertOK()
		start.AssertJSONPath("data.language", "en")
		start.AssertJSONPath("videos_available", false)
		assert.NotEmpty(t, start.String("data.voice"))
		assert.NotEmpty(t, start.String("options.voices.0.name"))

		d.Owner.PatchJSON(videoSettings, map[string]any{
			"language": "es", "backdrop": "night", "accent": "#2563eb", "caption_font": "lora", "caption_box": "none",
			"pronunciations": []map[string]any{{"word": "HMAC", "say": "H-mac"}},
		}).AssertOK()

		now := d.Owner.GetJSON(videoSettings).AssertOK()
		now.AssertJSONPath("data.language", "es")
		now.AssertJSONPath("data.backdrop", "night")
		now.AssertJSONPath("data.captions", "box")
		now.AssertJSONPath("data.caption_font", "lora")
		now.AssertJSONPath("data.caption_box", "none")
		now.AssertJSONPath("data.caption_color", start.String("data.caption_color"))
		now.AssertJSONPath("data.pronunciations.0.say", "H-mac")
		now.AssertJSONPath("data.voice", start.String("data.voice"))
	})

	t.Run("refuse what is not on offer", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)

		for field, value := range map[string]string{
			"voice": "nobody", "language": "xx", "backdrop": "plaid", "captions": "sideways", "accent": "green",
			"music": "polka", "caption_font": "wingdings", "caption_size": "huge", "caption_color": "white",
			"caption_box": "glass",
		} {
			d.Owner.PatchJSON(videoSettings, map[string]any{field: value}).AssertValidationError(field)
		}
	})

	t.Run("take the workspace's own music, and play it back", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		song := append([]byte("ID3"), make([]byte, 64)...)
		send := func(name string, contents []byte) *testkit.Response {
			return d.Owner.PostForm(videoSettings+"/music", testkit.FormFile{
				Field: "music", Name: name, Contents: contents,
			}, nil)
		}

		send("notes.txt", []byte("Not a song.")).AssertValidationError("music")
		kept := send("our song.mp3", song).AssertCreated()
		kept.AssertJSONPath("data.music", "own")
		kept.AssertJSONPath("data.music_name", "our song.mp3")

		assert.Equal(t, song, d.Owner.Send("GET", videoSettings+"/music/own", nil).AssertOK().Body)
	})

	t.Run("are changed only by those who manage the workspace's products", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		member, _ := d.Join(t, enums.RoleMember)

		member.PatchJSON(videoSettings, map[string]any{"backdrop": "night"}).AssertForbidden()
	})
}

func TestVideoPreferences(t *testing.T) {
	t.Parallel()
	const preferences = "/api/v1/video-preferences"
	k := newDesk(t)
	owner := k.d.Owner
	owner.GetJSON(preferences).AssertOK().AssertJSONPath("data", []any{})

	d := k.filmCrew(says(tools(call("save_video_preference", map[string]any{
		"kind": "launch", "wishes": "End with Try it today.", "look": map[string]any{
			"backdrop": "sunset", "caption_color": "#fde68a",
		},
	}))), nil, slides)
	k.withProduct(d)
	k.withVideos()
	k.ask(k.thread(""), "Launch videos end with Try it today, on the sunset background").AssertOK()

	kept := owner.GetJSON(preferences).AssertOK()
	kept.AssertJSONPath("data.0.kind", "launch")
	kept.AssertJSONPath("data.0.wishes", "End with Try it today.")
	kept.AssertJSONPath("data.0.backdrop", "sunset")
	kept.AssertJSONPath("data.0.caption_color", "#fde68a")

	/* Rewording leaves the look, and only what is kept can be reworded. */
	owner.PatchJSON(preferences+"/launch", map[string]any{"wishes": "End with Start free."}).AssertOK().
		AssertJSONPath("data.wishes", "End with Start free.").AssertJSONPath("data.backdrop", "sunset")
	owner.PatchJSON(preferences+"/teaser", map[string]any{"wishes": "Short."}).AssertNotFound()

	owner.Delete(preferences + "/launch").AssertNoContent()
	owner.GetJSON(preferences).AssertOK().AssertJSONPath("data", []any{})
}
