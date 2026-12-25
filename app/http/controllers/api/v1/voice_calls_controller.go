/*
|--------------------------------------------------------------------------
| Voice Calls Controller
|--------------------------------------------------------------------------
|
| A teammate answers or declines a visitor's call that rings for them.
|
*/

package v1

import (
	"context"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/ai/voicecalls"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/http/requests"
	"github.com/dimmihq/dimmi/app/http/resources"
	"github.com/dimmihq/dimmi/app/models"
)

/*
VoiceCallOutput is a call to join.
*/
type VoiceCallOutput struct {
	Body fhttp.Resource[resources.VoiceCall]
}

/*
VoiceCallsController answers and declines calls. Base is this install's
address.
*/
type VoiceCallsController struct {
	Calls *voicecalls.Calls
	IDs   *ids.Registry
	Base  string
}

/*
Answer gives the call to the caller.
*/
func (c *VoiceCallsController) Answer(ctx context.Context, in *requests.VoiceCallRequest) (*VoiceCallOutput, error) {
	id, err := c.IDs.Decode(string(models.PrefixVoiceCall), in.Call)
	if err != nil {
		return nil, exceptions.ErrNotFound
	}
	started, err := c.Calls.Answer(ctx, membership(ctx), id)
	if err != nil {
		return nil, err
	}
	return &VoiceCallOutput{Body: fhttp.NewResource(resources.NewVoiceCall(started, c.Base))}, nil
}

/*
Decline stops the call ringing for the caller.
*/
func (c *VoiceCallsController) Decline(ctx context.Context, in *requests.VoiceCallRequest) (*EmptyOutput, error) {
	id, err := c.IDs.Decode(string(models.PrefixVoiceCall), in.Call)
	if err != nil {
		return nil, exceptions.ErrNotFound
	}
	return &EmptyOutput{}, c.Calls.Decline(ctx, membership(ctx), id)
}
