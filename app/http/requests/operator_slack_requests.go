/*
|--------------------------------------------------------------------------
| Operator Slack Requests
|--------------------------------------------------------------------------
|
| What the API accepts for Operator in Slack: the channel where it
| answers anyone on the team.
|
*/

package requests

/*
UpdateOperatorSlackChannelRequest is the input of PUT
/operator/slack-channel: the Slack installation and the public channel
on it where Operator answers anyone on the team.
*/
type UpdateOperatorSlackChannelRequest struct {
	Body struct {
		IntegrationID string `json:"integration_id" validate:"required,max=64"`
		ChannelID     string `json:"channel_id"     validate:"required,max=100" doc:"Slack's own id of a public channel, such as C0123ABCDEF. Find it with GET /integrations/{integration}/slack-channels."` //nolint:lll // one description
	}
}
