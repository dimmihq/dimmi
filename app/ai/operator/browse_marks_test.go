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
