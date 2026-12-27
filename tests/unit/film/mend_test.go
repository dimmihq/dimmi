package film_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/integrations/browser"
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

func TestAPointLosesAPhraseThatIsNotSaid(t *testing.T) {
	t.Parallel()

	plan := film.Plan{Scenes: []film.Scene{slide("First this, then that.", film.Slide{
		Layout: film.LayoutPoints, Title: "All", Points: []film.Point{
			{Title: "One", Phrase: "First this"},
			{Title: "Two", Phrase: "never said"},
			{Title: "Three", Phrase: "then that"},
		},
	})}}
	require.Error(t, plan.Check(film.Take{}))

	mended := plan.Mended(film.Take{})
	require.NoError(t, mended.Check(film.Take{}))
	require.Equal(t, []film.Point{
		{Title: "One", Phrase: "First this"}, {Title: "Two"}, {Title: "Three", Phrase: "then that"},
	}, mended.Scenes[0].Slide.Points)
	require.Equal(t, "never said", plan.Scenes[0].Slide.Points[1].Phrase, "the plan itself stays as it was")
}

/*
TestALeftOutActionIsNamed says which action a plan forgot, once, instead
of counting every scene after it as wrong.
*/
func TestALeftOutActionIsNamed(t *testing.T) {
	t.Parallel()

	one := take(0)
	recorded := film.Take{
		Screens: []film.Screen{one.Screens[0], one.Screens[1], one.Screens[1], one.Screens[1]},
		Acts:    []film.Act{one.Acts[0], one.Acts[0], one.Acts[0]},
	}
	scene := func(kind string, index int) film.Scene {
		return film.Scene{Kind: kind, Index: index, Narration: "Said."}
	}
	says := func(scenes ...film.Scene) string {
		return film.Plan{Scenes: scenes}.Check(recorded).Error()
	}
	first, second, third := scene(film.SceneAct, 1), scene(film.SceneAct, 2), scene(film.SceneAct, 3)

	require.NoError(t, film.Plan{Scenes: []film.Scene{
		scene(film.SceneLook, 0), first, second, scene(film.SceneLook, 2), third, scene(film.SceneLook, 3),
	}}.Check(recorded))

	require.Equal(t, "the plan does not fit the recording: scene 2: before it, action 2 has no act scene, "+
		"add one with index 2", says(first, third, scene(film.SceneLook, 3)))
	require.Contains(t, says(first, second, scene(film.SceneLook, 3)), "action 3 has no act scene")
	require.Contains(t, says(first, second, scene(film.SceneLook, 2)), "goes on after the last scene: action 3")
	require.Contains(t, says(first, first, second, third, scene(film.SceneLook, 3)), "action 1 was already played")
	require.Contains(t, says(first, second, third, scene(film.SceneLook, 9)), "there is no index 9")
}

/*
TestAHighlightIsOnWhatIsClicked moves the highlight of a click from a
button of the same name to the one that is clicked, and no other.
*/
func TestAHighlightIsOnWhatIsClicked(t *testing.T) {
	t.Parallel()

	add := func(index int) browser.Target { return browser.Target{Role: "button", Name: "Add task", Index: index} }
	clicked := add(0)
	recorded := take(0)
	recorded.Screens[0].Places = []browser.Place{
		{Ref: 7, Target: add(0)},
		{Ref: 8, Target: add(1)},
		{Ref: 9, Target: browser.Target{Role: "heading", Name: "To-Do"}},
	}
	recorded.Acts[0].Target = &clicked
	plan := film.Plan{Scenes: []film.Scene{{
		Kind: film.SceneAct, Index: 1, Narration: "Under To-Do, choose Add task.",
		Highlights: []film.Highlight{{Phrase: "To-Do", Element: 9}, {Phrase: "Add task", Element: 8}},
	}}}

	got := plan.Aimed(recorded).Scenes[0].Highlights

	require.Equal(t, 9, got[0].Element)
	require.Equal(t, 7, got[1].Element)
}
