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
AIKeyFinder knows the keys of a workspace.
*/
type AIKeyFinder interface {
	/*
		All lists the keys that do a feature, in the order to try them.
	*/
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
	return k.first(ctx, workspaceID, enums.AIFeatureImages, enums.AIProviderOpenAI, presenter.OpenAI)
}

/*
Clips is how they are put on camera.
*/
func (k *PresenterKeys) Clips(ctx context.Context, workspaceID ids.UUID) (presenter.Access, error) {
	return k.first(ctx, workspaceID, enums.AIFeatureVideo, enums.AIProviderMeta, presenter.Meta)
}

/*
first is the first key of the model's maker or of OpenRouter. Other
providers draw pictures too, but none of theirs was tried on a face that
has to stay the same.
*/
func (k *PresenterKeys) first(ctx context.Context, workspaceID ids.UUID, feature enums.AIFeature,
	maker enums.AIProvider, service string,
) (presenter.Access, error) {
	keys, err := k.Keys.All(ctx, workspaceID, feature)
	if err != nil {
		return presenter.Access{}, err
	}
	for _, key := range keys {
		if key.Provider != maker && key.Provider != enums.AIProviderOpenRouter {
			continue
		}
		out := presenter.Access{
			Service: service, URL: strings.TrimSuffix(key.BaseURL, "/"), Key: key.APIKey, Own: key.Own(),
		}
		if key.Provider == enums.AIProviderOpenRouter {
			out.Service = presenter.OpenRouter
		}

		return out, nil
	}

	return presenter.Access{}, nil
}
