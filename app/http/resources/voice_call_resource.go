/*
|--------------------------------------------------------------------------
| Voice Call Resource
|--------------------------------------------------------------------------
|
| A call as the browser that joins it needs it: where its socket is and
| the token that opens it once.
|
*/

package resources

import (
	"strings"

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
