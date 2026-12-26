/*
|--------------------------------------------------------------------------
| Voice Call Resource
|--------------------------------------------------------------------------
|
| A call as the browser that joins it needs it: where its socket is and
| the token that opens it once, and a caller who waits for a teammate.
|
*/

package resources

import (
	"strings"
	"time"

	"github.com/dimmihq/dimmi/app/ai/voicecalls"
	"github.com/dimmihq/dimmi/app/models"
)

/*
VoiceCall is one side of a call to open. The token is offered as the
socket's second subprotocol, after protocol.
*/
type VoiceCall struct {
	ID             string  `json:"id"`
	Object         string  `json:"object"`
	ConversationID *string `json:"conversation_id"`
	URL            string  `json:"url"`
	Protocol       string  `json:"protocol"`
	Token          string  `json:"token"`
}

/*
NewVoiceCall shapes the call at the base address of this install.
*/
func NewVoiceCall(s voicecalls.Started, base string) VoiceCall {
	out := VoiceCall{
		ID: models.PublicID(models.PrefixVoiceCall, s.Call.ID), Object: "voice_call",
		URL:      "ws" + strings.TrimPrefix(base, "http") + voicecalls.Path,
		Protocol: voicecalls.Protocol, Token: s.Token,
	}
	if s.Call.ConversationID != nil {
		id := models.PublicID(models.PrefixConversation, *s.Call.ConversationID)
		out.ConversationID = &id
	}
	return out
}

/*
WaitingCall is a caller waiting for a teammate since QueuedAt. Ringing
says that it rings for someone now.
*/
type WaitingCall struct {
	ID             string    `json:"id"`
	Object         string    `json:"object"`
	ConversationID string    `json:"conversation_id"`
	Visitor        *string   `json:"visitor"`
	Ringing        bool      `json:"ringing"`
	QueuedAt       time.Time `json:"queued_at"`
}

/*
NewWaitingCall shapes a caller who waits.
*/
func NewWaitingCall(row models.ListQueuedVoiceCallsRow) WaitingCall {
	return WaitingCall{
		ID: models.PublicID(models.PrefixVoiceCall, row.VoiceCall.ID), Object: "waiting_call",
		ConversationID: models.PublicID(models.PrefixConversation, row.Conversation.ID),
		Visitor:        row.Visitor, Ringing: row.VoiceCall.State == voicecalls.StateRinging,
		QueuedAt: *row.VoiceCall.QueuedAt,
	}
}
