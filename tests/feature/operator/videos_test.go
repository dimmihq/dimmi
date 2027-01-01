package operator_test

import (
	"context"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/actions/videos"
	"github.com/dimmihq/dimmi/app/drivers/llm/fake"
	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/integrations/film"
	"github.com/dimmihq/dimmi/app/integrations/recorder"
	"github.com/dimmihq/dimmi/app/integrations/voice"
)

/*
camera is a recorder that films a board of two columns. Lost is how many
times it does not find a step first.
*/
type camera struct {
	mu      sync.Mutex
	lost    int
	filmed  []film.Shoot
	scripts []recorder.Script
	deleted int
}

func (c *camera) Configured() bool { return true }

func (c *camera) Film(_ context.Context, _ string, in film.Shoot) (film.Take, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.filmed = append(c.filmed, in)
	if c.lost > 0 {
		c.lost--
		return film.Take{}, recorder.ErrLost
	}
	screen := film.Screen{Screen: browser.Screen{
		View: browser.View{Title: "Board", URL: in.Start},
		Places: []browser.Place{
			{Ref: 4, Target: browser.Target{Role: "button", Name: "Share"}, Reads: "Share"},
			{Ref: 9, Target: browser.Target{Role: "button", Name: "More about this board"}},
		},
	}}
	take := film.Take{Screens: []film.Screen{screen}}
	for _, st := range in.Steps {
		take.Acts, take.Screens = append(take.Acts, film.Act{Step: st}), append(take.Screens, screen)
	}
	return take, nil
}

func (c *camera) Make(_ context.Context, _ string, in recorder.Script, keep func(recorder.Made) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.scripts = append(c.scripts, in)
	return keep(recorder.Made{
		Result: recorder.Result{Seconds: 12, Captions: []film.Caption{{Until: 2, Text: "Click Share."}}},
		Video:  []byte("the video"), Poster: []byte("the poster"),
	})
}

func (c *camera) Delete(context.Context, string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.deleted++
	return nil
}

/*
narrator speaks every line for a cent. Sound is what it sounds like.
*/
type narrator struct {
	said  []voice.Speech
	sound []byte
}

func (n *narrator) Configured(context.Context, ids.UUID) bool { return true }

func (n *narrator) Speak(_ context.Context, in voice.Speech) (voice.Spoken, error) {
	n.said = append(n.said, in)
	return voice.Spoken{Sound: n.sound, Line: film.Line{Seconds: 2}, CostMicros: 10_000}, nil
}

/*
withVideos lets the desk make videos of the connected product.
*/
func (k *desk) withVideos() (*camera, *narrator) {
	k.t.Helper()
	cam, voices := &camera{}, &narrator{sound: []byte("sound")}
	engine := k.d.TC.App.Actions.OperatorAgent.Engine
	/* A run waits for its video, which a clock that stands still never brings. */
	engine.Clock = clock.System()
	v := engine.Services.Videos
	v.Recorder, v.Voice = cam, voices
	/* The job has a context of its own, outside the transaction that queues it. */
	job := k.t.Context()
	v.Push = func(_ context.Context, _ *database.Tx, workspaceID, videoID ids.UUID) error {
		go k.makeVideo(tenancy.With(job, workspaceID.String()), workspaceID, videoID)
		return nil
	}
	return cam, voices
}

var videoLine = regexp.MustCompile(`::embed\[[^\]]*\]\{src="video:avid_[0-9a-z]+"\}`)

/*
videoAsk is Operator's first turn: the video the article needs.
*/
func videoAsk() fake.Step {
	return tools(call("make_video", map[string]any{"title": "Share a board", "shows": "Open a board and share it."}))
}

/*
rehearsed are the turns of a helper that opens the Share dialog.
*/
func rehearsed(turn int, _ string) fake.Step {
	if s, ok := signIn(turn); ok {
		return s
	}
	steps := []fake.Step{
		tools(call("open_page", map[string]any{"address": "/board"})),
		tools(call("click", map[string]any{"element": 4})),
		tools(call("end_video", map[string]any{"outcome": "The Share dialog is open."})),
		tools(call("press_key", map[string]any{"key": "Escape"})),
		tools(call("ready_to_record", map[string]any{})),
		/* Only a second visit gets here: the one that signs in again. */
		tools(call("finish_sign_in", map[string]any{})),
	}
	return steps[min(turn-4, len(steps)-1)]
}

