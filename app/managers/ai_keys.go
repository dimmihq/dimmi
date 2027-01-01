/*
|--------------------------------------------------------------------------
| AI Keys
|--------------------------------------------------------------------------
|
| Every feature that calls a model besides the agents' own answers asks
| here which key to use: pictures, voices, music, video clips and live
| calls. The workspace's own keys come first, then the ones the install
| holds, and within each the maker of the model before OpenRouter. So a
| workspace with one OpenRouter key has every feature but live calls, one with a Muse
| key has what Muse does, and dimmi's own cloud runs on direct keys.
|
| A feature declares itself with Offer when it starts, so the settings
| never promise something this install does not do. One that costs more
| than the install can carry asks for the workspace's own key with
| RequireOwn, and the install's keys never do it.
|
*/

package managers

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/encryption"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/app/support/aikeys"
	"github.com/dimmihq/dimmi/config"
)

/*
ErrNoAIKey is returned for a feature no key turns on.
*/
var ErrNoAIKey = errors.New("no key turns this feature on")

/*
AIAccess is how to reach the model of one feature: the provider, its
address, the model under the provider's name and the key. KeyID is the
workspace's own connection, nil when the install's key is used and the
cost is the workspace's to pay dimmi. Checked says the key passed its last
check; the install's are taken as they are. APIKey is a secret: it goes into a
request and nowhere else.
*/
type AIAccess struct {
	Provider enums.AIProvider
	BaseURL  string
	Model    string
	APIKey   string
	KeyID    *ids.UUID
	Checked  bool
}

/*
Own reports whether the workspace's own key is used, so its provider
bills it and dimmi does not.
*/
func (a AIAccess) Own() bool { return a.KeyID != nil }

/*
String names the access without its key, so printing one never leaks it.
*/
func (a AIAccess) String() string { return string(a.Provider) + ":" + a.Model }

/*
GoString keeps the key out of %#v as well.
*/
func (a AIAccess) GoString() string { return a.String() }

/*
AIKeys finds the key for a feature.
*/
type AIKeys struct {
	DB     *database.DB
	Keys   *encryption.Keys
	Config config.AIManagedConfig

	mu      sync.RWMutex
	offered []enums.AIFeature
	ownOnly []enums.AIFeature
}

/*
NewAIKeys builds the finder, offering what every install does: answers
and search.
*/
func NewAIKeys(db *database.DB, keys *encryption.Keys, cfg config.AIManagedConfig) *AIKeys {
	return &AIKeys{
		DB: db, Keys: keys, Config: cfg,
		offered: []enums.AIFeature{enums.AIFeatureAnswers, enums.AIFeatureSearch},
	}
}

/*
Offer declares that this install does the features.
*/
func (k *AIKeys) Offer(features ...enums.AIFeature) {
	k.mu.Lock()
	defer k.mu.Unlock()
	for _, f := range features {
		if !slices.Contains(k.offered, f) {
			k.offered = append(k.offered, f)
		}
	}
}

/*
Offered lists what this install does, in display order.
*/
func (k *AIKeys) Offered() []enums.AIFeature {
	k.mu.RLock()
	defer k.mu.RUnlock()
	var out []enums.AIFeature
	for _, f := range enums.AIFeatures() {
		if slices.Contains(k.offered, f) {
			out = append(out, f)
		}
	}
	return out
}

/*
RequireOwn has the features done on a workspace's own key only, never on
the install's.
*/
func (k *AIKeys) RequireOwn(features ...enums.AIFeature) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.ownOnly = append(k.ownOnly, features...)
}

/*
NeedsOwn reports whether only a workspace's own key does the feature.
*/
func (k *AIKeys) NeedsOwn(feature enums.AIFeature) bool {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return slices.Contains(k.ownOnly, feature)
}

/*
For is the key to do the feature with for a workspace, ErrNoAIKey when
none turns it on.
*/
func (k *AIKeys) For(ctx context.Context, workspaceID ids.UUID, feature enums.AIFeature) (AIAccess, error) {
	all, err := k.All(ctx, workspaceID, feature)
	if err != nil {
		return AIAccess{}, err
	}
	if len(all) == 0 {
		return AIAccess{}, fmt.Errorf("%w: %s", ErrNoAIKey, feature)
	}
	return all[0], nil
}

/*
All lists every key that does the feature for a workspace, in the order
to try them.
*/
func (k *AIKeys) All(ctx context.Context, workspaceID ids.UUID, feature enums.AIFeature) ([]AIAccess, error) {
	var rows []models.AiProviderKey
	err := k.DB.Transaction(tenancy.With(ctx, workspaceID.String()), func(ctx context.Context, tx *database.Tx) error {
		var err error
		rows, err = models.New(tx).ListProviderKeys(ctx, workspaceID)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("list provider keys: %w", err)
	}

	var out []AIAccess
	for _, row := range KeysFor(rows, feature) {
		creds, err := OpenCredentials(ctx, k.Keys, row)
		if err != nil {
			return nil, err
		}
		provider := enums.AIProvider(row.Provider)
		out = append(out, AIAccess{
			Provider: provider, BaseURL: cmp.Or(str(row.BaseUrl), aikeys.BaseURLOf(provider)),
			Model: aikeys.ModelFor(provider, feature), APIKey: creds.APIKey, KeyID: &row.ID,
			Checked: row.Status == "valid",
		})
	}
	return append(out, k.Installed(feature)...), nil
}

/*
Installed lists the install's own keys that do the feature, in the order
to try them. There is none for a feature that needs the workspace's own.
*/
func (k *AIKeys) Installed(feature enums.AIFeature) []AIAccess {
	if k.NeedsOwn(feature) {
		return nil
	}
	var out []AIAccess
	for _, provider := range aikeys.Order(feature) {
		up := k.upstream(provider)
		if up.APIKey == "" {
			continue
		}
		out = append(out, AIAccess{
			Provider: provider, BaseURL: cmp.Or(up.BaseURL, aikeys.BaseURLOf(provider)),
			Model: aikeys.ModelFor(provider, feature), APIKey: up.APIKey, Checked: true,
		})
	}
	return out
}

/*
upstream is the install's own key for a provider, empty when the install
has no setting for it.
*/
func (k *AIKeys) upstream(provider enums.AIProvider) config.AIManagedUpstream {
	for _, held := range []struct {
		provider enums.AIProvider
		upstream config.AIManagedUpstream
	}{
		{enums.AIProviderOpenAI, k.Config.OpenAI},
		{enums.AIProviderGoogle, k.Config.Google},
		{enums.AIProviderMeta, k.Config.Meta},
		{enums.AIProviderFishAudio, k.Config.FishAudio},
		{enums.AIProviderOpenRouter, k.Config.OpenRouter},
	} {
		if held.provider == provider {
			return held.upstream
		}
	}
	return config.AIManagedUpstream{}
}

/*
KeysFor picks the connections that do the feature, in the order to try
them. One its provider refused is left out; one that could not be
reached at its last check is tried after those that answered.
*/
func KeysFor(rows []models.AiProviderKey, feature enums.AIFeature) []models.AiProviderKey {
	var out, unsure []models.AiProviderKey
	for _, provider := range aikeys.Order(feature) {
		for _, row := range rows {
			switch {
			case row.Provider != string(provider) || row.Status == "invalid":
			case row.Status == "valid":
				out = append(out, row)
			default:
				unsure = append(unsure, row)
			}
		}
	}
	return append(out, unsure...)
}
