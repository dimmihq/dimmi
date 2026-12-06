/*
|--------------------------------------------------------------------------
| Deciding What A Room's Message Is
|--------------------------------------------------------------------------
|
| A customer's top-level message in a watched room goes to the decision
| model, or the cheap model on an install without one, with the room's
| recent conversations nobody has answered yet. It says whether the
| message is chatter, which opens nothing, a new request, which opens a
| conversation of its own, or the continuation of one of those
| conversations, which it then joins. The room sets nothing
| about it; a team reply ends a conversation's chance to be joined, since
| only unanswered ones are offered.
|
| A call that fails is tried once more. When the model still fails, or
| the workspace has no model or no spend left, the message opens a
| conversation of its own, so no customer goes unheard, and a real
| failure is logged.
|
*/

package channels

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dimmihq/dimmi/framework/log"

	slackdriver "github.com/dimmihq/dimmi/app/drivers/channel/slack"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/models"
)

/*
How far back the decision looks for open conversations, and how many it
weighs.
*/
const (
	decisionWindow     = 2 * time.Hour
	decisionCandidates = 5
)

/*
decideAndIngest asks the decider about the message and acts on its
answer: nothing for chatter, else ingesting it into the conversation it
continues or a new one.
*/
func (s *Slack) decideAndIngest(ctx context.Context, in ingestion) (bool, error) {
	open, err := s.roomOpenConversations(ctx, &in)
	if err != nil {
		return false, err
	}

	decision := s.decide(ctx, in, open)

	switch decision.Kind {
	case DecisionChatter:
		return false, nil
	case DecisionContinues:
		if key := open[decision.Continues-1].ExternalThreadKey; key != nil {
			in.threadKey = *key
		}
	}

	_, ok, err := s.ingest(ctx, in)

	return ok, err
}

/*
decide returns the decider's answer, retried once, or a new
conversation when there is no decider or no answer.
*/
func (s *Slack) decide(ctx context.Context, in ingestion, open []models.ListRoomOpenConversationsRow) Decision {
	if s.Decider == nil {
		return Decision{Kind: DecisionNew}
	}

	ask := DecideInput{
		WorkspaceID: in.conn.WorkspaceID, ConnectionID: in.conn.ID, RoomID: in.room.ID, Text: in.ev.Text,
		Sensitivity: settingOf(in.room, "request_sensitivity"), Open: make([]OpenConversation, 0, len(open)),
	}

	for _, conv := range open {
		ask.Open = append(ask.Open, OpenConversation{Opening: conv.Opening, SameAuthor: conv.SameAuthor})
	}

	decision, err := s.decideOnce(ctx, ask)
	if retryable(err) {
		decision, err = s.decideOnce(ctx, ask)
	}

	if err != nil && s.Log != nil {
		if retryable(err) {
			s.Log.ErrorContext(ctx, "slack message decision failed", log.String("room", in.room.ID.String()),
				log.Err(err))
		} else {
			s.Log.DebugContext(ctx, "slack message decision skipped", log.String("room", in.room.ID.String()),
				log.Err(err))
		}
	}

	if err != nil {
		return Decision{Kind: DecisionNew}
	}

	return decision
}

/*
decideOnce asks the decider once, reading an answer that names no open
conversation as a new one.
*/
func (s *Slack) decideOnce(ctx context.Context, in DecideInput) (Decision, error) {
	decision, err := s.Decider.Decide(ctx, in)
	if err != nil {
		return Decision{}, err
	}

	switch decision.Kind {
	case DecisionChatter, DecisionNew:
		return Decision{Kind: decision.Kind}, nil
	case DecisionContinues:
		if decision.Continues >= 1 && decision.Continues <= len(in.Open) {
			return decision, nil
		}
	}

	return Decision{Kind: DecisionNew}, nil
}

/*
retryable reports whether a decider's failure may pass on a second try:
any failure but a workspace with no model or no spend left.
*/
func retryable(err error) bool {
	return err != nil && !errors.Is(err, ErrNoVerdict)
}

/*
roomOpenConversations returns the room's newest unanswered open
conversations started within the decision window, with their openings
and whether the message's author started them.
*/
func (s *Slack) roomOpenConversations(ctx context.Context, in *ingestion) (
	[]models.ListRoomOpenConversationsRow, error,
) {
	var open []models.ListRoomOpenConversationsRow

	err := s.read(ctx, func(q *models.Queries) error {
		var err error

		open, err = q.ListRoomOpenConversations(ctx, models.ListRoomOpenConversationsParams{
			WorkspaceID: in.conn.WorkspaceID, ChannelConnectionID: in.conn.ID,
			KeyPrefix: slackdriver.RoomThreadPrefix(in.room.ID), Since: s.Clock.Now().Add(-decisionWindow),
			MaxRows:      decisionCandidates,
			IdentityType: string(enums.IdentityTypeSlackUser), IdentityValue: in.author.identity,
		})
		if err != nil {
			return fmt.Errorf("list room conversations: %w", err)
		}

		return nil
	})

	return open, err
}
