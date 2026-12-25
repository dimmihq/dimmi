/*
|--------------------------------------------------------------------------
| Rows Of A List
|--------------------------------------------------------------------------
|
| What a list of conversations shows of the work behind each: the
| customer's ticket and the clock to count down to. Both are read for the
| whole page at once. The caller has already listed the conversations, so
| the member may read them.
|
*/

package sla

import (
	"context"
	"fmt"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/models"
)

/*
RowsInput is the page's conversations, who reads them, and which of the
two to read.
*/
type RowsInput struct {
	Membership    authz.Membership
	Conversations []ids.UUID
	Tickets       bool
	Clocks        bool
}

/*
Rows holds each conversation's ticket and clock, for those that have
one.
*/
type Rows struct {
	Tickets map[ids.UUID]models.Ticket
	Clocks  map[ids.UUID]models.SlaClock
}

/*
Rows reads the tickets and clocks of a page. A member who may not read
tickets gets none.
*/
func (s *SLA) Rows(ctx context.Context, in RowsInput) (Rows, error) {
	out := Rows{Tickets: map[ids.UUID]models.Ticket{}, Clocks: map[ids.UUID]models.SlaClock{}}
	in.Tickets = in.Tickets && in.Membership.Can("tickets:read")

	if len(in.Conversations) == 0 || (!in.Tickets && !in.Clocks) {
		return out, nil
	}

	err := s.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)

		if in.Tickets {
			if err := rowTickets(ctx, q, in, out.Tickets); err != nil {
				return err
			}
		}

		if in.Clocks {
			return rowClocks(ctx, q, in, out.Clocks)
		}

		return nil
	})

	return out, err
}

/*
rowTickets reads the tickets of the page into the map.
*/
func rowTickets(ctx context.Context, q *models.Queries, in RowsInput, into map[ids.UUID]models.Ticket) error {
	list, err := q.ListConversationTickets(ctx, models.ListConversationTicketsParams{
		WorkspaceID: in.Membership.Workspace.ID, ConversationIds: in.Conversations,
	})
	if err != nil {
		return fmt.Errorf("list tickets of rows: %w", err)
	}

	for _, t := range list {
		into[*t.ConversationID] = t
	}

	return nil
}

/*
rowClocks reads the clocks of the page into the map.
*/
func rowClocks(ctx context.Context, q *models.Queries, in RowsInput, into map[ids.UUID]models.SlaClock) error {
	list, err := q.ListConversationNextClocks(ctx, models.ListConversationNextClocksParams{
		WorkspaceID: in.Membership.Workspace.ID, ConversationIds: in.Conversations,
	})
	if err != nil {
		return fmt.Errorf("list sla clocks of rows: %w", err)
	}

	for _, k := range list {
		into[k.RowID] = k.SlaClock
	}

	return nil
}
