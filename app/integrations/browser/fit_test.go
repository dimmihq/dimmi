package browser

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

/*
board is a page with that many cards and, after them, the menu a click
just opened.
*/
func board(cards int) []line {
	var out []line

	for i := range cards {
		out = append(out,
			line{role: "button", text: fmt.Sprintf("card %d %s", i, strings.Repeat("x", 100))},
			line{depth: 1, role: "link", text: "open"})
	}

	out = append(out, line{role: "dialog", text: "Filter"})
	for i := range 20 {
		out = append(out, line{depth: 1, role: "option", text: fmt.Sprintf("choice %d", i)})
	}

	return out
}

/*
TestFitted is that a long page is shortened where it repeats itself, so
what was opened last is still read, and that a short page stays whole.
*/
func TestFitted(t *testing.T) {
	t.Parallel()

	t.Run("a short page stays as it is", func(t *testing.T) {
		t.Parallel()

		view := fitted(board(20))
		assert.Contains(t, view.Outline, "card 19 ")
		assert.NotContains(t, view.Outline, "more like these")
		assert.Empty(t, view.Notes)
	})

	t.Run("a long page keeps a few cards and the whole menu", func(t *testing.T) {
		t.Parallel()

		view := fitted(board(500))
		assert.Contains(t, view.Outline, "card 11 ")
		assert.NotContains(t, view.Outline, "card 12 ")
		assert.Contains(t, view.Outline, "(488 more like these)")
		assert.Contains(t, view.Outline, "choice 19")
		assert.Empty(t, view.Notes)
	})

	t.Run("a page of different things is cut, and says so", func(t *testing.T) {
		t.Parallel()

		var lines []line
		for i := range 2000 {
			lines = append(lines, line{role: "text", text: fmt.Sprintf("words %d and more", i)})
		}

		view := fitted(lines)
		assert.Less(t, len(view.Outline), maxOutline+100)
		assert.Len(t, view.Notes, 1)
	})
}
