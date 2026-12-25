package toolset_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/dimmihq/dimmi/app/ai/toolset"
)

func TestCompactKeepsWhatNamesAPlace(t *testing.T) {
	t.Parallel()

	const id = "01mapg7g7ae1eteg8dkd14kpa3"

	set := (&toolset.Set{}).WithCompact()

	assert.Equal(t, "The article a1", set.Compact("The article art_"+id))
	assert.Equal(t, "https://help.example.com/art_"+id, set.Compact("https://help.example.com/art_"+id))
	assert.Equal(t, `::embed[Sort]{src="video:avid_`+id+`"}`, set.Compact(`::embed[Sort]{src="video:avid_`+id+`"}`),
		"a video keeps the name the article is written with")
}
