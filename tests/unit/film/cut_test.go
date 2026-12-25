package film_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/integrations/film"
)

/*
take is a recording of one click: the pointer sets off after a second,
presses half a second later, and the page answers after wait.
*/
func take(wait time.Duration) film.Take {
	start := time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)
	at := start.Add
	pressed := 1500 * time.Millisecond
	seen := func(d time.Duration) film.Screen {
		out := film.Screen{At: at(d)}
		out.Places = []browser.Place{{Ref: 4, Box: film.Box{X: 1100, Y: 40, Width: 90, Height: 30}}}
		return out
	}
	t := film.Take{
		Screens: []film.Screen{seen(900 * time.Millisecond), seen(pressed + wait)},
		Acts: []film.Act{{
			Step: film.Step{Do: film.DoClick}, From: at(time.Second), Effect: at(pressed), Done: at(pressed),
			Settled: at(pressed + wait),
		}},
	}
	for d := time.Duration(0); d < pressed+wait+time.Second; d += time.Second / film.Rate {
		t.Frames = append(t.Frames, at(d))
	}
	return t
}

func plan(act, look string) film.Plan {
	return film.Plan{Scenes: []film.Scene{
		{Kind: film.SceneAct, Index: 1, Narration: act, Highlights: []film.Highlight{{Phrase: "Share", Element: 4}}},
		{Kind: film.SceneLook, Index: 1, Narration: look},
	}}
}

/*
line speaks a text at three words a second.
*/
func line(text string) film.Line {
	var out film.Line
	at := 0
	for w := range strings.FieldsSeq(text) {
		from := at + strings.Index(text[at:], w)
		at = from + len(w)
		out.Words = append(out.Words, film.Word{
			From: from, To: at, Start: out.Seconds, End: out.Seconds + 0.3,
		})
		out.Seconds += 0.33
	}
	return out
}

func cut(t film.Take, p film.Plan) film.Timeline {
	var lines []film.Line
	for _, n := range p.Narration() {
		lines = append(lines, line(n))
	}
	return film.Cut(t, p, lines)
}

func TestPlansThatDoNotFitAreRefused(t *testing.T) {
	t.Parallel()

	require.NoError(t, plan("Click Share.", "The dialog opens.").Check(take(0)))

	missing := plan("Click it.", "The dialog opens.").Check(take(0))
	require.ErrorIs(t, missing, film.ErrPlan)
	assert.ErrorContains(t, missing, `"Share" is not in its narration`)

	unseen := plan("Click Share.", "The dialog opens.")
	unseen.Scenes[0].Highlights[0].Element = 9
	assert.ErrorContains(t, unseen.Check(take(0)), "no element [9]")

	short := film.Plan{Scenes: plan("Click Share.", "").Scenes[:1]}
	assert.ErrorContains(t, short.Check(take(0)), "end with a scene that looks at the last screen")
}

func TestCutLeavesOutTheWait(t *testing.T) {
	t.Parallel()

	p := plan("Click Share.", "The dialog opens.")
	quick, slow := cut(take(300*time.Millisecond), p), cut(take(20*time.Second), p)

	assert.InDelta(t, quick.Length, slow.Length, 1.5, "a page that takes twenty seconds is not waited for on film")
	assert.Len(t, slow.Captions, 2)
	assert.Less(t, slow.Captions[1].Until, slow.Length)
	assert.Equal(t, int(slow.Length*film.Rate), slow.Frames()-1)
}

func TestCaptionsBreakBetweenSentences(t *testing.T) {
	t.Parallel()

	shown := func(narration string) []string {
		var out []string
		for _, c := range cut(take(0), plan("Share", narration)).Captions[1:] {
			out = append(out, c.Text)
		}
		return out
	}

	assert.Equal(t, []string{"Open the menu.", "Choose Edit."}, shown("Open the menu. Choose Edit."))
	assert.Equal(t, []string{`In "Add a task…" type a name.`}, shown(`In "Add a task…" type a name.`))
	assert.Equal(t, []string{"「Add a task…」 にタスク名を入力します。", "「Add」 をクリックします。"},
		shown("「Add a task…」 にタスク名を入力します。 「Add」 をクリックします。"))
	assert.Equal(t, []string{`Pick "Save all!"`, "Then close it."}, shown(`Pick "Save all!" Then close it.`))
	assert.Equal(t,
		[]string{"Until now, seeing what was in progress meant scrolling one long list.", "Now there are columns."},
		shown("Until now, seeing what was in progress meant scrolling one long list. Now there are columns."))
}

func TestWebVTTEscapesWhatThePageSays(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "WEBVTT\n\n00:00:01.500 --> 00:01:02.000\nA &lt;b&gt; &amp; c\n",
		film.WebVTT([]film.Caption{{From: 1.5, Until: 62, Text: "A <b> & c"}}))
}
