/*
|--------------------------------------------------------------------------
| Operator Slack Channel Controller
|--------------------------------------------------------------------------
|
| The Slack channel where Operator answers anyone on the team: reading
| it, picking it, which also has the app join it, and clearing it. The
| action decides who may change it; this maps ids and shapes.
|
*/

package v1

import (
	"context"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/operatorslack"
	"github.com/dimmihq/dimmi/app/http/requests"
	"github.com/dimmihq/dimmi/app/http/resources"
	"github.com/dimmihq/dimmi/app/models"
)

/*
OperatorSlackChannelOutput is the workspace's Operator channel.
*/
type OperatorSlackChannelOutput struct {
	Body fhttp.Resource[resources.OperatorSlackChannel]
}

/*
OperatorSlackChannelController serves Operator's Slack channel.
*/
type OperatorSlackChannelController struct {
	Channels *operatorslack.Channels
	IDs      *ids.Registry
}

/*
Show returns Operator's channel, every field null without one.
*/
func (c *OperatorSlackChannelController) Show(ctx context.Context, _ *requests.NoInput,
) (*OperatorSlackChannelOutput, error) {
	row, found, err := c.Channels.Show(ctx, membership(ctx))
	if err != nil {
		return nil, err
	}

	var shown *models.OperatorSlackChannel
	if found {
		shown = &row
	}

	return &OperatorSlackChannelOutput{Body: fhttp.NewResource(resources.NewOperatorSlackChannel(shown))}, nil
}

/*
Update makes the channel Operator's.
*/
func (c *OperatorSlackChannelController) Update(ctx context.Context, in *requests.UpdateOperatorSlackChannelRequest,
) (*OperatorSlackChannelOutput, error) {
	installation, err := integrationID(c.IDs, in.Body.IntegrationID)
	if err != nil {
		return nil, err
	}

	row, err := c.Channels.Save(ctx, membership(ctx), operatorslack.ChannelInput{
		InstallationID: installation, ChannelID: in.Body.ChannelID,
	})
	if err != nil {
		return nil, err
	}

	return &OperatorSlackChannelOutput{Body: fhttp.NewResource(resources.NewOperatorSlackChannel(&row))}, nil
}

/*
Destroy stops Operator answering in its channel.
*/
func (c *OperatorSlackChannelController) Destroy(ctx context.Context, _ *requests.NoInput) (*struct{}, error) {
	return &struct{}{}, c.Channels.Clear(ctx, membership(ctx))
}
