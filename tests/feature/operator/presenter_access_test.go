package operator_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/drivers/llm/fake"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
TestPresentersOnTheWorkspacesKey covers presenters where each workspace
brings the key for their clips: off until turned on, refused with the way to
turn them on, and each video they are in counted as any other.
*/
func TestPresentersOnTheWorkspacesKey(t *testing.T) {
	t.Parallel()

	read := tools(call("read_videos", map[string]any{}))
	crew := func(t *testing.T, script func(int, string) fake.Step, steps ...fake.Step) (*desk, *director, *studio) {
		t.Helper()
		k := newDesk(t)
		d := k.filmCrew(says(steps...), nil, script)
		k.withProduct(d)
		k.withVideos()
		s := k.withPresenters()
		k.onOwnKey()
		return k, d, s
	}

	t.Run("are off until a workspace turns them on", func(t *testing.T) {
		t.Parallel()
		k, _, _ := crew(t, presented)

		k.d.Owner.GetJSON(videoSettings).AssertOK().AssertJSONPath("presenters_enabled", false).
			AssertJSONPath("presenters_available", false).AssertJSONPath("presenter_video_fee_usd", 0)
		k.d.Owner.PostJSON(presentersPath, testkit.JSON{"description": greyWoman}).AssertStatus(409).
			AssertJSONPath("code", "presenters_need_key")
		k.d.Owner.PatchJSON(videoSettings, testkit.JSON{"presenters_enabled": true}).AssertStatus(409).
			AssertJSONPath("code", "presenters_need_key")

		k.switchPresenters(true)
		k.d.Owner.GetJSON(videoSettings).AssertOK().AssertJSONPath("presenters_enabled", true).
			AssertJSONPath("presenters_available", true)

		k.d.Owner.PatchJSON(videoSettings, testkit.JSON{"presenters_enabled": false}).AssertOK().
			AssertJSONPath("presenters_enabled", false).AssertJSONPath("presenters_available", false)
		k.d.Owner.PostJSON(presentersPath, testkit.JSON{"description": greyWoman}).AssertStatus(409).
			AssertJSONPath("code", "presenters_off")
	})

	t.Run("are explained in the chat before any video is made without one", func(t *testing.T) {
		t.Parallel()
		k, d, s := crew(t, presented, askedFor("daniel"), reply("Presenters need your own key."))

		k.ask(k.thread(""), "Make an explainer about webhooks with Daniel").AssertOK()

		assert.Contains(t, d.read.String(), "Presenters need your own OpenRouter or Meta Muse key")
		assert.Contains(t, d.read.String(), "Offer the same video without a presenter")
		assert.Equal(t, 0, k.count("SELECT count(*) FROM article_videos"))
		assert.Empty(t, s.said)
	})

	t.Run("leave a video without one alone", func(t *testing.T) {
		t.Parallel()
		k, d, _ := crew(t, slides, explainer(), read)

		k.ask(k.thread(""), "Make an explainer about webhooks").AssertOK()

		assert.Equal(t, 1, k.count("SELECT count(*) FROM article_videos WHERE status = 'ready'"))
		assert.NotContains(t, d.read.String(), "own OpenRouter")
		k.closed(1)
		assert.Equal(t, 1, k.made())
	})

	t.Run("count once for each video and recording, with clips on the workspace's key", func(t *testing.T) {
		t.Parallel()
		k, _, s := crew(t, presented, askedFor("daniel"), read)
		k.switchPresenters(true)

		k.ask(k.thread(""), "Make an explainer about webhooks with Daniel").AssertOK()

		assert.NotEmpty(t, s.said)
		k.closed(1)
		assert.Equal(t, 1, k.made())
		assert.Equal(t, 0, k.count("SELECT count(*) FROM ai_run_steps WHERE provider = 'presenter:muse'"))
		assert.Equal(t, 1, k.count("SELECT count(*) FROM ai_run_steps WHERE provider = 'own:presenter:muse'"))

		var video ids.UUID
		require.NoError(t, k.d.TC.Operator().QueryRow(t.Context(), "SELECT id FROM article_videos").Scan(&video))
		id := models.PublicID(models.PrefixArticleVideo, video)
		k.d.Owner.PostJSON("/api/v1/article-videos/"+id+"/recordings", nil).AssertStatus(202)
		k.closed(2)
		assert.Equal(t, 2, k.made())
	})

	t.Run("are missed when nobody could be put on camera", func(t *testing.T) {
		t.Parallel()
		k, d, s := crew(t, presented, askedFor("daniel"), read)
		k.switchPresenters(true)
		s.offline = true

		k.ask(k.thread(""), "Make an explainer about webhooks with Daniel").AssertOK()

		assert.Contains(t, d.read.String(), "The presenter is not in it at all")
		assert.Contains(t, d.read.String(), "check billing and credit with that provider")
		k.closed(1)
		assert.Equal(t, 1, k.made())
	})

	t.Run("are refused with every other video once the free ones are used", func(t *testing.T) {
		t.Parallel()
		k, d, s := crew(t, slides, explainer(), reply("The free videos are used."))
		v := k.d.TC.App.Actions.OperatorAgent.Engine.Services.Videos
		v.Allowed = func(context.Context, ids.UUID) error { return exceptions.ErrFreeVideosUsed }

		k.ask(k.thread(""), "Make an explainer about webhooks").AssertOK()

		assert.Contains(t, d.read.String(), "An admin can add a card under Settings, Billing")
		assert.Equal(t, 0, k.count("SELECT count(*) FROM article_videos"))
		assert.Empty(t, s.said)
	})
}
