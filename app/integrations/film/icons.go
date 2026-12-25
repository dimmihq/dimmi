package film

import (
	_ "embed"
	"encoding/json"
	"maps"
	"slices"
	"sync"
)

/*
iconFile holds the drawings slides may show, by a plain name: a choice
of Phosphor's duotone icons (phosphoricons.com, MIT license), each the
inside of an SVG of 256 by 256.
*/
//go:embed icons.json
var iconFile []byte

/*
icons reads the drawings once.
*/
var icons = sync.OnceValue(func() map[string]string { //nolint:gochecknoglobals // Read once, never changed.
	out := map[string]string{}
	_ = json.Unmarshal(iconFile, &out)

	return out
})

/*
Icons are the names of the drawings a slide may show.
*/
func Icons() []string { return slices.Sorted(maps.Keys(icons())) }
