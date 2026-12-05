/*
|--------------------------------------------------------------------------
| Operator In The Agent Container
|--------------------------------------------------------------------------
|
| On paid Slack plans a teammate can open the app in Slack's agent
| container, beside whatever they are reading. When they start a thread
| there, or move to another place while it is open, Operator offers a
| few questions a support teammate asks most, one click each. What they
| send arrives as a direct message and is answered as one, so the
| container needs nothing else; on free plans the same questions work
| in the app's messages tab.
|
*/

package operatorslack

import (
	"context"
	"fmt"

	"github.com/dimmihq/dimmi/framework/tenancy"

	slackdriver "github.com/dimmihq/dimmi/app/drivers/channel/slack"
)

/*
OnThreadStarted offers the suggested questions in a thread a teammate
started in the agent container.
*/
func (o *Operator) OnThreadStarted(ctx context.Context, in Asked) (bool, error) {
	thread := in.Event.AssistantThread
	if thread == nil || thread.ChannelID == "" {
		return false, nil
	}

	return true, o.suggest(ctx, in, thread.ChannelID, thread.ThreadTS)
}

/*
OnContextChanged offers the suggested questions again when the teammate
moves to another place while the agent container is open.
*/
func (o *Operator) OnContextChanged(ctx context.Context, in Asked) (bool, error) {
	channel := in.Event.ChannelID()
	if channel == "" {
		return false, nil
	}

	return true, o.suggest(ctx, in, channel, in.Event.ThreadTS)
}

/*
suggest sets the suggested questions in the channel, in the thread when
one is named.
*/
func (o *Operator) suggest(ctx context.Context, in Asked, channel, thread string) error {
	ctx = tenancy.With(ctx, in.Connection.WorkspaceID.String())

	api, err := o.Bot(ctx, in.Connection)
	if err != nil {
		return err
	}

	if err := api.SuggestPrompts(ctx, channel, thread, slackdriver.AgentPrompts()); err != nil {
		return fmt.Errorf("suggest operator prompts: %w", err)
	}

	return nil
}
