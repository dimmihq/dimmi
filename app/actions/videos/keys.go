package videos

import (
	"context"
	"strings"

	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/integrations/presenter"
	"github.com/dimmihq/dimmi/app/managers"
)

/*
AIKeyFinder lists the keys that do a feature for a workspace, in the
order to try them.
*/
type AIKeyFinder interface {
	All(ctx context.Context, workspaceID ids.UUID, feature enums.AIFeature) ([]managers.AIAccess, error)
}

/*
PresenterKeys finds the keys a workspace's presenters are made with: its
own before the install's, and the maker of a model before OpenRouter.
*/
type PresenterKeys struct{ Keys AIKeyFinder }

/*
Pictures is how presenters are drawn and dressed.
*/
func (k *PresenterKeys) Pictures(ctx context.Context, workspaceID ids.UUID) (presenter.Access, error) {
	return k.first(ctx, workspaceID, enums.AIFeatureImages, map[enums.AIProvider]string{
		enums.AIProviderOpenAI: presenter.OpenAI, enums.AIProviderOpenRouter: presenter.OpenRouter,
	})
}

/*
Clips is how they are put on camera.
*/
func (k *PresenterKeys) Clips(ctx context.Context, workspaceID ids.UUID) (presenter.Access, error) {
	return k.first(ctx, workspaceID, enums.AIFeatureVideo, map[enums.AIProvider]string{
		enums.AIProviderMeta: presenter.Meta, enums.AIProviderOpenRouter: presenter.OpenRouter,
	})
}

/*
first is the first key of a service that presenters are made with. Other
providers draw pictures too, but none of theirs was tried on a face that
has to stay the same.
*/
func (k *PresenterKeys) first(ctx context.Context, workspaceID ids.UUID, feature enums.AIFeature,
	services map[enums.AIProvider]string,
) (presenter.Access, error) {
	keys, err := k.Keys.All(ctx, workspaceID, feature)
	if err != nil {
		return presenter.Access{}, err
	}
	for _, key := range keys {
		if service, ok := services[key.Provider]; ok {
			return presenter.Access{
				Service: service, URL: strings.TrimSuffix(key.BaseURL, "/"), Key: key.APIKey, Own: key.Own(),
			}, nil
		}
	}

	return presenter.Access{}, nil
}
