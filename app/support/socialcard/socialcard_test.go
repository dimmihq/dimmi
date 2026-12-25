package socialcard_test

import (
	"bytes"
	stdimage "image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/support/socialcard"
)

/*
draw draws the card and reads the picture back.
*/
func draw(t *testing.T, card socialcard.Card, logo stdimage.Image) stdimage.Image {
	t.Helper()
	out, err := card.Draw(logo)
	require.NoError(t, err)
	img, err := png.Decode(bytes.NewReader(out))
	require.NoError(t, err)

	return img
}

/*
marked reports whether anything but white is drawn in the area.
*/
func marked(img stdimage.Image, area stdimage.Rectangle) bool {
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			if r, g, b, _ := img.At(x, y).RGBA(); r != 0xffff || g != 0xffff || b != 0xffff {
				return true
			}
		}
	}

	return false
}

func TestCard(t *testing.T) {
	t.Parallel()

	card := socialcard.Card{Title: "Reset your password", Name: "Acme", Brand: "#7c3aed"}
	titles := stdimage.Rect(80, 200, 1120, 560)
	logo := stdimage.NewRGBA(stdimage.Rect(0, 0, 10, 10))
	for i := range logo.Pix {
		logo.Pix[i] = 0xff
		if i%4 == 0 {
			logo.Pix[i] = 0
		}
	}

	t.Run("draws the title, the logo and the brand color at the size previews ask for", func(t *testing.T) {
		t.Parallel()
		img := draw(t, card, logo)
		assert.Equal(t, stdimage.Rect(0, 0, 1200, 630), img.Bounds())
		assert.Equal(t, color.RGBA{R: 0x7c, G: 0x3a, B: 0xed, A: 0xff}, color.RGBAModel.Convert(img.At(600, 625)))
		assert.Equal(t, color.RGBA{G: 0xff, B: 0xff, A: 0xff}, color.RGBAModel.Convert(img.At(120, 120)))
		assert.True(t, marked(img, titles))
	})

	t.Run("keeps the longest title inside the margins", func(t *testing.T) {
		t.Parallel()
		for _, title := range []string{strings.Repeat("Wide words ", 13), strings.Repeat("W", 150)} {
			img := draw(t, socialcard.Card{Title: title, Name: "Acme", Brand: "#7c3aed"}, nil)
			assert.False(t, marked(img, stdimage.Rect(1125, 0, 1200, 600)))
			assert.False(t, marked(img, stdimage.Rect(0, 565, 1200, 605)))
		}
	})

	t.Run("shows the logo alone for a title in a script it cannot write", func(t *testing.T) {
		t.Parallel()
		for _, title := range []string{"إعادة تعيين كلمة المرور", "パスワードの再設定", "पासवर्ड रीसेट करें"} {
			img := draw(t, socialcard.Card{Title: title, Name: "Acme", Brand: "#7c3aed"}, logo)
			assert.False(t, marked(img, stdimage.Rect(80, 80, 400, 560)), "no broken letters for "+title)
			assert.True(t, marked(img, stdimage.Rect(550, 200, 650, 350)), "the logo is in the middle")
		}
	})

	t.Run("leaves emoji out and writes the rest", func(t *testing.T) {
		t.Parallel()
		with := draw(t, socialcard.Card{Title: "🎉 Reset your password ❤️", Name: "Acme", Brand: "#7c3aed"}, nil)
		assert.Equal(t, draw(t, card, nil), with)
	})

	t.Run("draws with nothing to show", func(t *testing.T) {
		t.Parallel()
		img := draw(t, socialcard.Card{}, nil)
		assert.True(t, marked(img, stdimage.Rect(0, 615, 1200, 630)), "the strip falls back to a dark color")
	})

	t.Run("names a new version when anything on it changes", func(t *testing.T) {
		t.Parallel()
		seen := map[string]bool{card.Version(): true}
		for _, change := range []func(*socialcard.Card){
			func(c *socialcard.Card) { c.Title = "Other" }, func(c *socialcard.Card) { c.Name = "Other" },
			func(c *socialcard.Card) { c.Brand = "#000000" }, func(c *socialcard.Card) { c.Logo = "logos/a.png" },
		} {
			other := card
			change(&other)
			assert.False(t, seen[other.Version()])
			seen[other.Version()] = true
		}
	})
}
