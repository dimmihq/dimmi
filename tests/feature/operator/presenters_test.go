package operator_test

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/drivers/llm/fake"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/integrations/film"
	"github.com/dimmihq/dimmi/app/integrations/presenter"
	"github.com/dimmihq/dimmi/app/models"
)

const (
	presentersPath = "/api/v1/video-presenters"
	greyWoman      = "A woman in her forties with short grey hair"
)

/*
studio draws, dresses and films presenters without a model. Fails is what
drawing ends with, and offline has every clip fail.
*/
type studio struct {
	mu      sync.Mutex
	fails   error
	offline bool
	drew    []string
	dressed []presenter.Dressing
	said    []presenter.Saying
	hosts   []presenter.Hosting
}

func (s *studio) Draw(_ context.Context, _ presenter.Access, who string, versions int) (presenter.Drawn, error) {
	s.drew = append(s.drew, who)
	if s.fails != nil {
		return presenter.Drawn{}, s.fails
	}
	out := presenter.Drawn{CostMicros: 130_000}
	for n := range versions {
		out.Pictures = append(out.Pictures, fmt.Appendf(nil, "picture %d", n))
	}
	return out, nil
}

func (s *studio) Dress(_ context.Context, _ presenter.Access, in presenter.Dressing) (presenter.Drawn, error) {
	s.dressed = append(s.dressed, in)
	return presenter.Drawn{Pictures: [][]byte{[]byte("dressed")}, CostMicros: 40_000}, nil
}

func (s *studio) Turn(_ context.Context, _ presenter.Access, picture []byte) (presenter.Drawn, error) {
	return presenter.Drawn{Pictures: [][]byte{append([]byte("side of "), picture...)}, CostMicros: 40_000}, nil
}

func (s *studio) Say(_ context.Context, _ presenter.Access, in presenter.Saying) (presenter.Clip, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.said = append(s.said, in)
	if s.offline {
		return presenter.Clip{}, presenter.ErrClip
	}
	return presenter.Clip{Video: []byte("clip"), Line: in.Spoken.Line, CostMicros: 480_000}, nil
}

func (s *studio) Host(_ context.Context, _ presenter.Access, in presenter.Hosting) (presenter.Clip, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hosts = append(s.hosts, in)
	if s.offline {
		return presenter.Clip{}, presenter.ErrClip
	}
	return presenter.Clip{Video: []byte("take"), CostMicros: 800_000}, nil
}

/*
ring is the one key presenters are made with, empty for none. NeedOwn says
that it has to be the workspace's.
*/
type ring struct {
	key     presenter.Access
	needOwn bool
}

func (r ring) Pictures(context.Context, ids.UUID) (presenter.Access, error) { return r.key, nil }
func (r ring) Clips(context.Context, ids.UUID) (presenter.Access, error)    { return r.key, nil }
func (r ring) NeedOwn() bool                                                { return r.needOwn }

/*
withPresenters lets the desk put people on camera.
*/
func (k *desk) withPresenters() *studio {
	k.t.Helper()
	s := &studio{}
	key := presenter.Access{Service: presenter.OpenRouter, Key: "k"}
	v := k.d.TC.App.Actions.OperatorAgent.Engine.Services.Videos
	v.Painter, v.Animator, v.Keys = s, s, ring{key: key}
	/* Drawing is a job; the test runs it itself. */
	v.Presenters.Push = func(context.Context, *database.Tx, ids.UUID, ids.UUID) error { return nil }
	return s
}

/*
onOwnKey has presenters as dimmi Cloud does: on the workspace's own key for
clips, for a flat price a video, and off until they are turned on.
*/
func (k *desk) onOwnKey() {
	k.t.Helper()
	v := k.d.TC.App.Actions.OperatorAgent.Engine.Services.Videos
	v.Keys = ring{key: presenter.Access{Service: presenter.OpenRouter, Key: "k", Own: true}, needOwn: true}
	v.PresenterFee = 500_000
}

