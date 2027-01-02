package billing

import (
	"context"
	"fmt"
	"time"

	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
CheckVideo refuses a video to a workspace that used the free start's and
has no card. Videos that are being made count, so several asked for at
once don't slip through. With a card, or once the plan runs, a video past
the free ones is billed instead.
*/
func (b *Billing) CheckVideo(ctx context.Context, workspaceID ids.UUID) error {
	if b.free(workspaceID) {
		return nil
	}

	has, err := b.HasCard(ctx, workspaceID)
	if err != nil || has {
		return err
	}

	return b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		account, err := b.ensure(ctx, q, workspaceID)
		if err != nil {
			return err
		}

		prices, err := b.prices(account)
		if err != nil {
			return err
		}

		made, err := videosBefore(ctx, q, workspaceID, b.Clock.Now())
		if err != nil {
			return err
		}

		underway, err := q.BillingVideosUnderway(ctx, workspaceID)
		if err != nil {
			return fmt.Errorf("count videos underway: %w", err)
		}

		if made+underway >= prices.FreeVideos {
			return exceptions.ErrFreeVideosUsed
		}

		return nil
	})
}

/*
freeVideosLeft returns how many of the free start's videos were left at
the time, or nil once it ended and the plan's count instead.
*/
func (r reading) freeVideosLeft(ctx context.Context, at time.Time) (*int64, error) {
	if r.account.FreeEndedAt != nil {
		return nil, nil
	}

	made, err := videosBefore(ctx, r.q, r.account.WorkspaceID, at)
	if err != nil {
		return nil, err
	}

	return new(max(r.prices.FreeVideos-made, 0)), nil
}

/*
videosBefore counts the videos the workspace made before the time.
*/
func videosBefore(ctx context.Context, q *models.Queries, workspaceID ids.UUID, at time.Time) (int64, error) {
	made, err := q.BillingVideoUsage(ctx, models.BillingVideoUsageParams{WorkspaceID: workspaceID, Until: at})
	if err != nil {
		return 0, fmt.Errorf("meter earlier videos: %w", err)
	}

	return made, nil
}
