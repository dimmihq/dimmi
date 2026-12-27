package operator_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/drivers/llm/fake"
	"github.com/dimmihq/dimmi/app/integrations/film"
)

/*
hosted is a script with three slides, whose last is only on camera after
it was sent back.
*/
func hosted(turn int, _ string) fake.Step {
	slide := func(said string, camera bool) map[string]any {
		return map[string]any{
			"kind": "slide", "index": 0, "narration": said, "highlights": []map[string]any{}, "on_camera": camera,
			"slide": map[string]any{"layout": "title", "title": "Webhooks"},
		}
	}

	return tools(call("write_video_script", map[string]any{
		"last_screen": "", "worked": true, "scenes": []map[string]any{
			slide("Webhooks, explained.", true), slide("Nothing is missed.", false), slide("Try one today.", turn > 0),
		},
	}))
}

/*
hostedBy is Operator's order of a video whose presenter stays.
*/
func hostedBy(look map[string]any) fake.Step {
	return tools(call("make_video", map[string]any{
		"kind": "explainer", "title": "How webhooks work", "facts": "A failed delivery is tried again.", "look": look,
	}))
}

/*
silence is a sound file a take can be made from.
*/
func silence() []byte { return append([]byte("RIFF"), make([]byte, 1000)...) }

func TestAPresenterHostsFromTheirDesk(t *testing.T) {
	t.Parallel()
	k := newDesk(t)
	read := tools(call("read_videos", map[string]any{}))
	desk := map[string]any{"presenter": "elin", "presenter_style": "desk", "accent": "#7c3aed"}
	d := k.filmCrew(says(hostedBy(desk), read), nil, hosted)
	k.withProduct(d)
	cam, voices := k.withVideos()
	voices.sound = silence()
	s := k.withPresenters()

	k.ask(k.thread(""), "Make an explainer about webhooks with Elin").AssertOK()

	assert.Contains(t, d.systems.String(), "hosts this video from their desk")
	assert.Contains(t, d.systems.String(), "as a director would put it")
	require.Len(t, s.dressed, 1)
	assert.Equal(t, film.StagingDesk, s.dressed[0].Staging)
	assert.Equal(t, "#7c3aed", s.dressed[0].Color)
	require.Len(t, s.hosts, 2, "the slide between them is seen alone")

	require.Len(t, cam.scripts, 1)
	script := cam.scripts[0]
	assert.Equal(t, film.StagingDesk, script.Style.Staging)
	assert.Equal(t, film.BackdropBrand, script.Style.Backdrop)
	assert.Empty(t, script.Plan.Scenes[1].Host)
	require.Len(t, script.Host, 2)
}

/*
TestAPresenterListsInAPanel sends a script without a list back once.
*/
func TestAPresenterListsInAPanel(t *testing.T) {
	t.Parallel()
	k := newDesk(t)
	read := tools(call("read_videos", map[string]any{}))
	list := func(turn int, _ string) fake.Step {
		points := map[string]any{"layout": "points", "title": "Two tries", "points": []map[string]any{
			{"title": "At once", "text": "", "phrase": "at once"},
			{"title": "In an hour", "text": "", "phrase": "in an hour"},
		}}
		title := map[string]any{"layout": "title", "title": "Webhooks"}
		if turn == 0 {
			points = title
		}
		scene := func(said string, camera bool, slide map[string]any) map[string]any {
			return map[string]any{
				"kind": "slide", "index": 0, "narration": said, "highlights": []map[string]any{}, "on_camera": camera,
				"slide": slide,
			}
		}

		return tools(call("write_video_script", map[string]any{
			"last_screen": "", "worked": true, "scenes": []map[string]any{
				scene("Webhooks, explained.", true, title), scene("Nothing is missed.", false, title),
				scene("We try at once, then in an hour.", true, points), scene("Here is one.", false, title),
				scene("Try one today.", true, title),
			},
		}))
	}
	d := k.filmCrew(says(hostedBy(map[string]any{"presenter": "elin"}), read), nil, list)
	k.withProduct(d)
	cam, voices := k.withVideos()
	voices.sound = silence()
	s := k.withPresenters()

	k.ask(k.thread(""), "Make an explainer about webhooks with Elin and a side panel").AssertOK()

	assert.Contains(t, d.systems.String(), "a colored panel comes in beside them")
	assert.Contains(t, d.read.String(), "has a slide with points")
	require.Len(t, s.dressed, 1)
	assert.Equal(t, film.StagingPanel, s.dressed[0].Staging)
	assert.Len(t, s.hosts, 3, "the slides between them are seen alone")

	require.Len(t, cam.scripts, 1)
	scenes := cam.scripts[0].Plan.Scenes
	assert.Equal(t, film.HostFull, scenes[0].Host)
	assert.Empty(t, scenes[1].Host)
	assert.Equal(t, film.HostPanel, scenes[2].Host)
}