/*
switchPresenters turns them on or off as an admin with a key would have.
*/
func (k *desk) switchPresenters(on bool) {
	k.t.Helper()
	k.d.Owner.PatchJSON("/api/v1/video-settings", testkit.JSON{"presenter_place": "home"}).AssertOK()
	_, err := k.d.TC.Operator().Exec(k.t.Context(), "UPDATE video_settings SET presenters_enabled = $1", on)
	require.NoError(k.t, err)
}

/*
fees counts the flat prices charged, half a dollar each.
*/
func (k *desk) fees() int {
	k.t.Helper()
	return k.count("SELECT count(*) FROM ai_run_steps WHERE provider = 'video:presenter' AND cost_micros = 500000")
}

/*
closed waits until so many runs that made a video are over, and with them
all that they charge.
*/
func (k *desk) closed(runs int) {
	k.t.Helper()
	require.Eventually(k.t, func() bool {
		return k.count("SELECT count(*) FROM ai_runs WHERE config_snapshot->>'purpose' = 'video' "+
			"AND status = 'completed'") == runs
	}, 10*time.Second, 20*time.Millisecond)
}

/*
draw does the job of the last presenter that was described.
*/
func (k *desk) draw(public string) {
	k.t.Helper()
	id, err := k.d.TC.App.IDs.Decode(string(models.PrefixVideoPresenter), public)
	require.NoError(k.t, err)
	k.d.TC.InWorkspace(func(ctx context.Context) error {
		return k.d.TC.App.Actions.OperatorAgent.Engine.DrawPresenter(ctx, k.d.TC.Workspace.Workspace.ID, id)
	})
}

func TestVideoPresenters(t *testing.T) {
	t.Parallel()

	t.Run("draws a described person, bills it, and presents once one picture is chosen", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		s := k.withPresenters()
		owner := k.d.Owner

		id := owner.PostJSON(presentersPath, testkit.JSON{"description": greyWoman}).
			AssertCreated().AssertJSONPath("data.status", "drawing").String("data.id")
		owner.PostJSON(presentersPath, testkit.JSON{"description": "Another person altogether"}).AssertStatus(409)
		owner.PatchJSON("/api/v1/video-settings", testkit.JSON{"presenter": id}).AssertStatus(422)
		k.draw(id)

		owner.GetJSON(presentersPath).AssertOK().AssertJSONPath("data.0.status", "choosing").
			AssertJSONPath("data.0.pictures", 4)
		assert.Equal(t, []string{greyWoman}, s.drew)
		assert.Equal(t, 130_000, k.count("SELECT sum(cost_micros) FROM ai_run_steps "+
			"WHERE provider LIKE 'presenter:%'"))
		assert.Equal(t, "picture 2", string(owner.GetJSON(presentersPath+"/"+id+"/pictures/2").AssertOK().Body))
		owner.GetJSON(presentersPath + "/" + id + "/pictures/4").AssertNotFound()

		owner.PatchJSON(presentersPath+"/"+id, testkit.JSON{"picture": 7, "name": "Nora"}).AssertStatus(422)
		owner.PatchJSON(presentersPath+"/"+id, testkit.JSON{"picture": 2, "name": "Nora"}).AssertOK().
			AssertJSONPath("data.status", "ready").AssertJSONPath("data.picture", 2)
		owner.PatchJSON("/api/v1/video-settings", testkit.JSON{"presenter": id, "presenter_place": "office"}).
			AssertOK().
			AssertJSONPath("data.presenter", id).AssertJSONPath("data.presenter_place", "office")

		owner.Delete(presentersPath + "/" + id).AssertNoContent()
		owner.GetJSON("/api/v1/video-settings").AssertOK().AssertJSONPath("data.presenter", "")
	})

	t.Run("says why a person could not be drawn", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		k.withPresenters().fails = presenter.ErrRefused
		id := k.d.Owner.PostJSON(presentersPath, testkit.JSON{"description": "Exactly like a famous actor"}).
			AssertCreated().String("data.id")
		k.draw(id)

		res := k.d.Owner.GetJSON(presentersPath).AssertOK().AssertJSONPath("data.0.status", "failed")
		assert.Contains(t, res.String("data.0.failure"), "Leave out names of real people")
		k.d.Owner.PatchJSON(presentersPath+"/"+id, testkit.JSON{"picture": 0, "name": "Al"}).AssertStatus(409)
	})

	t.Run("offers the ready-made presenters and refuses one there is not", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		k.withPresenters()
		res := k.d.Owner.GetJSON("/api/v1/video-settings").AssertOK().AssertJSONPath("presenters_available", true)
		assert.Equal(t, "maya", res.String("options.presenters.0.key"))
		k.d.Owner.GetJSON(presentersPath + "/maya/pictures/0").AssertOK()
		k.d.Owner.PatchJSON("/api/v1/video-settings", testkit.JSON{"presenter": "maya"}).AssertOK()
		k.d.Owner.PatchJSON("/api/v1/video-settings", testkit.JSON{"presenter": "kenji"}).AssertStatus(422)
		k.d.Owner.PatchJSON("/api/v1/video-settings", testkit.JSON{"presenter_place": "moon"}).AssertStatus(422)
	})

	t.Run("needs keys for pictures and clips, and somebody who may change settings", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		k.d.TC.App.Actions.OperatorAgent.Engine.Services.Videos.Keys = ring{}
		k.d.Owner.GetJSON("/api/v1/video-settings").AssertOK().AssertJSONPath("presenters_available", false)
		k.d.Owner.PostJSON(presentersPath, testkit.JSON{"description": "A man with a red beard"}).AssertStatus(409)

		k.withPresenters()
		member, _ := k.d.Join(t, enums.RoleMember)
		member.PostJSON(presentersPath, testkit.JSON{"description": "A man with a red beard"}).AssertForbidden()
	})
}

