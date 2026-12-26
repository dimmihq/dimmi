package film_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/dimmihq/dimmi/app/integrations/film"
)

func TestTheWallIsADustyToneOfTheColor(t *testing.T) {
	t.Parallel()

	for accent, wall := range map[string]string{
		"#2563eb": "#a9b4c1", /* A dusty blue, not a violet. */
		"#0f766e": "#aac1bf",
		"#c2410c": "#c2b0a8",
		"#7c3aed": "#b2a9c1",
		"#111111": "#b5b5b5",
		"#ffffff": "#b5b5b5",
		"nothing": film.Backdrop(film.DefaultAccent),
	} {
		assert.Equal(t, wall, film.Backdrop(accent), accent)
	}
}
