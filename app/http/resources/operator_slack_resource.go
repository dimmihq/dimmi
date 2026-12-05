/*
|--------------------------------------------------------------------------
| Operator Slack Resources
|--------------------------------------------------------------------------
|
| The Slack channel where Operator answers anyone on the team, as the
| API reads it.
|
*/

package resources

import (
	"github.com/dimmihq/dimmi/app/models"
)

/*
OperatorSlackChannel is the Slack channel where Operator answers anyone
on the team, every field null when there is none.
*/
type OperatorSlackChannel struct {
	Object        string  `json:"object"`
	IntegrationID *string `json:"integration_id"`
	ChannelID     *string `json:"channel_id"`
	ChannelName   *string `json:"channel_name"`
}

/*
NewOperatorSlackChannel shapes the channel, nil for none.
*/
func NewOperatorSlackChannel(row *models.OperatorSlackChannel) OperatorSlackChannel {
	out := OperatorSlackChannel{Object: "operator_slack_channel"}
	if row == nil {
		return out
	}

	integration := models.PublicID(models.PrefixIntegrationInstallation, row.IntegrationInstallationID)
	out.IntegrationID, out.ChannelID, out.ChannelName = &integration, &row.SlackChannel, &row.SlackChannelName

	return out
}
