package film_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/integrations/film"
)

/*
TestHighlightsFollowTheWords puts highlights in the order they are said,
and drops one that points at nothing only when the plan is mended.
*/
func TestHighlightsFollowTheWords(t *testing.T) {
	t.Parallel()

	recorded := take(0)
	known := recorded.Screens[1].Places[0].Ref
	plan := film.Plan{Scenes: []film.Scene{
		{Kind: film.SceneAct, Index: 1, Narration: "Click Share."},
		{Kind: film.SceneLook, Index: 1, Narration: "First this, then that, and more.", Highlights: []film.Highlight{
			{Phrase: "then that", Element: known},
			{Phrase: "First this", Element: known},
			{Phrase: "and more", Element: 9999},
			{Phrase: "never said", Element: known},
		}},
	}}

	require.Error(t, plan.Ordered().Check(recorded))

	mended := plan.Mended(recorded)
	require.NoError(t, mended.Check(recorded))
	require.Equal(t, []film.Highlight{
		{Phrase: "First this", Element: known}, {Phrase: "then that", Element: known},
	}, mended.Scenes[1].Highlights)
	require.Len(t, plan.Scenes[1].Highlights, 4, "the plan itself stays as it was")
}
