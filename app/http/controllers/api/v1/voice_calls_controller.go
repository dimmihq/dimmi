/*
|--------------------------------------------------------------------------
| Voice Calls Controller
|--------------------------------------------------------------------------
|
| A teammate sees who waits for one, and answers or declines a call.
|
*/

package v1

import (
	"context"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/http/pagination"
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
WaitingCallsOutput is the callers waiting for a teammate.
*/
type WaitingCallsOutput struct {
	Body fhttp.Collection[resources.WaitingCall]
}

/*
VoiceCallsController lists, answers and declines calls. Base is this install's
address.
*/
type VoiceCallsController struct {
	Calls *voicecalls.Calls
	IDs   *ids.Registry
	Base  string
}

/*
Waiting returns the callers waiting for a teammate.
*/
func (c *VoiceCallsController) Waiting(ctx context.Context, _ *struct{}) (*WaitingCallsOutput, error) {
	calls, err := c.Calls.Waiting(ctx, membership(ctx))
	if err != nil {
		return nil, err
	}
	out := make([]resources.WaitingCall, len(calls))
	for i, call := range calls {
		out[i] = resources.NewWaitingCall(call)
	}
	return &WaitingCallsOutput{Body: fhttp.NewCollection(pagination.Page[resources.WaitingCall]{
		Items: out, Limit: len(out),
	})}, nil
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