/*
presented is a script whose first of two slides is said on camera. The
first time its line is too long.
*/
func presented(turn int, _ string) fake.Step {
	line := "Webhooks, explained."
	if turn == 0 {
		line = strings.Repeat("Webhooks, explained. ", 12)
	}
	slide := func(said string, camera bool) map[string]any {
		return map[string]any{
			"kind": "slide", "index": 0, "narration": said, "highlights": []map[string]any{}, "on_camera": camera,
			"slide": map[string]any{"layout": "title", "title": "Webhooks"},
		}
	}
	return tools(call("write_video_script", map[string]any{
		"last_screen": "", "worked": true,
		"scenes": []map[string]any{slide(line, true), slide("Nothing is missed.", false)},
	}))
}

/*
askedFor is Operator's order of an explainer with a presenter.
*/
func askedFor(who string) fake.Step {
	return tools(call("make_video", map[string]any{
		"kind": "explainer", "title": "How webhooks work", "facts": "A failed delivery is tried again.",
		"look": map[string]any{"presenter": who, "presenter_place": "home", "presenter_style": "opening"},
	}))
}

func TestOperatorPutsAPresenterOnCamera(t *testing.T) {
	t.Parallel()

	read := tools(call("read_videos", map[string]any{}))

	t.Run("uses a presenter that was named beside the look", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		d := k.filmCrew(says(tools(call("make_video", map[string]any{
			"kind": "explainer", "title": "How webhooks work", "facts": "A failed delivery is tried again.",
			"presenter": "Daniel", "presenter_place": "office",
		})), read), nil, presented)
		k.withProduct(d)
		_, voices := k.withVideos()
		s := k.withPresenters()

		k.ask(k.thread(""), "Make an explainer about webhooks with Daniel, in the office").AssertOK()

		assert.Equal(t, "caleb", voices.said[0].Voice)
		require.Len(t, s.dressed, 1)
		assert.Equal(t, "office", s.dressed[0].Place)
	})

	t.Run("asks for a wish about the presenter to be a setting", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		d := k.filmCrew(says(tools(call("make_video", map[string]any{
			"kind": "explainer", "title": "How webhooks work", "facts": "A failed delivery is tried again.",
			"wishes": "Slides only. No presenter.",
		})), askedFor("none"), read), nil, presented)
		k.withProduct(d)
		k.withVideos()
		s := k.withPresenters()

		k.ask(k.thread(""), "Make an explainer about webhooks, without a presenter").AssertOK()

		assert.Contains(t, d.read.String(), "wishes speaks of the presenter")
		assert.Empty(t, s.said)
		assert.Equal(t, 1, k.count("SELECT count(*) FROM article_videos"))
	})

	t.Run("opens with the presenter that was asked for, in new clothes and with their voice", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		d := k.filmCrew(says(askedFor("Nobody Known"), askedFor("daniel"), read), nil, presented)
		k.withProduct(d)
		cam, voices := k.withVideos()
		s := k.withPresenters()

		k.ask(k.thread(""), "Make an explainer about webhooks with Daniel, at home").AssertOK()

		assert.Contains(t, d.read.String(), "There is no presenter called Nobody Known")
		assert.Contains(t, d.read.String(), "a line on camera has 220 letters at most")
		assert.Contains(t, d.systems.String(), "A person presents this video.")
		require.Len(t, cam.scripts, 1)
		scenes := cam.scripts[0].Plan.Scenes
		assert.Equal(t, []string{film.SceneClip, film.SceneSlide}, []string{scenes[0].Kind, scenes[1].Kind})
		assert.Equal(t, [][]byte{[]byte("clip"), []byte("sound")}, cam.scripts[0].Voices)
		assert.Equal(t, "caleb", voices.said[0].Voice)
		require.Len(t, s.dressed, 1)
		assert.Equal(t, "home", s.dressed[0].Place)
		require.Len(t, s.said, 1)
		assert.Equal(t, "dressed", string(s.said[0].Picture))
		assert.Equal(t, 520_000, k.count("SELECT sum(cost_micros) FROM ai_run_steps WHERE provider LIKE 'presenter:%'"))
	})

	t.Run("sends back a script that leaves the presenter out", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		d := k.filmCrew(says(askedFor("daniel"), read), nil, func(turn int, asked string) fake.Step {
			if turn == 0 {
				return slides(turn, asked)
			}
			return presented(turn, asked)
		})
		k.withProduct(d)
		cam, _ := k.withVideos()
		k.withPresenters()

		k.ask(k.thread(""), "Make an explainer about webhooks").AssertOK()

		assert.Contains(t, d.read.String(), "no scene is on camera")
		assert.Equal(t, film.SceneClip, cam.scripts[0].Plan.Scenes[0].Kind)
	})

	t.Run("makes the video when the script never shows them, and says so", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		d := k.filmCrew(says(askedFor("daniel"), read), nil, slides)
		k.withProduct(d)
		k.withVideos()
		k.withPresenters()

		k.ask(k.thread(""), "Make an explainer about webhooks").AssertOK()

		assert.Equal(t, 1, k.count("SELECT count(*) FROM article_videos WHERE status = 'ready'"))
		assert.Contains(t, d.read.String(), "The presenter is not in it")
	})

	t.Run("shows the slide when the clip fails", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		d := k.filmCrew(says(askedFor("daniel"), read), nil, presented)
		k.withProduct(d)
		cam, _ := k.withVideos()
		k.withPresenters().offline = true

		k.ask(k.thread(""), "Make an explainer about webhooks").AssertOK()

		require.Len(t, cam.scripts, 1)
		assert.Contains(t, d.read.String(), "The presenter is not in it")
		assert.Equal(t, film.SceneSlide, cam.scripts[0].Plan.Scenes[0].Kind)
		assert.Equal(t, "sound", string(cam.scripts[0].Voices[0]))
		assert.Equal(t, 1, k.count("SELECT count(*) FROM article_videos WHERE status = 'ready'"))
	})

	t.Run("says nothing of a presenter when nobody is chosen", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		d := k.filmCrew(says(askedFor("none"), read), nil, presented)
		k.withProduct(d)
		cam, _ := k.withVideos()
		s := k.withPresenters()

		k.ask(k.thread(""), "Make an explainer about webhooks").AssertOK()

		assert.NotContains(t, d.systems.String(), "A person presents this video.")
		assert.Empty(t, s.said)
		assert.Equal(t, film.SceneSlide, cam.scripts[0].Plan.Scenes[0].Kind)
	})
}
