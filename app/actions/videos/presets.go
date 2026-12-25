package videos

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/integrations/presenter"
	"github.com/dimmihq/dimmi/app/models"
)

/*
MaxWishes is how long the wishes for a kind of video may be, in letters.
*/
const MaxWishes = 2000

/*
Preset is how a workspace wants a kind of video: in words, and what it
has different from the settings.
*/
type Preset struct {
	Kind   string `json:"kind"`
	Wishes string `json:"wishes"`
	Look   Look   `json:"look"`
}

/*
empty reports whether a preset wants nothing.
*/
func (p Preset) empty() bool { return p.Wishes == "" && p.Look == Look{} }

/*
Presets returns what a workspace wants for each kind it said something
about.
*/
func (p *Preferences) Presets(ctx context.Context, m authz.Membership) ([]Preset, error) {
	if err := products.RequireRead(m); err != nil {
		return nil, err
	}

	return p.wanted(ctx, m.Workspace.ID)
}

func (p *Preferences) wanted(ctx context.Context, workspaceID ids.UUID) ([]Preset, error) {
	var rows []models.VideoPreset

	err := p.DB.Transaction(tenancy.With(ctx, workspaceID.String()), func(ctx context.Context, tx *database.Tx) error {
		var err error

		rows, err = models.New(tx).ListVideoPresets(ctx, workspaceID)

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("read video presets: %w", err)
	}

	out := make([]Preset, len(rows))
	for i, r := range rows {
		out[i] = Preset{Kind: r.Kind, Wishes: r.Wishes}
		_ = json.Unmarshal(r.Look, &out[i].Look)
	}

	return out, nil
}

/*
SavePreset keeps how a kind of video is wanted, in place of what was kept
before. One that wants nothing is forgotten. Whoever writes articles may
do this: it changes videos, not the workspace's settings.
*/
func (p *Preferences) SavePreset(ctx context.Context, m authz.Membership, in Preset) (Preset, error) {
	if !m.Can("articles:write") {
		return in, exceptions.ErrForbidden
	}

	in.Wishes = strings.TrimSpace(in.Wishes)

	if _, ok := FindKind(in.Kind); !ok && in.Kind != KindEvery {
		return in, invalid("kind", "Choose a kind of video from the list.")
	}

	if utf8.RuneCountInString(in.Wishes) > MaxWishes {
		return in, invalid("wishes", fmt.Sprintf("Use %d characters at most.", MaxWishes))
	}

	if err := p.CheckLook(ctx, m, in.Look); err != nil {
		return in, err
	}

	err := p.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		if in.empty() {
			return models.New(tx).DeleteVideoPreset(ctx, models.DeleteVideoPresetParams{
				WorkspaceID: m.Workspace.ID, Kind: in.Kind,
			})
		}

		_, err := models.New(tx).SaveVideoPreset(ctx, models.SaveVideoPresetParams{
			WorkspaceID: m.Workspace.ID, Kind: in.Kind, Wishes: in.Wishes, Look: encode(in.Look),
			UpdatedByMemberID: &m.Member.ID, Now: p.Clock.Now(),
		})

		return err
	})
	if err != nil {
		return in, fmt.Errorf("save a video preset: %w", err)
	}

	return in, nil
}

/*
Reword changes what is kept in words for a kind of video, and leaves its
look. A kind nothing is kept for is not found.
*/
func (p *Preferences) Reword(ctx context.Context, m authz.Membership, kind, wishes string) (Preset, error) {
	saved, err := p.Presets(ctx, m)
	if err != nil {
		return Preset{}, err
	}

	i := slices.IndexFunc(saved, func(s Preset) bool { return s.Kind == kind })
	if i < 0 {
		return Preset{}, exceptions.ErrNotFound
	}

	saved[i].Wishes = wishes

	return p.SavePreset(ctx, m, saved[i])
}

/*
CheckLook refuses a look that names something there is not.
*/
func (p *Preferences) CheckLook(ctx context.Context, m authz.Membership, l Look) error {
	settings, err := p.Of(ctx, m.Workspace.ID)
	if err != nil {
		return err
	}

	_, err = p.lay(ctx, m.Workspace.ID, l, settings)

	return err
}

/*
lay puts a look over settings. A ready-made presenter speaks with the
voice that suits them, unless the look names another.
*/
func (p *Preferences) lay(ctx context.Context, workspaceID ids.UUID, l Look, on Settings) (Settings, error) {
	next, err := l.On(on)
	if err != nil || l.Presenter == "" {
		return next, err
	}

	who, err := p.Presenters.named(ctx, workspaceID, l.Presenter)
	if err != nil {
		return on, err
	}

	next.Presenter = who

	for _, ready := range presenter.Presenters() {
		if ready.Key == who && l.Voice == "" {
			next.Voice = ready.Voice
		}
	}

	return next, nil
}

/*
For returns what a video is made with: the workspace's settings with what
it wants for every video, then for this kind, then for this one laid over
them. The wishes come in the same order, the closest last.
*/
func (p *Preferences) For(ctx context.Context, row models.ArticleVideo) (Settings, []string, error) {
	settings, err := p.Of(ctx, row.WorkspaceID)
	if err != nil {
		return settings, nil, err
	}

	saved, err := p.wanted(ctx, row.WorkspaceID)
	if err != nil {
		return settings, nil, err
	}

	brief := BriefOf(row)

	var layers []Preset

	for _, kind := range []string{KindEvery, row.Kind} {
		for _, s := range saved {
			if s.Kind == kind {
				layers = append(layers, s)
			}
		}
	}

	var wishes []string

	for _, l := range append(layers, Preset{Wishes: brief.Wishes, Look: brief.Look}) {
		/* What was right when it was said may be gone since, and is no reason to make no video. */
		if next, err := p.lay(ctx, row.WorkspaceID, l.Look, settings); err == nil {
			settings = next
		}

		if l.Wishes != "" {
			wishes = append(wishes, l.Wishes)
		}
	}

	return settings, wishes, nil
}