/*
createsLink is a helper that finds the way to a link and may not save it.
*/
func createsLink(turn int, _ string) fake.Step {
	if s, ok := signIn(turn); ok {
		return s
	}
	steps := []fake.Step{
		tools(call("open_page", map[string]any{"address": "/board"})),
		tools(call("click", map[string]any{"element": 4})),
		tools(call("click", map[string]any{"element": 7})),
		tools(call("give_up", map[string]any{"reason": "You only look.", "needs_saving": true})),
	}
	return steps[min(turn-4, len(steps)-1)]
}

/*
scriptFor writes a script that fits one click on Share.
*/
func scriptFor(last string) fake.Step {
	return tools(call("write_video_script", map[string]any{
		"last_screen": "The Share dialog is open.", "worked": true,
		"scenes": []map[string]any{
			{
				"kind": "act", "index": 1, "narration": "Click Share.",
				"highlights": []map[string]any{{"phrase": "Share", "element": 4}},
			},
			{"kind": "look", "index": 1, "narration": last, "highlights": []map[string]any{}},
		},
	}))
}

/*
noResult says that the last screen lacks what the video promises.
*/
func noResult(int, string) fake.Step {
	return tools(call("write_video_script", map[string]any{
		"last_screen": "The board, with no dialog.", "worked": false, "scenes": []map[string]any{},
	}))
}

/*
onlyVideo is an Operator that asks for the video, reads it and ends.
*/
func onlyVideo(turn int, _ string) fake.Step {
	switch turn {
	case 0:
		return videoAsk()
	case 1:
		return tools(call("read_videos", map[string]any{}))
	}
	return reply("Done.")
}

/*
makeVideo does the queue's part: it makes a video once the transaction
that queued it is through.
*/
func (k *desk) makeVideo(ctx context.Context, workspaceID, videoID ids.UUID) {
	engine := k.d.TC.App.Actions.OperatorAgent.Engine
	queued := assert.Eventually(k.t, func() bool {
		row, err := engine.Services.Videos.Store.Find(ctx, workspaceID, videoID)
		return err == nil && row.Status == videos.StatusWaiting
	}, 2*time.Second, 5*time.Millisecond, "the video was never queued")
	if queued {
		assert.NoError(k.t, engine.MakeVideo(ctx, workspaceID, videoID))
	}
}

/*
filmCrew plays the parts of a video: Operator, the helper that rehearses
and the one that writes the script.
*/
func (k *desk) filmCrew(writer, helper, script func(turn int, read string) fake.Step) *director {
	return &director{writer: writer, helper: helper, script: script}
}

