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
			"language": "es", "backdrop": "night", "accent": "#2563eb",
			"pronunciations": []map[string]any{{"word": "HMAC", "say": "H-mac"}},
		}).AssertOK()

		now := d.Owner.GetJSON(videoSettings).AssertOK()
		now.AssertJSONPath("data.language", "es")
		now.AssertJSONPath("data.backdrop", "night")
		now.AssertJSONPath("data.pronunciations.0.say", "H-mac")
		now.AssertJSONPath("data.voice", start.String("data.voice"))
	})

	t.Run("refuse what is not on offer", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)

		for field, value := range map[string]string{
			"voice": "nobody", "language": "xx", "backdrop": "plaid", "captions": "sideways", "accent": "green",
			"music": "polka",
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
