/*
|--------------------------------------------------------------------------
| Grouping A Room's Messages
|--------------------------------------------------------------------------
|
| A room's trigger decides whether a top-level message opens a
| conversation; its grouping decides which conversation the message
| lands in. By time, a message joins its author's unanswered
| conversation started within the room's window, two minutes unless set,
| and, when the room sets one, anyone's unanswered conversation started
| within a second window. By meaning, the cheap model reads the room's
| recent unanswered conversations and says which one the message
| continues. One per message gives every message its own conversation.
| A reply from the team ends a group, since only unanswered
| conversations are joined.
|
| A room that never chose a grouping follows its trigger, as before:
| "each new question" groups by time, the other triggers give every
| message its own conversation, and the AI trigger keeps its own
| follow-up rule. Grouping by meaning without a model, or with one that
| keeps failing after a retry, groups by time instead, the way the AI
| trigger falls back to grouping by author.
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
Room setting keys for grouping, the longest window a room may set, how
far back grouping by meaning looks, and how many conversations it
weighs.
*/
const (
	settingGrouping       = "grouping"
	settingGroupWindow    = "group_window_seconds"
	settingGroupAnyAuthor = "group_any_author_seconds"
	maxGroupWindowSeconds = 86400
	meaningWindow         = 2 * time.Hour
	meaningCandidates     = 5
)

/*
groupingOf is the room's grouping: the one it chose, or the one its
trigger implies.
*/
func groupingOf(room *models.ChannelRoom) enums.RoomGrouping {
	if chosen := settingOf(room, settingGrouping); chosen != "" {
		return enums.RoomGrouping(chosen)
	}

	if enums.RoomTrigger(room.Trigger) == enums.RoomTriggerAuthorWindow {
		return enums.RoomGroupingTimeWindow
	}

	return enums.RoomGroupingPerMessage
}

/*
chosenGrouping reports whether the room chose a grouping of its own.
*/
func chosenGrouping(room *models.ChannelRoom) bool {
	return settingOf(room, settingGrouping) != ""
}

/*
group points the message at the conversation the room's grouping joins
it to, leaving its own thread when there is none.
*/
func (s *Slack) group(ctx context.Context, in *ingestion) error {
	switch groupingOf(in.room) {
	case enums.RoomGroupingPerMessage:
		return nil
	case enums.RoomGroupingMeaning:
		return s.groupByMeaning(ctx, in)
	case enums.RoomGroupingTimeWindow:
		return s.groupByTime(ctx, in)
	}

	return s.groupByTime(ctx, in)
}

/*
groupByTime joins the message to its author's unanswered conversation
within the room's window, or else to anyone's within the room's
any-author window when it sets one.
*/
func (s *Slack) groupByTime(ctx context.Context, in *ingestion) error {
	own := in.threadKey

	if window := s.sameAuthorWindow(in.room); window > 0 {
		if err := s.joinWindow(ctx, in, window); err != nil || in.threadKey != own {
			return err
		}
	}

	seconds := min(numberOf(in.room, settingGroupAnyAuthor), maxGroupWindowSeconds)
	if seconds <= 0 {
		return nil
	}

	open, err := s.roomOpenConversations(ctx, in, time.Duration(seconds)*time.Second, 1)
	if err != nil || len(open) == 0 {
		return err
	}

	if open[0].ExternalThreadKey != nil {
		in.threadKey = *open[0].ExternalThreadKey
	}

	return nil
}

/*
sameAuthorWindow is how long a person's messages join their own
unanswered conversation in the room: the room's window, or the install's
when the room sets none.
*/
func (s *Slack) sameAuthorWindow(room *models.ChannelRoom) time.Duration {
	if _, set := rawSetting(room, settingGroupWindow); set {
		return time.Duration(min(numberOf(room, settingGroupWindow), maxGroupWindowSeconds)) * time.Second
	}

	return s.Config.GroupWindow
}

/*
groupByMeaning asks the matcher which of the room's recent unanswered
conversations the message continues, and joins it. Without a matcher or
a model it groups by time; a matcher that fails twice is logged and the
room groups by time.
*/
func (s *Slack) groupByMeaning(ctx context.Context, in *ingestion) error {
	if s.Matcher == nil {
		return s.groupByTime(ctx, in)
	}

	open, err := s.roomOpenConversations(ctx, in, meaningWindow, meaningCandidates)
	if err != nil || len(open) == 0 {
		return err
	}

	openings := make([]string, 0, len(open))
	for _, conv := range open {
		openings = append(openings, conv.Opening)
	}

	match := MatchInput{
		WorkspaceID: in.conn.WorkspaceID, ConnectionID: in.conn.ID, RoomID: in.room.ID, Text: in.ev.Text,
		Openings: openings,
	}

	verdict, err := s.matchOnce(ctx, match)
	if retryable(err) {
		verdict, err = s.matchOnce(ctx, match)
	}

	if err != nil {
		if retryable(err) {
			s.Log.ErrorContext(ctx, "slack grouping by meaning failed", log.String("room", in.room.ID.String()),
				log.Err(err))
		}

		return s.groupByTime(ctx, in)
	}

	if verdict.Continues > 0 && open[verdict.Continues-1].ExternalThreadKey != nil {
		in.threadKey = *open[verdict.Continues-1].ExternalThreadKey
	}

	return nil
}

/*
matchOnce asks the matcher once.
*/
func (s *Slack) matchOnce(ctx context.Context, in MatchInput) (MatchVerdict, error) {
	verdict, err := s.Matcher.Match(ctx, in)
	if err == nil && (verdict.Continues < 0 || verdict.Continues > len(in.Openings)) {
		return MatchVerdict{}, nil
	}

	return verdict, err
}

/*
retryable reports whether a matcher's failure may pass on a second try:
any failure but a workspace with no model or no spend left.
*/
func retryable(err error) bool {
	return err != nil && !errors.Is(err, ErrNoVerdict)
}

/*
roomOpenConversations returns the room's newest unanswered open
conversations started within the window, with their openings.
*/
func (s *Slack) roomOpenConversations(ctx context.Context, in *ingestion, window time.Duration, limit int32) (
	[]models.ListRoomOpenConversationsRow, error,
) {
	var open []models.ListRoomOpenConversationsRow

	err := s.read(ctx, func(q *models.Queries) error {
		var err error

		open, err = q.ListRoomOpenConversations(ctx, models.ListRoomOpenConversationsParams{
			WorkspaceID: in.conn.WorkspaceID, ChannelConnectionID: in.conn.ID,
			KeyPrefix: slackdriver.RoomThreadPrefix(in.room.ID), Since: s.Clock.Now().Add(-window), MaxRows: limit,
		})
		if err != nil {
			return fmt.Errorf("list room conversations: %w", err)
		}

		return nil
	})

	return open, err
}
