package operator

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/support/markup"
)

/*
TestMarksOnClosesGaps leaves out a number whose element does not show and
counts on without a hole, in the picture and in its recipe.
*/
func TestMarksOnClosesGaps(t *testing.T) {
	asked := capturing{Marks: []askedMark{
		{Kind: markup.KindNumber, Element: 1, Number: 4},
		{Kind: markup.KindNumber, Element: 2, Number: 5},
		{Kind: markup.KindArrow, Element: 3},
		{Kind: markup.KindNumber, Element: 4, Number: 6},
	}}
	box := browser.Box{X: 10, Y: 10, Width: 40, Height: 20}
	picture := browser.Picture{Width: 1000, Height: 800, Boxes: map[int]browser.Box{1: box, 3: box, 4: box}}
	recipe := products.Recipe{Marks: []products.RecipeMark{
		{Kind: markup.KindNumber, Number: 4},
		{Kind: markup.KindNumber, Number: 5},
		{Kind: markup.KindArrow},
		{Kind: markup.KindNumber, Number: 6},
	}}

	marks, err := marksOn(asked, picture, &recipe)
	require.NoError(t, err)
	require.Len(t, marks, 3)
	require.Equal(t, []int{4, 0, 5}, []int{marks[0].Number, marks[1].Number, marks[2].Number})
	require.Equal(t, 5, recipe.Marks[2].Number)
}

/*
TestJoinedFrames puts one frame around the choices of a list, and leaves
frames that lie apart and other marks alone.
*/
func TestJoinedFrames(t *testing.T) {
	row := func(y float64) markup.Mark {
		return markup.Mark{Kind: markup.KindBox, X: 10, Y: y, Width: 80, Height: 20}
	}
	arrow := markup.Mark{Kind: markup.KindArrow, X: 10, Y: 30, Width: 80, Height: 20}

	require.Equal(t, []markup.Mark{arrow, row(200), {Kind: markup.KindBox, X: 10, Y: 10, Width: 80, Height: 65}},
		joined([]markup.Mark{row(10), arrow, row(55), row(200), row(32)}))
}

/*
TestMarksOnFramesWideThings turns an arrow at a wide field into a frame,
in the picture and in its recipe, and leaves one at a button alone.
*/
func TestMarksOnFramesWideThings(t *testing.T) {
	asked := capturing{Marks: []askedMark{{Kind: markup.KindArrow, Element: 1}, {Kind: markup.KindArrow, Element: 2}}}
	picture := browser.Picture{Width: 640, Height: 215, Boxes: map[int]browser.Box{
		1: {X: 1, Y: 1, Width: 600, Height: 60}, 2: {X: 500, Y: 150, Width: 90, Height: 30},
	}}
	recipe := products.Recipe{Marks: []products.RecipeMark{{Kind: markup.KindArrow}, {Kind: markup.KindArrow}}}

	marks, err := marksOn(asked, picture, &recipe)
	require.NoError(t, err)
	require.Equal(t, []string{markup.KindBox, markup.KindArrow}, []string{marks[0].Kind, marks[1].Kind})
	require.Equal(t, markup.KindBox, recipe.Marks[0].Kind)
}
