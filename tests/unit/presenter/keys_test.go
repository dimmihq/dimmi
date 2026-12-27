package presenter_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/videos"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/integrations/presenter"
	"github.com/dimmihq/dimmi/app/managers"
)

/*
held are the keys of a workspace, in the order to try them.
*/
type held []managers.AIAccess

func (h held) All(context.Context, ids.UUID, enums.AIFeature) ([]managers.AIAccess, error) {
	return h, nil
}

func TestPresenterKeysTakeTheFirstServiceThatFits(t *testing.T) {
	t.Parallel()

	own := ids.UUID{1}
	keys := &videos.PresenterKeys{Keys: held{
		{Provider: enums.AIProviderGoogle, APIKey: "g"},
		{Provider: enums.AIProviderMeta, BaseURL: "https://meta.example/v1/", APIKey: "m", KeyID: &own},
		{Provider: enums.AIProviderOpenRouter, BaseURL: "https://router.example", APIKey: "o"},
	}}

	pictures, err := keys.Pictures(t.Context(), ids.UUID{})
	require.NoError(t, err)
	clips, err := keys.Clips(t.Context(), ids.UUID{})
	require.NoError(t, err)

	assert.Equal(t, presenter.Access{Service: presenter.OpenRouter, URL: "https://router.example", Key: "o"}, pictures)
	assert.Equal(t, presenter.Access{Service: presenter.Meta, URL: "https://meta.example/v1", Key: "m", Own: true}, clips)

	none, err := (&videos.PresenterKeys{Keys: held{}}).Clips(t.Context(), ids.UUID{})
	require.NoError(t, err)
	assert.False(t, none.Configured())
}
