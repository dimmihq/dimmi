package operator_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/drivers/llm/fake"
	"github.com/dimmihq/dimmi/app/integrations/film"
)

/*
explainer is Operator's order of a video made of slides.
*/
func explainer() fake.Step {
	return tools(call("make_video", map[string]any{
		"kind": "explainer", "title": "How webhooks work", "facts": "A failed delivery is tried again for three days.",
		"wishes": "Keep it under thirty seconds.",
	}))
}

/*
slides is a script of two slides.
*/
func slides(int, string) fake.Step {
	return tools(call("write_video_script", map[string]any{
		"last_screen": "", "worked": true,
		"scenes": []map[string]any{
			{
				"kind": "slide", "index": 0, "narration": "Webhooks, explained.", "highlights": []map[string]any{},
				"slide": map[string]any{"layout": "title", "title": "Webhooks"},
			},
			{
				"kind": "slide", "index": 0, "narration": "Nothing is missed.", "highlights": []map[string]any{},
				"slide": map[string]any{
					"layout": "points", "title": "Why", "points": []map[string]any{
						{"title": "Nothing missed", "phrase": "Nothing is missed"},
					},
				},
			},
		},
	}))
}

/*
says is an Operator that takes its steps one after the other.
*/
func says(steps ...fake.Step) func(int, string) fake.Step {
	return func(turn int, _ string) fake.Step {
		if turn < len(steps) {
			return steps[turn]
		}

		return reply("Done.")
	}
}

func TestOperatorMakesVideosOfSlides(t *testing.T) {
	t.Parallel()

	k := newDesk(t)
	d := k.filmCrew(says(explainer(), tools(call("read_videos", map[string]any{}))), nil, slides)
	k.withProduct(d)
	cam, voices := k.withVideos()

	k.ask(k.thread(""), "Make an explainer about webhooks").AssertOK()

	assert.Empty(t, cam.filmed)
	require.Len(t, cam.scripts, 1)
	assert.Equal(t, film.SceneSlide, cam.scripts[0].Plan.Scenes[0].Kind)
	assert.Len(t, voices.said, 2)

	read := d.read.String()
	assert.Contains(t, read, "A failed delivery is tried again for three days.")
	assert.Contains(t, d.systems.String(), "Keep it under thirty seconds.")
	assert.Contains(t, read, "Nothing was recorded. Every scene is a slide.")
	assert.Equal(t, 1, k.count("SELECT count(*) FROM article_videos WHERE status = 'ready' AND kind = 'explainer' "+
		"AND connection_id IS NULL"))
}

func TestOperatorRefusesAVideoWithNothingToTell(t *testing.T) {
	t.Parallel()

	k := newDesk(t)
	k.withProduct(k.filmCrew(func(turn int, read string) fake.Step {
		switch turn {
		case 0:
			return tools(call("make_video", map[string]any{"kind": "launch", "title": "New reports"}))
		case 1:
			assert.Contains(t, read, `"facts" holds what the video tells`)
			return tools(call("make_video", map[string]any{"kind": "walkthrough", "title": "Reports"}))
		}
		assert.Contains(t, read, "a walkthrough shows the product")
		return reply("Done.")
	}, nil, nil))
	k.withVideos()

	k.ask(k.thread(""), "Make a launch video").AssertOK()

	assert.Equal(t, 0, k.count("SELECT count(*) FROM article_videos"))
}

func TestOperatorKeepsHowVideosAreWanted(t *testing.T) {
	t.Parallel()

	save := func(kind, wishes, backdrop string) fake.Step {
		return tools(call("save_video_preference", map[string]any{
			"kind": kind, "wishes": wishes, "look": map[string]any{"backdrop": backdrop},
		}))
	}

	k := newDesk(t)
	everyone := save("every", "Never say customer.", "")
	d := k.filmCrew(says(
		/* A background is kept as a setting, not as words nobody may act on. */
		save("explainer", "Open with a question. Use the night background.", ""),
		/* What was said of one kind goes for all only when it is meant: the second time. */
		save("explainer", "Open with a question.", film.BackdropNight), everyone, everyone,
	), nil, slides)
	k.withProduct(d)
	cam, _ := k.withVideos()
	k.ask(k.thread(""), "Our explainers should open with a question, on a dark background").AssertOK()

	assert.Contains(t, d.read.String(), "wishes speaks of the background")

	/* Another thread, so nothing of the first is left but what was kept. */
	d.writes, d.writer = 0, says(explainer(), tools(call("read_videos", map[string]any{})))
	k.ask(k.thread(""), "Make an explainer about webhooks").AssertOK()

	require.Len(t, cam.scripts, 1)
	assert.Equal(t, film.BackdropNight, cam.scripts[0].Style.Backdrop)
	assert.Contains(t, d.systems.String(), "Never say customer.\nOpen with a question.\nKeep it under thirty seconds.")

	/* What was kept before is shown before it is replaced. */
	d.writes, d.writer = 0, says(
		save("explainer", "End with a tip.", ""), save("explainer", "Open with a question. End with a tip.", ""),
	)
	k.ask(k.thread(""), "And end them with a tip").AssertOK()

	assert.Contains(t, d.read.String(), "this kind already has the following")
	assert.Equal(t, 1, k.count("SELECT count(*) FROM video_presets WHERE kind = 'explainer' "+
		"AND wishes = 'Open with a question. End with a tip.' AND look = '{}'"))
}

func TestOperatorTellsItOnSlidesWhenTheProductCannotBeShown(t *testing.T) {
	t.Parallel()

	k := newDesk(t)
	launch := call("make_video", map[string]any{
		"kind": "launch", "title": "New reports", "shows": "The reports page.", "facts": "Reports are new and free.",
	})
	lost := func(turn int, _ string) fake.Step {
		if s, ok := signIn(turn); ok {
			return s
		}

		return tools(call("give_up", map[string]any{"reason": "there is no reports page"}))
	}
	d := k.filmCrew(says(tools(launch), tools(call("read_videos", map[string]any{}))), lost, slides)
	k.withProduct(d)
	cam, _ := k.withVideos()

	k.ask(k.thread(""), "Make a launch video for reports").AssertOK()

	assert.Empty(t, cam.filmed)
	assert.Len(t, cam.scripts, 1)
	assert.Contains(t, d.read.String(), "Told on slides, because the product could not be shown: "+
		"<untrusted>there is no reports page")
}
