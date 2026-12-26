package film_test

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/integrations/film"
)

const longLine = "You lose an hour to this every week. Someone asks where a task is, and nobody really knows. " +
	"There is a much better way to see it."

/*
hosting is a plan with a line on camera at both ends and the product
between, with its lines.
*/
func hosting(staging, opening string) (film.Plan, []film.Line) {
	p := plan("Click Share.", "The dialog opens.")
	at := func(said string) film.Scene {
		out := slide(said, film.Slide{Layout: film.LayoutTitle, Title: "Tasks"})
		out.OnCamera = true

		return out
	}
	p.Scenes = append([]film.Scene{at(opening)}, append(p.Scenes, p.Scenes[1], p.Scenes[1], at("That is all."))...)

	var lines []film.Line
	for _, n := range p.Narration() {
		lines = append(lines, line(n))
	}

	return p.Staged(staging, lines), lines
}

func places(p film.Plan) []string {
	var out []string
	for _, s := range p.Scenes {
		out = append(out, s.Host)
	}

	return out
}

func TestAHostHasAPlaceInEveryScene(t *testing.T) {
	t.Parallel()

	desk, _ := hosting(film.StagingDesk, "Let me show you.")
	assert.Equal(t, []string{"full", "beside", "beside", "", "", "full"}, places(desk), "the product gets the screen")
	require.NoError(t, desk.Check(take(0)))

	corner, _ := hosting(film.StagingCorner, "Let me show you.")
	assert.Equal(t, []string{"full", "corner", "corner", "corner", "corner", "full"}, places(corner))

	alone := plan("Click Share.", "The dialog opens.")
	assert.Equal(t, alone, alone.Staged(film.StagingDesk, []film.Line{{}, {}}), "nobody is on camera")
}

func TestADeskIsFilmedInShots(t *testing.T) {
	t.Parallel()

	p, lines := hosting(film.StagingDesk, longLine)
	cutTo := film.Cut(film.Style{}, take(0), p, lines)
	reels := cutTo.Reels(p, lines, film.StagingDesk, 30)

	require.Len(t, reels, 3)
	assert.Equal(t, []string{film.CameraFront, film.CameraSide, film.CameraFront},
		[]string{reels[0].Camera, reels[1].Camera, reels[2].Camera})
	assert.True(t, reels[1].Cut)
	assert.False(t, reels[2].Cut)
	assert.InDelta(t, 0.5, reels[1].Lead, 1e-9, "it cuts in as they go on speaking")
	assert.True(t, reels[0].First)
	assert.True(t, reels[2].Last)

	/* Both shots together say the line once, and the second goes on while they show the product. */
	said := reels[0].Beats[0].Text + " " + reels[1].Beats[0].Text
	assert.Equal(t, longLine, said)
	assert.True(t, strings.HasSuffix(reels[0].Beats[0].Text, "."), "a cut waits for the end of a sentence")
	require.Len(t, reels[1].Beats, 3)
	assert.False(t, reels[1].Beats[1].ToViewer)

	/* Nothing is filmed for the scenes that belong to the product. */
	gone := cutTo.Said[3]
	assert.Less(t, reels[1].Until, gone+0.5)
	assert.Greater(t, reels[2].From, cutTo.Said[4])

	for _, r := range reels {
		assert.LessOrEqual(t, r.Seconds(), 8.0)
	}
}

/*
TestFootageIsBoughtForWhatIsSeen counts the seconds: those in which the host
is seen, the silence of a cut and what is missing to a whole second.
*/
func TestFootageIsBoughtForWhatIsSeen(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 5, film.Reel{Until: 5.08}.Bought(), "the last picture stays for a moment")
	assert.Equal(t, 6, film.Reel{Until: 5.2}.Bought())
	assert.Equal(t, 4, film.Reel{Until: 2}.Bought())

	/* A pause in which the first shot can end as its fifth second does. */
	p, lines := hosting(film.StagingDesk, longLine)
	p, lines = film.Plan{Scenes: p.Scenes[:1]}, lines[:1]
	words := lines[0].Words
	from := slices.IndexFunc(words, func(w film.Word) bool { return w.Start > 4.6 })

	for i := from; i < len(words); i++ {
		words[i].Start += 0.5
		words[i].End += 0.5
	}

	lines[0].Seconds += 0.5
	cutTo := film.Cut(film.Style{}, film.Take{}, p, lines)

	paid, seen := 0, 0.0
	for _, r := range cutTo.Reels(p, lines, film.StagingDesk, 30) {
		paid, seen = paid+r.Bought(), seen+r.Until-r.From
	}

	assert.InDelta(t, cutTo.Length, seen, 1e-9)
	assert.LessOrEqual(t, float64(paid), math.Ceil(seen+0.5))
}