func TestOperatorMakesVideos(t *testing.T) {
	t.Parallel()

	t.Run("writes an article with a video that was rehearsed, filmed and narrated, billed at cost", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		var line string
		d := k.filmCrew(func(turn int, read string) fake.Step {
			switch turn {
			case 0:
				return videoAsk()
			case 1:
				line = videoLine.FindString(read)
				return tools(call("read_videos", map[string]any{}))
			case 2:
				assert.Contains(t, read, `click button <untrusted>"Share"</untrusted>`)
				assert.Contains(t, read, "The dialog opens.")
				return suggest(line)
			}
			return reply("Suggested.")
		}, rehearsed, func(turn int, read string) fake.Step {
			if turn == 0 {
				assert.Contains(t, read, `[4] button "Share"`)
				assert.Contains(t, read, "[9] button, no text on it, meant for: More about this board")
				return scriptFor("It worked.")
			}
			assert.Contains(t, read, "read it aloud")
			return scriptFor("The dialog opens.")
		})
		w := k.withProduct(d)
		cam, voices := k.withVideos()

		res := k.ask(k.thread(""), "Write an article on sharing a board, with a video").AssertOK()

		body := res.String("data.changesets.0.operations.0.text")
		path := regexp.MustCompile(`/help-videos/[0-9a-f-]+\.mp4`).FindString(body)
		require.NotEmpty(t, path, body)
		assert.Contains(t, body, `::embed[Share a board]{src="`+path+`"}`)
		assert.True(t, w.readOnly)
		assert.NotContains(t, d.read.String(), testPassword)

		require.Len(t, cam.filmed, 1)
		assert.Equal(t, "https://app.example.com/board", cam.filmed[0].Start)
		require.Len(t, cam.filmed[0].Steps, 1)
		assert.Equal(t, film.DoClick, cam.filmed[0].Steps[0].Do)
		require.Len(t, cam.filmed[0].Undo, 1)
		assert.Equal(t, "Escape", cam.filmed[0].Undo[0].Key)
		assert.False(t, cam.filmed[0].Changes)
		assert.Equal(t, 1, cam.deleted)
		assert.Equal(t, "Click Share.", voices.said[0].Text)
		assert.Equal(t, "The dialog opens.", voices.said[1].Text)

		part := k.d.TC.Client().WithHeader("Range", "bytes=4-8").Send("GET", path, nil)
		part.AssertStatus(206)
		assert.Equal(t, "video", string(part.Body))
		k.d.TC.Client().Send("GET", strings.Replace(path, ".mp4", ".vtt", 1), nil).AssertOK()

		assert.Equal(t, 2, k.count("SELECT count(*) FROM ai_runs WHERE config_snapshot->>'purpose' = 'video' "+
			"AND status = 'completed'"))
		assert.Equal(t, 20_000, k.count("SELECT sum(cost_micros) FROM ai_run_steps "+
			"WHERE provider = 'voice:fish-audio'"))
	})

	t.Run("signs in again when a step is lost, and films the whole way", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		d := k.filmCrew(onlyVideo, rehearsed, func(int, string) fake.Step { return scriptFor("The dialog opens.") })
		k.withProduct(d)
		cam, _ := k.withVideos()
		cam.lost = 1

		k.ask(k.thread(""), "Make a video of sharing a board").AssertOK()

		assert.Len(t, cam.filmed, 2)
		assert.Equal(t, 1, k.count("SELECT count(*) FROM article_videos WHERE status = 'ready'"))
	})

	t.Run("says which switch lets it save on film", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		k.withProduct(k.filmCrew(onlyVideo, createsLink, func(int, string) fake.Step {
			return scriptFor("The link is there.")
		}))
		cam, _ := k.withVideos()

		k.ask(k.thread(""), "Make a video of creating a link").AssertOK()

		assert.Empty(t, cam.filmed)
		assert.Equal(t, 1, k.count("SELECT count(*) FROM article_videos WHERE status = 'failed' "+
			"AND failure LIKE '%Allow changes in this account%'"))
	})

	t.Run("makes no video that promises what the recording does not show", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		k.withProduct(k.filmCrew(onlyVideo, rehearsed, noResult))
		cam, voices := k.withVideos()

		k.ask(k.thread(""), "Make a video of sharing a board").AssertOK()

		assert.Len(t, cam.filmed, 1)
		assert.Empty(t, voices.said)
		assert.Equal(t, 1, k.count("SELECT count(*) FROM article_videos WHERE status = 'failed' "+
			"AND failure LIKE '%without showing the result%'"))
	})
}

func TestOperatorGoesWithoutVideos(t *testing.T) {
	t.Parallel()

	t.Run("says why a video could not be made and refuses an article that names it", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		var line string
		d := k.filmCrew(func(turn int, read string) fake.Step {
			switch turn {
			case 0:
				return videoAsk()
			case 1:
				line = videoLine.FindString(read)
				return tools(call("read_videos", map[string]any{}))
			case 2:
				assert.Contains(t, read, "NOT made: there is no Share button")
				return suggest(line)
			case 3:
				assert.Contains(t, read, "Leave its line out")
				return suggest()
			}
			return reply("Suggested without it.")
		}, func(turn int, _ string) fake.Step {
			if s, ok := signIn(turn); ok {
				return s
			}
			return tools(call("give_up", map[string]any{"reason": "there is no Share button"}))
		}, nil)
		k.withProduct(d)
		k.withVideos()

		res := k.ask(k.thread(""), "Write an article on sharing a board, with a video").AssertOK()

		assert.NotContains(t, res.String("data.changesets.0.operations.0.text"), "embed")
	})

	t.Run("offers no videos on an install without a recorder", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		d := k.filmCrew(func(turn int, read string) fake.Step {
			if turn == 0 {
				return videoAsk()
			}
			assert.Contains(t, read, "make_video")
			return reply("I can't make videos here.")
		}, nil, nil)
		k.withProduct(d)

		k.ask(k.thread(""), "Make a video").AssertOK()

		assert.Equal(t, 0, k.count("SELECT count(*) FROM article_videos"))
	})
}
