/*
|--------------------------------------------------------------------------
| Marks On A Screenshot
|--------------------------------------------------------------------------
|
| Marks are drawn on a made-up picture with text on the side a mark would
| usually go, to see that they move to where there is room.
|
*/

package markup_test

import (
	"bytes"
	stdimage "image"
	"image/color"
	"image/png"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/support/markup"
)

/*
page is a white picture of 600 by 400, with stripes that stand for text
in the given area.
*/
func page(t *testing.T, text stdimage.Rectangle) []byte {
	t.Helper()

	img := stdimage.NewRGBA(stdimage.Rect(0, 0, 600, 400))
	for y := range 400 {
		for x := range 600 {
			shade := uint8(0xFF)
			if stdimage.Pt(x, y).In(text) && x%6 < 3 {
				shade = 0x20
			}

			img.Set(x, y, color.RGBA{R: shade, G: shade, B: shade, A: 0xFF})
		}
	}

	var out bytes.Buffer
	require.NoError(t, png.Encode(&out, img))

	return out.Bytes()
}

/*
red counts the marked pixels of a picture inside an area.
*/
func red(t *testing.T, picture []byte, area stdimage.Rectangle) int {
	t.Helper()

	img, err := png.Decode(bytes.NewReader(picture))
	require.NoError(t, err)

	count := 0

	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			if r, g, _, _ := img.At(x, y).RGBA(); r > 0xD000 && g < 0x6000 {
				count++
			}
		}
	}

	return count
}

/*
TestMarksKeepOffText is that an arrow and a number go where the picture
is empty, and stay whole at its edge.
*/
func TestMarksKeepOffText(t *testing.T) {
	t.Parallel()

	whole := stdimage.Rect(0, 0, 600, 400)
	button := func(kind string) markup.Mark {
		return markup.Mark{Kind: kind, X: 250, Y: 180, Width: 60, Height: 24, Number: 3}
	}

	for name, c := range map[string]struct {
		text stdimage.Rectangle
		mark markup.Mark
	}{
		"arrow, text on the right": {stdimage.Rect(312, 100, 600, 300), button(markup.KindArrow)},
		"arrow, text on the left":  {stdimage.Rect(0, 100, 248, 300), button(markup.KindArrow)},
		"number, text on the left": {stdimage.Rect(0, 100, 248, 300), button(markup.KindNumber)},
		"number, text above": {
			stdimage.Rect(0, 0, 600, 178), button(markup.KindNumber),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			drawn, err := markup.Draw(markup.Drawing{PNG: page(t, c.text), Scale: 1, Marks: []markup.Mark{c.mark}})
			require.NoError(t, err)
			require.Zero(t, red(t, drawn, c.text), "the mark covers text")
			require.Greater(t, red(t, drawn, whole), 200, "the mark is not drawn")
		})
	}
}

/*
TestMarksKeepOffEachOther is that a number does not land on the next
marked thing.
*/
func TestMarksKeepOffEachOther(t *testing.T) {
	t.Parallel()

	first := stdimage.Rect(100, 180, 296, 204)
	drawn, err := markup.Draw(markup.Drawing{PNG: page(t, stdimage.Rectangle{}), Scale: 1, Marks: []markup.Mark{
		{Kind: markup.KindNumber, X: 100, Y: 180, Width: 196, Height: 24, Number: 1},
		{Kind: markup.KindNumber, X: 300, Y: 180, Width: 60, Height: 24, Number: 2},
	}})
	require.NoError(t, err)
	require.Zero(t, red(t, drawn, first))
}

/*
TestNumbersLineUp is that the numbers of a list stand in one column, also
where one of them would cover a little less elsewhere, and never on each
other.
*/
func TestNumbersLineUp(t *testing.T) {
	t.Parallel()

	var marks []markup.Mark
	for i := range 5 {
		marks = append(marks, markup.Mark{
			Kind: markup.KindNumber, X: 200, Y: float64(60 + 32*i), Width: 200, Height: 28, Number: i + 1,
		})
	}

	drawn, err := markup.Draw(markup.Drawing{
		PNG: page(t, stdimage.Rect(172, 120, 184, 126)), Scale: 1, Marks: marks,
	})
	require.NoError(t, err)

	for i := range marks {
		row := stdimage.Rect(402, 60+32*i, 440, 88+32*i)
		require.Greater(t, red(t, drawn, row), 200, "number %d is not in the column", i+1)
	}
}
