/*
|--------------------------------------------------------------------------
| Pick For A Call
|--------------------------------------------------------------------------
|
| A call rings one teammate at a time, in the order the inbox gives out
| messages, and moves the same cursor, so a call counts as the turn of
| whoever it rings. Two things differ. A caller is waiting on the line,
| so an inbox that assigns by hand takes turns for calls, and a teammate
| at their limit of open conversations is still rung once nobody under
| theirs is free.
|
*/

package assignment

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/models"
)

/*
callLeft is how long after it was last heard of a call that never ended
stops keeping its conversation from being assigned.
*/
const callLeft = 20 * time.Minute

/*
CallPool returns the pick a call in the conversation is given out by.
*/
func CallPool(ctx context.Context, q *models.Queries, c models.Conversation, now time.Time) (PickInput, error) {
	in, _, err := pickInput(ctx, q, c, now)

	return in, err
}

/*
PickForCall picks who a call rings next among the free members of the
pool, nil for nobody.
*/
func PickForCall(ctx context.Context, q *models.Queries, in PickInput, free []ids.UUID) (*ids.UUID, error) {
	if len(free) == 0 {
		return nil, nil //nolint:nilnil // Nobody is an answer.
	}

	kind, poolID := pool(in)

	err := q.EnsureAssignmentCursor(ctx, models.EnsureAssignmentCursorParams{
		PoolKind: kind, PoolID: poolID, WorkspaceID: in.WorkspaceID, Now: in.Now,
	})
	if err != nil {
		return nil, fmt.Errorf("create assignment cursor: %w", err)
	}

	cursor, err := q.LockAssignmentCursor(ctx, models.LockAssignmentCursorParams{
		WorkspaceID: in.WorkspaceID, PoolKind: kind, PoolID: poolID,
	})
	if err != nil {
		return nil, fmt.Errorf("lock assignment cursor: %w", err)
	}

	candidates, err := Candidates(ctx, q, in)
	if err != nil {
		return nil, err
	}

	candidates = slices.DeleteFunc(candidates, func(c Candidate) bool { return !slices.Contains(free, c.ID) })

	chosen, _ := choose(in.Settings.Mode, candidates, cursor.LastMemberID)
	if chosen == nil && len(candidates) > 0 {
		for i := range candidates {
			candidates[i].WhyNot = ""
		}

		chosen, _ = choose(in.Settings.Mode, candidates, cursor.LastMemberID)
	}

	if chosen == nil {
		return nil, nil //nolint:nilnil // Nobody is an answer.
	}

	return chosen, record(ctx, q, in, *chosen)
}
