package film_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/integrations/film"
)

func slide(said string, s film.Slide) film.Scene {
	return film.Scene{Kind: film.SceneSlide, Narration: said, Slide: &s}
}

func TestSlidesNeedNoRecording(t *testing.T) {
	t.Parallel()

	p := film.Plan{Scenes: []film.Scene{
		slide("Webhooks, explained.", film.Slide{Layout: film.LayoutTitle, Title: "Webhooks"}),
		slide("First this happens, then that.", film.Slide{
			Layout: film.LayoutSteps, Title: "How it works",
			Points: []film.Point{{Title: "This", Phrase: "First this"}, {Title: "That", Phrase: "then that"}},
		}),
	}}
	require.NoError(t, p.Check(film.Take{}))
	assert.False(t, p.Films())

	line := cut(film.Take{}, p)
	assert.Greater(t, line.Length, 3.0)

	for i := range line.Frames() {
		m := line.Moment(i)
		require.Equal(t, -1, m.Picture, "frame %d reads a recording that is not there", i)
		require.GreaterOrEqual(t, m.On.Slide, 0)
	}
}

func TestSlidesThatDoNotFitAreRefused(t *testing.T) {
	t.Parallel()

	screen := 7
	for want, s := range map[string]film.Slide{
		"the layout is one of":  {Layout: "poster", Title: "A"},
		"the title has 1 to 80": {Layout: film.LayoutTitle, Title: strings.Repeat("a", 81)},
		"has 2 to 2 points":     {Layout: film.LayoutCompare, Title: "A", Points: []film.Point{{Title: "One"}}},
		"there is no screen 7":  {Layout: film.LayoutTitle, Title: "A", Screen: &screen},
		`"never" is not in its narr`: {
			Layout: film.LayoutPoints, Title: "A", Points: []film.Point{{Title: "B", Phrase: "never"}},
		},
	} {
		err := film.Plan{Scenes: []film.Scene{slide("Said.", s)}}.Check(film.Take{})
		require.ErrorIs(t, err, film.ErrPlan)
		assert.ErrorContains(t, err, want)
	}
}

/*
A product, a slide and a clip in one video: each is on in its time, and
the product goes on where it was left.
*/
func TestSlidesAndClipsBetweenTheProduct(t *testing.T) {
	t.Parallel()

	rec := take(0)
	p := plan("Click Share.", "The dialog opens.")
	p.Scenes = []film.Scene{
		slide("Hello there.", film.Slide{Layout: film.LayoutTitle, Title: "Sharing"}),
		p.Scenes[0],
		{Kind: film.SceneClip, Narration: "I am on camera."},
		p.Scenes[1],
	}
	require.NoError(t, p.Check(rec))

	line := cut(rec, p)
	at := func(seconds float64) film.Moment { return line.Moment(int(seconds * film.Rate)) }

	first := at(1)
	assert.Equal(t, 0, first.On.Slide)
	assert.Equal(t, -1, first.Picture)

	assert.True(t, at(line.Said[1]+0.5).On.Product())
	assert.GreaterOrEqual(t, at(line.Said[1]+0.5).Picture, 0)

	clip := at(line.Said[2] + 0.5)
	assert.Equal(t, 2, clip.On.Clip)
	assert.InDelta(t, 30, clip.On.Frame, 1)

	assert.True(t, at(line.Said[3]+0.5).On.Product())

	var over []string
	for _, c := range line.Captions {
		if c.Over {
			over = append(over, c.Text)
		}
	}
	assert.Equal(t, []string{"I am on camera."}, over)
}
