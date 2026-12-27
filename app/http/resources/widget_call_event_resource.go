/*
|--------------------------------------------------------------------------
| Widget Call Event Resource
|--------------------------------------------------------------------------
|
| What a visitor sees in their chat of a voice call: that it started, which
| teammate joined it, and how it ended. It keeps the team's own words for
| how a call ended to the team.
|
*/

package resources

import (
	"encoding/json"
	"time"

	"github.com/dimmihq/dimmi/app/actions/widget"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/models"
)

/*
WidgetCallEvent is one thing that happened on a voice call. Name is
call.started, call.answered or call.ended. Teammate is who answered, and
null on the others. DurationSeconds and Missed are set once the call
ended; a missed call is one no teammate picked up though the visitor
asked for one. WaitedSeconds is how long the visitor waited for a
teammate, null when they did not.
*/
type WidgetCallEvent struct {
	ID              string         `json:"id"`
	Object          string         `json:"object"`
	ConversationID  string         `json:"conversation_id"`
	CallID          string         `json:"call_id"`
	Name            string         `json:"name"`
	Teammate        *widget.Author `json:"teammate"`
	DurationSeconds *int64         `json:"duration_seconds"`
	WaitedSeconds   *int64         `json:"waited_seconds"`
	Missed          bool           `json:"missed"`
	CreatedAt       time.Time      `json:"created_at"`
}

/*
NewWidgetCallEvent returns the timeline entry as a visitor sees it.
*/
func NewWidgetCallEvent(v widget.VisibleMessage) WidgetCallEvent {
	var e struct {
		Name            string `json:"name"`
		CallID          string `json:"call_id"`
		Reason          string `json:"reason"`
		DurationSeconds *int64 `json:"duration_seconds"`
		WaitedSeconds   *int64 `json:"waited_seconds"`
		Missed          bool   `json:"missed"`
	}
	_ = json.Unmarshal(v.Message.Event, &e)

	out := WidgetCallEvent{
		ID: models.PublicID(models.PrefixMessage, v.Message.ID), Object: "call_event",
		ConversationID: models.PublicID(models.PrefixConversation, v.Message.ConversationID),
		CallID:         e.CallID, Name: e.Name, DurationSeconds: e.DurationSeconds,
		WaitedSeconds: e.WaitedSeconds, Missed: e.Missed || e.Reason == "unanswered",
		CreatedAt: v.Message.CreatedAt.UTC(),
	}
	if v.Author.Type == string(enums.AuthorTypeMember) {
		out.Teammate = &v.Author
	}

	return out
}