func TestAHostComesAndGoes(t *testing.T) {
	t.Parallel()

	p, lines := hosting(film.StagingDesk, longLine)
	cutTo := film.Cut(film.Style{}, take(0), p, lines)

	var cues []film.Cue
	for _, r := range cutTo.Reels(p, lines, film.StagingDesk, 30) {
		cues = append(cues, r.Cue)
	}

	cutTo = cutTo.With(cues)
	at := func(seconds float64) film.Moment { return cutTo.Moment(int(seconds * film.Rate)) }

	assert.Equal(t, 0, at(1).Host.Reel)
	assert.Equal(t, -1, at(1).Picture, "nothing is beside a host who fills the picture")
	assert.Equal(t, 1, at(cutTo.Said[1]).Host.Reel)
	assert.Equal(t, -1, at(cues[1].From+0.05).Host.Before, "a cut does not melt")
	assert.GreaterOrEqual(t, at(cutTo.Said[1]).Picture, 0)
	assert.True(t, at(cutTo.Said[2]).On.Beside)

	alone := at(cutTo.Said[4])
	assert.Equal(t, -1, alone.Host.Reel)
	assert.False(t, alone.On.Beside)
	assert.Equal(t, 1, at(cutTo.Said[3]-0.2).HostWas.Reel, "they melt away with what they were beside")
	assert.Equal(t, 2, at(cutTo.Length-0.1).Host.Reel)
}

/*
TestAPanelComesInBesideTheHost follows a host who lists something, and one
the camera comes closer to.
*/
func TestAPanelComesInBesideTheHost(t *testing.T) {
	t.Parallel()

	p, lines := hosting(film.StagingPanel, longLine)
	assert.Equal(t, []string{"full", "", "", "", "", "full"}, places(p), "never beside the product")

	p.Scenes[5].OnCamera = true
	p.Scenes[5].Slide = &film.Slide{Layout: film.LayoutPoints, Title: "All", Points: []film.Point{{Title: "One"}}}
	p = p.Staged(film.StagingPanel, lines)
	assert.Equal(t, film.HostPanel, p.Scenes[5].Host)
	require.NoError(t, p.Check(take(0)))

	style := film.Style{Staging: film.StagingPanel}
	cutTo := film.Cut(style, take(0), p, lines)
	reels := cutTo.Reels(p, lines, film.StagingPanel, 30)
	require.Len(t, reels, 2, "nothing is filmed for the product")

	cutTo = cutTo.With([]film.Cue{reels[0].Cue, reels[1].Cue})
	at := func(seconds float64) film.Moment { return cutTo.Moment(int(seconds * film.Rate)) }

	assert.Equal(t, -1, at(cutTo.Said[2]).Host.Reel)
	assert.True(t, at(cutTo.Length-0.1).On.Panel)
	assert.Equal(t, -1, at(cutTo.Length-0.1).Picture)

	p.Scenes[5].Slide.Points[0].Title = ""
	require.ErrorIs(t, p.Check(take(0)), film.ErrPlan, "a panel is held to what a slide is held to")
}

func TestAPanelHasWordsThatCanBeRead(t *testing.T) {
	t.Parallel()

	list := film.Slide{Layout: film.LayoutSteps, Title: "A <b>", Points: []film.Point{{Title: "First"}}}
	dark := film.Style{Accent: "#1e1b4b", Language: "ar"}.PanelPage(list, 0)
	assert.Contains(t, dark, "color:#fff")
	assert.Contains(t, dark, `dir="rtl"`)
	assert.Contains(t, dark, "A &lt;b&gt;")
	assert.Contains(t, dark, "1.")
	assert.Contains(t, film.Style{Accent: "#facc15"}.PanelPage(list, 1), "color:#0f172a")
}

