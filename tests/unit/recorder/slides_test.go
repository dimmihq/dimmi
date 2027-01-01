package recorder_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/process"
	"github.com/dimmihq/dimmi/framework/screen"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/integrations/film"
	"github.com/dimmihq/dimmi/app/integrations/recorder"
)

const token = "a-token-for-the-tests-only"

/*
installed is the first of some programs that is there, or skips.
*/
func installed(t *testing.T, flag string, names ...string) string {
	t.Helper()

	for _, name := range names {
		if _, err := process.New().Run(t.Context(), process.Cmd{Name: name, Args: []string{flag}}); err == nil {
			return name
		}
	}

	t.Skipf("%s is not installed", names[0])

	return ""
}

/*
machine starts a recorder, or skips where its programs are not installed.
*/
func machine(t *testing.T) *recorder.Client {
	t.Helper()

	programs := screen.Programs{
		Screen: installed(t, "-help", "Xvfb"), Film: installed(t, "-version", "ffmpeg"),
		Browser: installed(t, "--version", "chromium", "/opt/pw-browsers/chromium"),
	}
	url := testkit.Serve(t, recorder.Handler(recorder.NewMachine(programs, clock.System()), token))

	client, err := httpclient.New(httpclient.Config{AllowHosts: []string{strings.TrimPrefix(url, "http://")}})
	require.NoError(t, err)

	return &recorder.Client{HTTP: client, Clock: clock.System(), URL: url, Token: token}
}

/*
bringBack has a recorder make a video and returns what came back.
*/
func bringBack(t *testing.T, client *recorder.Client, id string, in recorder.Script) (recorder.Made, error) {
	t.Helper()

	var out recorder.Made

	err := client.Make(t.Context(), id, in, func(made recorder.Made) error {
		out = made

		return nil
	})

	return out, err
}

/*
made has ffmpeg make a file from what it can draw and play by itself.
*/
func made(t *testing.T, name string, args ...string) []byte {
	t.Helper()

	scratch, err := process.NewScratch()
	require.NoError(t, err)

	defer func() { _ = scratch.Remove() }()

	_, err = process.New().Run(t.Context(), process.Cmd{
		Name: "ffmpeg", Args: append(append([]string{"-v", "error"}, args...), scratch.Path(name)),
	})
	require.NoError(t, err)

	raw, err := scratch.Read(name)
	require.NoError(t, err)

	return raw
}

func TestAVideoOfASlideAndAClip(t *testing.T) {
	t.Parallel()

	client := machine(t)
	id := "0197a000-0000-7000-8000-000000000001"

	defer func() { _ = client.Delete(t.Context(), id) }()

	out, err := bringBack(t, client, id, recorder.Script{
		Plan: film.Plan{Scenes: []film.Scene{
			{Kind: film.SceneSlide, Narration: "Hello.", Slide: &film.Slide{Layout: film.LayoutTitle, Title: "Hello"}},
			{Kind: film.SceneClip, Narration: "On camera."},
		}},
		Lines: []film.Line{
			{Seconds: 1, Words: []film.Word{{To: 6, End: 0.8}}},
			{Seconds: 1, Words: []film.Word{{To: 2, End: 0.3}, {From: 3, To: 10, Start: 0.3, End: 0.9}}},
		},
		Voices: [][]byte{
			made(t, "voice.mp3", "-f", "lavfi", "-i", "sine=d=1"),
			made(t, "clip.mp4", "-f", "lavfi", "-i", "color=red:s=1280x720:r=24:d=1", "-f", "lavfi", "-i", "sine=d=1"),
		},
	})
	require.NoError(t, err)
	assert.InDelta(t, 4.2, out.Seconds, 0.3)
	assert.Equal(t, "ftyp", string(out.Video[4:8]))
	assert.NotEmpty(t, out.Poster)
	assert.Equal(t, []string{"Hello.", "On camera."}, []string{out.Captions[0].Text, out.Captions[1].Text})
}

/*
A host is footage for the whole video, with a slide beside them. A plan
with a host and no footage is refused.
*/
func TestAVideoWithAHost(t *testing.T) {
	t.Parallel()

	client := machine(t)
	id := "0197a000-0000-7000-8000-000000000003"

	defer func() { _ = client.Delete(t.Context(), id) }()

	sound := made(t, "voice.mp3", "-f", "lavfi", "-i", "sine=d=1")
	said := film.Line{Seconds: 1, Words: []film.Word{{To: 6, End: 0.8}}}
	script := recorder.Script{
		Plan: film.Plan{Scenes: []film.Scene{
			{Kind: film.SceneHost, Host: film.HostFull, Narration: "Hello."},
			{
				Kind: film.SceneSlide, Host: film.HostBeside, Narration: "Slide.",
				Slide: &film.Slide{Layout: film.LayoutTitle, Title: "Hello"},
			},
			{Kind: film.SceneHost, Host: film.HostFull, Narration: "Goodby"},
		}},
		Lines:  []film.Line{said, said, said},
		Voices: [][]byte{sound, sound, sound},
		Style:  film.Style{Staging: film.StagingBeside},
		Host: []recorder.Footage{
			{Video: made(t, "one.mp4", "-f", "lavfi", "-i", "color=red:s=1280x720:r=24:d=2")},
			{From: 2, Video: made(t, "two.mp4", "-f", "lavfi", "-i", "color=blue:s=1280x720:r=24:d=4")},
		},
	}
	out, err := bringBack(t, client, id, script)
	require.NoError(t, err)
	assert.InDelta(t, 6.7, out.Seconds, 0.1)
	assert.NotEmpty(t, out.Video)

	/* The same people with what they list in a panel. */
	panel := script
	panel.Style.Staging = film.StagingPanel
	panel.Plan.Scenes = slices.Clone(script.Plan.Scenes)
	panel.Plan.Scenes[1].Host = ""
	panel.Plan.Scenes[2].Host = film.HostPanel
	panel.Plan.Scenes[2].Slide = &film.Slide{
		Layout: film.LayoutPoints, Title: "Bye", Points: []film.Point{{Title: "One", Phrase: "Goodby"}},
	}
	listed, err := bringBack(t, client, "0197a000-0000-7000-8000-000000000005", panel)
	require.NoError(t, err)
	assert.NotEmpty(t, listed.Video)
	require.NoError(t, client.Delete(t.Context(), "0197a000-0000-7000-8000-000000000005"))

	script.Host = nil
	_, err = bringBack(t, client, "0197a000-0000-7000-8000-000000000004", script)
	require.ErrorIs(t, err, film.ErrPlan)
}

func TestARecordingThatIsNotThereIsRefused(t *testing.T) {
	t.Parallel()

	_, err := bringBack(t, machine(t), "0197a000-0000-7000-8000-000000000002", recorder.Script{
		Plan: film.Plan{Scenes: []film.Scene{{Kind: film.SceneLook, Narration: "Here."}}},
	})
	require.ErrorIs(t, err, recorder.ErrFailed)
}
