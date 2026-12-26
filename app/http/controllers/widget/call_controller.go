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
Store starts a call, or takes the visitor back to the one they name.
*/
func (c *CallController) Store(ctx context.Context, in *requests.StoreWidgetCallRequest) (*CallOutput, error) {
	session, _ := actions.CurrentSession(ctx)
	resolved, _ := actions.CurrentResolved(ctx)
	auth := actions.Authenticated{Session: session, Resolved: resolved}
	if in.Body.CallID != nil {
		id, err := c.IDs.Decode(string(models.PrefixVoiceCall), *in.Body.CallID)
		if err != nil {
			return nil, exceptions.ErrCallOver
		}
		return c.join(ctx)(c.Calls.Resume(ctx, auth, id))
	}
	var conversation *ids.UUID
	if in.Body.ConversationID != nil {
		id, err := c.IDs.Decode(string(models.PrefixConversation), *in.Body.ConversationID)
		if err != nil {
			return nil, exceptions.ErrWidgetConversationNotFound
		}
		conversation = &id
	}
	return c.join(ctx)(c.Calls.Start(ctx, auth, conversation))
}

/*
join shapes a call to join, or passes on why there is none.
*/
func (c *CallController) join(ctx context.Context) func(voicecalls.Started, error) (*CallOutput, error) {
	return func(started voicecalls.Started, err error) (*CallOutput, error) {
		if err != nil {
			return nil, err
		}
		return &CallOutput{Body: fhttp.NewResource(resources.NewVoiceCall(started, c.BaseURL(ctx)))}, nil
	}
}