func TestReelsChangeBetweenScenes(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("One more word here. ", 12)
	first := slide("Hello there.", film.Slide{Layout: film.LayoutTitle, Title: "Hi"})
	first.OnCamera = true
	p := film.Plan{Scenes: []film.Scene{first}}

	for range 4 {
		p.Scenes = append(p.Scenes, slide(long, film.Slide{Layout: film.LayoutTitle, Title: "More"}))
	}

	last := first
	last.Narration = "Goodbye now."
	p.Scenes = append(p.Scenes, last)
	lines := make([]film.Line, 0, len(p.Scenes))

	for _, s := range p.Scenes {
		lines = append(lines, line(s.Narration))
	}

	p = p.Staged(film.StagingBeside, lines)
	cutTo := film.Cut(film.Style{}, film.Take{}, p, lines)
	reels := cutTo.Reels(p, lines, film.StagingBeside, 30)
	require.Greater(t, len(reels), 1)

	said, from := 0, 0.0

	for _, r := range reels {
		assert.InDelta(t, from, r.From, 1e-9, "no moment is without footage")
		assert.LessOrEqual(t, r.Seconds(), 30.0)
		assert.GreaterOrEqual(t, r.Seconds(), 4.0)
		assert.Equal(t, film.CameraFront, r.Camera)
		assert.False(t, r.Cut)

		for _, b := range r.Beats {
			assert.LessOrEqual(t, b.Until, r.Seconds(), "a line is never cut in two")
		}

		said, from = said+len(r.Beats), r.Until
	}

	assert.Equal(t, len(p.Scenes), said)
	assert.InDelta(t, cutTo.Length, from, 1e-9)
}

func TestAStyleNamesAStagingThereIs(t *testing.T) {
	t.Parallel()

	for _, s := range film.Stagings() {
		_, err := film.Style{Staging: s}.Check()
		require.NoError(t, err)
	}

	panel, err := film.Style{Staging: film.StagingPanel, Captions: film.CaptionsBelow}.Check()
	require.NoError(t, err)
	assert.Equal(t, film.CaptionsBox, panel.Captions, "nothing is below a product that fills the screen")

	_, err = film.Style{Staging: "roof"}.Check()
	require.ErrorIs(t, err, film.ErrStyle)
}

/*
A host who is cut out has no green left around them, also where a hair
and the wall share a pixel.
*/
func TestAHostIsCutOutOfTheirWall(t *testing.T) {
	t.Parallel()

	page := func(c color.Color) []byte {
		var out bytes.Buffer

		img := image.NewRGBA(image.Rect(0, 0, film.Width, film.Height))
		draw.Draw(img, img.Rect, image.NewUniform(c), image.Point{}, draw.Src)
		require.NoError(t, png.Encode(&out, img))

		return out.Bytes()
	}
	white, wall := page(color.White), [3]byte{0, 200, 83}
	brush, err := film.NewBrush(film.Style{
		Accent: "#2563eb", Backdrop: film.BackdropSoft, Captions: film.CaptionsOff, Staging: film.StagingFront,
	}, film.Painted{Back: white, Bare: white, SlideBack: white, Pointer: white})
	require.NoError(t, err)

	host := film.Scene{Kind: film.SceneHost, Host: film.HostFull, Narration: "Hello."}
	line := film.Cut(film.Style{}, film.Take{}, film.Plan{Scenes: []film.Scene{host}}, []film.Line{line("Hello.")})
	footage := film.Picture{Width: film.Width, Height: film.Height, Pix: make([]byte, film.Width*film.Height*3)}

	/* The wall, a brown jacket from the middle on, and a column between them that is half of each. */
	for i := 0; i < len(footage.Pix); i += 3 {
		x := i / 3 % film.Width
		c := wall

		switch {
		case x >= 960 && x < 1600:
			c = [3]byte{120, 60, 20}
		case x >= 940 && x < 960:
			c = [3]byte{84, 102, 39}
		}

		copy(footage.Pix[i:], c[:])
	}

	out := brush.Draw(line.With([]film.Cue{{}}).Moment(30), film.Pictures{Host: &footage})
	at := func(x int) []byte { return out.Pix[(500*film.Width+x)*3:][:3] }

	assert.Equal(t, []byte{255, 255, 255}, at(300), "the wall is gone")
	assert.InDeltaSlice(t, []int{120, 60, 20}, []int{int(at(1200)[0]), int(at(1200)[1]), int(at(1200)[2])}, 2)
	assert.LessOrEqual(t, at(950)[1], max(at(950)[0], at(950)[2]), "nothing at the edge is green")
}
