package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"

	actions "github.com/dimmihq/dimmi/app/actions/widget"
)

func TestEtagMovesWhenCallsAreOffered(t *testing.T) {
	t.Parallel()

	hidden := actions.Config{AppID: "wgt_1", ConfigVersion: 2, Locale: "en"}
	offered := hidden
	offered.Features.Calls = true

	assert.NotEqual(t, etagOf(hidden), etagOf(offered))
	assert.Equal(t, etagOf(hidden), etagOf(hidden))
}
