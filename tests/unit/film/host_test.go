package film_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/integrations/film"
)

/*
hostedPlan opens and closes with the host and shows the product between.
*/
func hostedPlan() film.Plan {
	p := plan("Click Share.", "The dialog opens.")

	return film.Plan{Scenes: []film.Scene{
		{Kind: film.SceneHost, Narration: "Let me show you."}, p.Scenes[0], p.Scenes[1],
		{Kind: film.SceneHost, Narration: "That is all."},
	}}
}

func TestAHostStaysInThePicture(t *testing.T) {
	t.Parallel()

	rec, p := take(0), hostedPlan()
	require.NoError(t, p.Check(rec))
	assert.True(t, p.Hosted())

	line := cut(rec, p).With([]float64{0})
	at := func(seconds float64) film.Moment { return line.Moment(int(seconds * film.Rate)) }

	for i := range line.Frames() {
		require.Equal(t, 0, line.Moment(i).Host.Reel)
		require.Equal(t, i, line.Moment(i).Host.Frame, "the footage plays at its own speed")
	}

	assert.Equal(t, -1, at(0.5).Picture, "nothing is beside a host who fills the picture")
	assert.GreaterOrEqual(t, at(line.Said[1]).Picture, 0)
	assert.GreaterOrEqual(t, at(line.Said[3]).Picture, 0, "the product stays while the host grows over it")
	assert.Equal(t, -1, at(line.Length-0.1).Picture)
}

func TestReelsChangeBetweenScenes(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("One more word here. ", 12)
	p := film.Plan{Scenes: []film.Scene{{Kind: film.SceneHost, Narration: "Hello there."}}}

	for range 4 {
		p.Scenes = append(p.Scenes, slide(long, film.Slide{Layout: film.LayoutTitle, Title: "More"}))
	}

	p.Scenes = append(p.Scenes, film.Scene{Kind: film.SceneHost, Narration: "Goodbye now."})
	lines := make([]film.Line, 0, len(p.Scenes))

	for _, s := range p.Scenes {
		lines = append(lines, line(s.Narration))
	}

	cutTo := film.Cut(film.Take{}, p, lines)
	reels := cutTo.Reels(p, lines, 30)
	require.Greater(t, len(reels), 1)

	said, from := 0, 0.0

	for _, r := range reels {
		assert.InDelta(t, from, r.From, 1e-9, "no moment is without footage")
		assert.LessOrEqual(t, r.Until-r.From, 30.0)
		assert.GreaterOrEqual(t, r.Until-r.From, 4.0)

		for _, b := range r.Beats {
			assert.LessOrEqual(t, b.Until, r.Until-r.From, "a line is never cut in two")
		}

		said, from = said+len(r.Beats), r.Until
	}

	assert.Equal(t, len(p.Scenes), said)
	assert.InDelta(t, cutTo.Length, from, 1e-9)
	assert.False(t, reels[1].Beats[0].ToViewer)
}
