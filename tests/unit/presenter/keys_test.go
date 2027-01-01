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

func (held) NeedsOwn(enums.AIFeature) bool { return true }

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

func TestPresentersTurnOnWithACheckedKey(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		keys held
		want error
	}{
		"no key":                  {nil, videos.ErrPresentersNeedKey},
		"a key that did not pass": {held{{Provider: enums.AIProviderMeta}}, videos.ErrPresentersNeedKey},
		"one that did":            {held{{Provider: enums.AIProviderMeta}, {Checked: true}}, nil},
	} {
		keys := &videos.PresenterKeys{Keys: c.keys}
		require.ErrorIs(t, keys.Ready(t.Context(), ids.UUID{}), c.want, name)
		assert.True(t, keys.NeedOwn(), name)
	}
}
