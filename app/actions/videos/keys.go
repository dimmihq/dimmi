package videos

import (
	"context"
	"slices"
	"strings"

	"github.com/dimmihq/dimmi/framework/fault"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/integrations/presenter"
	"github.com/dimmihq/dimmi/app/managers"
)

/*
The reasons a workspace has no presenters that a teammate can do something
about: they turned them off, or did not bring the key for the clips yet.
*/
var (
	ErrPresentersOff = fault.New(fault.Conflict, "presenters_off",
		"Presenters are turned off. An admin can turn them on under Settings, Videos.")
	ErrPresentersNeedKey = fault.New(fault.Conflict, "presenters_need_key",
		"Presenters need your own OpenRouter or Meta Muse key. An admin can add one and turn them on under "+
			"Settings, Videos.")
)

/*
AIKeyFinder knows the keys of a workspace.
*/
type AIKeyFinder interface {
	/*
		All lists the keys that do a feature, in the order to try them.
	*/
	All(ctx context.Context, workspaceID ids.UUID, feature enums.AIFeature) ([]managers.AIAccess, error)

	/*
		NeedsOwn reports whether only a workspace's own key does a feature.
	*/
	NeedsOwn(feature enums.AIFeature) bool
}

/*
PresenterKeys finds the keys a workspace's presenters are made with: its
own before the install's, and the maker of a model before OpenRouter.
*/
type PresenterKeys struct{ Keys AIKeyFinder }

/*
NeedOwn reports whether the clips take the workspace's own key, since the
install pays for none.
*/
func (k *PresenterKeys) NeedOwn() bool {
	return k.Keys.NeedsOwn(enums.AIFeatureVideo)
}

/*
Ready refuses a workspace without a key for clips that passed its check.
*/
func (k *PresenterKeys) Ready(ctx context.Context, workspaceID ids.UUID) error {
	keys, err := k.Keys.All(ctx, workspaceID, enums.AIFeatureVideo)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(keys, func(a managers.AIAccess) bool { return a.Checked }) {
		return ErrPresentersNeedKey
	}

	return nil
}

/*
Pictures is how presenters are drawn and dressed.
*/
func (k *PresenterKeys) Pictures(ctx context.Context, workspaceID ids.UUID) (presenter.Access, error) {
	return k.first(ctx, workspaceID, enums.AIFeatureImages, enums.AIProviderOpenAI)
}

/*
Clips is how they are put on camera.
*/
func (k *PresenterKeys) Clips(ctx context.Context, workspaceID ids.UUID) (presenter.Access, error) {
	return k.first(ctx, workspaceID, enums.AIFeatureVideo, enums.AIProviderMeta)
}

/*
first is the first key of the model's maker or of OpenRouter. Other
providers draw pictures too, but none of theirs was tried on a face that
has to stay the same. The services go by their providers' names.
*/
func (k *PresenterKeys) first(ctx context.Context, workspaceID ids.UUID, feature enums.AIFeature,
	maker enums.AIProvider,
) (presenter.Access, error) {
	keys, err := k.Keys.All(ctx, workspaceID, feature)
	if err != nil {
		return presenter.Access{}, err
	}
	for _, key := range keys {
		if key.Provider != maker && key.Provider != enums.AIProviderOpenRouter {
			continue
		}

		return presenter.Access{
			Service: string(key.Provider), URL: strings.TrimSuffix(key.BaseURL, "/"), Key: key.APIKey, Own: key.Own(),
		}, nil
	}

	return presenter.Access{}, nil
}
