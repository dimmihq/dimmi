/*
|--------------------------------------------------------------------------
| Widget Call Controller
|--------------------------------------------------------------------------
|
| Starts a visitor's voice call. The call then goes on over its socket.
|
*/

package widget

import (
	"context"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/ids"

	actions "github.com/dimmihq/dimmi/app/actions/widget"
	"github.com/dimmihq/dimmi/app/ai/voicecalls"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/http/requests"
	"github.com/dimmihq/dimmi/app/http/resources"
	"github.com/dimmihq/dimmi/app/models"
)

/*
CallOutput is a call to join.
*/
type CallOutput struct {
	Body fhttp.Resource[resources.VoiceCall]
}

/*
CallController starts calls. BaseURL returns the base address a request
reached this install on.
*/
type CallController struct {
	Calls   *voicecalls.Calls
	IDs     *ids.Registry
	BaseURL func(ctx context.Context) string
}

/*
Store starts a call.
*/
func (c *CallController) Store(ctx context.Context, in *requests.StoreWidgetCallRequest) (*CallOutput, error) {
	var conversation *ids.UUID
	if in.Body.ConversationID != nil {
		id, err := c.IDs.Decode(string(models.PrefixConversation), *in.Body.ConversationID)
		if err != nil {
			return nil, exceptions.ErrWidgetConversationNotFound
		}
		conversation = &id
	}
	session, _ := actions.CurrentSession(ctx)
	resolved, _ := actions.CurrentResolved(ctx)
	started, err := c.Calls.Start(ctx, actions.Authenticated{Session: session, Resolved: resolved}, conversation)
	if err != nil {
		return nil, err
	}
	return &CallOutput{Body: fhttp.NewResource(resources.NewVoiceCall(started, c.BaseURL(ctx)))}, nil
}
