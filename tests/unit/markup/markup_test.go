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

			out, err := markup.Draw(markup.Drawing{PNG: page(t, c.text), Scale: 1, Marks: []markup.Mark{c.mark}})
			require.NoError(t, err)
			require.Zero(t, red(t, out.PNG, c.text), "the mark covers text")
			require.Greater(t, red(t, out.PNG, whole), 200, "the mark is not drawn")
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
	out, err := markup.Draw(markup.Drawing{PNG: page(t, stdimage.Rectangle{}), Scale: 1, Marks: []markup.Mark{
		{Kind: markup.KindNumber, X: 100, Y: 180, Width: 196, Height: 24, Number: 1},
		{Kind: markup.KindNumber, X: 300, Y: 180, Width: 60, Height: 24, Number: 2},
	}})
	require.NoError(t, err)
	require.Zero(t, red(t, out.PNG, first))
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

	out, err := markup.Draw(markup.Drawing{
		PNG: page(t, stdimage.Rect(172, 120, 184, 126)), Scale: 1, Marks: marks,
	})
	require.NoError(t, err)

	for i := range marks {
		row := stdimage.Rect(402, 60+32*i, 440, 88+32*i)
		require.Greater(t, red(t, out.PNG, row), 200, "number %d is not in the column", i+1)
	}
}

/*
TestMarksStayWhereTheyArePut is that drawing says where an arrow and a
number went, and that a mark with a place is drawn exactly there, also
in a picture cut to size.
*/
func TestMarksStayWhereTheyArePut(t *testing.T) {
	t.Parallel()

	picture := page(t, stdimage.Rect(312, 170, 420, 214))
	button := func(kind string) markup.Mark {
		return markup.Mark{Kind: kind, X: 250, Y: 180, Width: 60, Height: 24, Number: 3}
	}
	crop := markup.Crop{X: 50, Y: 40, Width: 500, Height: 300}
	first, err := markup.Draw(markup.Drawing{PNG: picture, Scale: 1, Crop: crop, Marks: []markup.Mark{
		button(markup.KindArrow), button(markup.KindNumber),
	}})
	require.NoError(t, err)
	require.NotNil(t, first.Marks[0].From)
	require.NotNil(t, first.Marks[0].To)
	require.NotNil(t, first.Marks[1].At)

	again, err := markup.Draw(markup.Drawing{PNG: picture, Scale: 1, Crop: crop, Marks: first.Marks})
	require.NoError(t, err)
	require.Equal(t, first.Marks, again.Marks)
	require.Equal(t, first.PNG, again.PNG)

	put := button(markup.KindNumber)
	put.At = &markup.Spot{X: 500, Y: 60}
	moved, err := markup.Draw(markup.Drawing{PNG: picture, Scale: 1, Marks: []markup.Mark{put}})
	require.NoError(t, err)
	require.Greater(t, red(t, moved.PNG, stdimage.Rect(484, 44, 516, 76)), 400)
	require.Zero(t, red(t, moved.PNG, stdimage.Rect(200, 100, 400, 300)))
}

/*
TestMarksWearColorsSizesAndText is that a mark is drawn in its color and
size, a label is written, and what cannot be drawn is refused.
*/
func TestMarksWearColorsSizesAndText(t *testing.T) {
	t.Parallel()

	picture, whole := page(t, stdimage.Rectangle{}), stdimage.Rect(0, 0, 600, 400)
	draw := func(m markup.Mark) (markup.Drawn, error) {
		m.X, m.Y, m.Width, m.Height = 100, 100, 80, 30

		return markup.Draw(markup.Drawing{PNG: picture, Scale: 1, Marks: []markup.Mark{m}})
	}

	small, err := draw(markup.Mark{Kind: markup.KindBox, Size: "small"})
	require.NoError(t, err)
	large, err := draw(markup.Mark{Kind: markup.KindBox, Size: "large"})
	require.NoError(t, err)
	require.Greater(t, red(t, large.PNG, whole), red(t, small.PNG, whole)*3/2)

	blue, err := draw(markup.Mark{Kind: markup.KindText, Text: "Начните здесь", Color: "blue"})
	require.NoError(t, err)
	require.Zero(t, red(t, blue.PNG, whole))
	label, err := draw(markup.Mark{Kind: markup.KindText, Text: "Start here"})
	require.NoError(t, err)
	require.Greater(t, red(t, label.PNG, whole), 2000)

	_, err = draw(markup.Mark{Kind: markup.KindText, Text: "从这里开始"})
	require.ErrorIs(t, err, markup.ErrText)

	for _, m := range []markup.Mark{
		{Kind: markup.KindText},
		{Kind: markup.KindBox, Text: "no"},
		{Kind: markup.KindBox, Color: "pink"},
		{Kind: markup.KindBox, Size: "huge"},
		{Kind: markup.KindArrow, From: &markup.Spot{X: 1, Y: 1}},
	} {
		_, err = draw(m)
		require.ErrorIs(t, err, markup.ErrInvalid)
	}
}