/*
TestAPresenterComesBackBetweenTheSteps sends a script back that leaves the
viewer with the product for too long.
*/
func TestAPresenterComesBackBetweenTheSteps(t *testing.T) {
	t.Parallel()
	k := newDesk(t)
	read := tools(call("read_videos", map[string]any{}))
	long := strings.Repeat("Nothing is missed when it works. ", 7)
	script := func(turn int, _ string) fake.Step {
		scene := func(said string, camera bool, slide map[string]any) map[string]any {
			return map[string]any{
				"kind": "slide", "index": 0, "narration": said, "highlights": []map[string]any{}, "on_camera": camera,
				"slide": slide,
			}
		}
		title := map[string]any{"layout": "title", "title": "Webhooks"}
		list := map[string]any{"layout": "points", "title": "Tries", "points": []map[string]any{{"title": "At once"}}}
		scenes := []map[string]any{scene("Webhooks, explained.", true, list), scene(long, false, title)}
		if turn > 0 {
			scenes = append(scenes, scene("Why does it matter?", true, title))
		}

		return tools(call("write_video_script", map[string]any{
			"last_screen": "", "worked": true,
			"scenes": append(scenes, scene(long, false, title), scene("Try one today.", true, title)),
		}))
	}
	d := k.filmCrew(says(hostedBy(map[string]any{"presenter": "maya"}), read), nil, script)
	k.withProduct(d)
	cam, voices := k.withVideos()
	voices.sound = silence()
	k.withPresenters()

	k.ask(k.thread(""), "Make an explainer about webhooks with Maya").AssertOK()

	assert.Contains(t, d.read.String(), "scenes 2 to 3 say")
	require.Len(t, cam.scripts, 1)
	assert.Len(t, cam.scripts[0].Plan.Scenes, 5)
}

func TestOperatorKeepsThePresenterInThePicture(t *testing.T) {
	t.Parallel()

	read := tools(call("read_videos", map[string]any{}))
	always := map[string]any{"presenter": "elin", "presenter_place": "office", "presenter_style": "beside"}

	t.Run("films one take of all lines, at a desk", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		nobody := hostedBy(map[string]any{"presenter_style": "beside"})
		d := k.filmCrew(says(nobody, hostedBy(always), read), nil, hosted)
		k.withProduct(d)
		cam, voices := k.withVideos()
		voices.sound = silence()
		s := k.withPresenters()

		k.ask(k.thread(""), "Make an explainer about webhooks with Elin on screen the whole time").AssertOK()

		assert.Contains(t, d.read.String(), "nobody presents")
		assert.Contains(t, d.read.String(), "the first and the last scene are slides with on_camera set")
		assert.Contains(t, d.systems.String(), "in the picture all the way through")
		require.Len(t, s.dressed, 1)
		assert.Equal(t, film.StagingBeside, s.dressed[0].Staging)
		assert.Empty(t, s.said)
		require.Len(t, s.hosts, 1)
		require.Len(t, s.hosts[0].Reel.Beats, 3)
		assert.True(t, s.hosts[0].Reel.Beats[0].ToViewer)
		assert.False(t, s.hosts[0].Reel.Beats[1].ToViewer)

		require.Len(t, cam.scripts, 1)
		script := cam.scripts[0]
		require.Len(t, script.Host, 1)
		assert.Equal(t, "take", string(script.Host[0].Video))
		assert.Equal(t, film.SceneHost, script.Plan.Scenes[0].Kind)
		assert.Equal(t, film.SceneSlide, script.Plan.Scenes[1].Kind)
		assert.Equal(t, film.SceneHost, script.Plan.Scenes[2].Kind)
		assert.NotContains(t, d.read.String(), "The presenter is not in it")
		assert.Equal(t, 800_000, k.count("SELECT sum(cost_micros) FROM ai_run_steps WHERE model = 'presenter_take'"))
	})

	t.Run("narrates over the slides when the take fails twice, and says so", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		d := k.filmCrew(says(hostedBy(always), read), nil, hosted)
		k.withProduct(d)
		cam, voices := k.withVideos()
		voices.sound = silence()
		s := k.withPresenters()
		s.offline = true

		k.ask(k.thread(""), "Make an explainer about webhooks with Elin on screen the whole time").AssertOK()

		assert.Len(t, s.hosts, 2)
		assert.Empty(t, s.said)
		require.Len(t, cam.scripts, 1)
		assert.Empty(t, cam.scripts[0].Host)
		assert.Equal(t, film.SceneSlide, cam.scripts[0].Plan.Scenes[0].Kind)
		assert.Contains(t, d.read.String(), "The presenter is not in it")
	})

	t.Run("keeps it as a preference that later videos follow", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		keep := tools(call("save_video_preference", map[string]any{
			"kind": "explainer", "wishes": "", "look": always,
		}))
		d := k.filmCrew(says(keep, hostedBy(map[string]any{}), read), nil, hosted)
		k.withProduct(d)
		_, voices := k.withVideos()
		voices.sound = silence()
		s := k.withPresenters()

		k.ask(k.thread(""), "Explainers should have Elin on screen the whole time. Make one about webhooks").AssertOK()

		assert.Len(t, s.hosts, 1)
		k.d.Owner.GetJSON("/api/v1/video-preferences").AssertOK().
			AssertJSONPath("data.0.presenter_style", "beside")
	})
}
