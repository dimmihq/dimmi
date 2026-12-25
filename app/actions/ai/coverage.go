/*
|--------------------------------------------------------------------------
| What the Keys Turn On
|--------------------------------------------------------------------------
|
| The settings page says plainly which of dimmi's AI features work and
| on whose key: the workspace's own connection, or what the install
| comes with. Only features this install does are listed, so nothing is
| promised that is not there.
|
*/

package ai

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/managers"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/app/support/aikeys"
)

/*
SearchIndex is the workspace's search by meaning, which a connection can
turn on.
*/
type SearchIndex interface {
	/*
		Begin starts it for a workspace that has none.
	*/
	Begin(ctx context.Context, tx *database.Tx, workspaceID ids.UUID) error

	/*
		Leave moves it off a deleted connection.
	*/
	Leave(ctx context.Context, tx *database.Tx, workspaceID, keyID ids.UUID) error
}

/*
FeatureCoverage says whether one feature works for the workspace. KeyID
is the workspace's own connection that does it, nil when the install's
built-in models do or when nothing does.
*/
type FeatureCoverage struct {
	Feature enums.AIFeature
	On      bool
	KeyID   *ids.UUID
}

/*
connections are the workspace's AI settings and its own keys.
*/
type connections struct {
	settings models.WorkspaceAiSetting
	keys     []models.AiProviderKey
}

/*
coverage reports each feature the install does, in display order.
*/
func (a *Agents) coverage(ctx context.Context, q *models.Queries, settings models.WorkspaceAiSetting,
	keys []models.AiProviderKey,
) ([]FeatureCoverage, error) {
	var out []FeatureCoverage
	for _, feature := range a.features() {
		c, err := a.covered(ctx, q, FeatureCoverage{Feature: feature}, connections{settings, keys})
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

/*
covered reports one feature. Answers and search run on what the
workspace chose; any other runs on its own first connection that does
it, else on the install's key.
*/
func (a *Agents) covered(ctx context.Context, q *models.Queries, c FeatureCoverage, has connections,
) (FeatureCoverage, error) {
	if c.Feature == enums.AIFeatureAnswers {
		c.On, c.KeyID = answersOn(has.settings, has.keys)
		return c, nil
	}
	if c.Feature == enums.AIFeatureSearch {
		var err error
		c.On, c.KeyID, err = searchOn(ctx, q, has.settings.WorkspaceID)
		return c, err
	}
	if own := connected(managers.KeysFor(has.keys, c.Feature)); len(own) > 0 {
		c.On, c.KeyID = true, &own[0].ID
		return c, nil
	}
	c.On = a.AIKeys != nil && len(a.AIKeys.Installed(c.Feature)) > 0
	return c, nil
}

/*
features lists what this install does.
*/
func (a *Agents) features() []enums.AIFeature {
	if a.AIKeys == nil {
		return []enums.AIFeature{enums.AIFeatureAnswers, enums.AIFeatureSearch}
	}
	return a.AIKeys.Offered()
}

/*
connected keeps the connections whose last check passed.
*/
func connected(keys []models.AiProviderKey) []models.AiProviderKey {
	return slices.DeleteFunc(slices.Clone(keys), func(k models.AiProviderKey) bool { return k.Status != "valid" })
}

/*
answersOn picks the connection answers are written on: the workspace's
choice when it works, else its first own connection that can answer, else
the built-in one.
*/
func answersOn(settings models.WorkspaceAiSetting, keys []models.AiProviderKey) (bool, *ids.UUID) {
	usable := connected(keys)
	builtin := slices.ContainsFunc(usable, func(k models.AiProviderKey) bool {
		return k.Provider == string(enums.AIProviderDimmi)
	})
	own := connected(managers.KeysFor(keys, enums.AIFeatureAnswers))
	for _, k := range own {
		if settings.AnswerKeyID != nil && k.ID == *settings.AnswerKeyID {
			return true, &k.ID
		}
	}
	if builtin {
		return true, nil
	}
	if len(own) > 0 {
		return true, &own[0].ID
	}
	return false, nil
}

/*
searchOn reports whether the workspace searches by meaning, or is
building its first index to, and with which connection.
*/
func searchOn(ctx context.Context, q *models.Queries, workspaceID ids.UUID) (bool, *ids.UUID, error) {
	s, err := q.FindKnowledgeSettings(ctx, workspaceID)
	if errors.Is(err, database.ErrNotFound) {
		return false, nil, nil
	}
	if err != nil {
		return false, nil, fmt.Errorf("find knowledge settings: %w", err)
	}
	if s.ActiveModelKey != nil {
		return true, s.EmbeddingKeyID, nil
	}
	return s.PendingModelKey != nil, s.PendingKeyID, nil
}

/*
connectable lists the providers a workspace can connect, each with the
features its key turns on here. A provider that would turn on nothing
this install does is left out.
*/
func (a *Agents) connectable() []ProviderDescriptor {
	offered := a.features()
	var out []ProviderDescriptor
	for _, p := range providers(a.Config) {
		p.Features = []enums.AIFeature{}
		for _, f := range offered {
			if aikeys.Turns(p.ID, f) || p.ID == enums.AIProviderDimmi {
				p.Features = append(p.Features, f)
			}
		}
		if len(p.Features) > 0 {
			out = append(out, p)
		}
	}
	return out
}

/*
answers reports whether a connection has models that write answers, so a
connection for pictures or voices alone is never made an agent's.
*/
func answers(key models.AiProviderKey) bool {
	provider := enums.AIProvider(key.Provider)
	return provider == enums.AIProviderDimmi || aikeys.Turns(provider, enums.AIFeatureAnswers)
}
