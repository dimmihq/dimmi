/*
|--------------------------------------------------------------------------
| Slack Workflow Steps
|--------------------------------------------------------------------------
|
| A workspace's own Slack app may offer a step for Slack's Workflow
| Builder that opens a dimmi conversation. Slack runs the step by
| sending the app a function_executed event with the step's inputs and a
| token for that one run, and the app answers by completing the run,
| with outputs or with an error a person reads in Slack. Slack refuses
| workflow steps in apps distributed to other workspaces, so only an app
| a workspace creates from its own manifest has one, never the shared
| app.
|
*/

package slack

import (
	"context"

	"github.com/slack-go/slack"
)

/*
The workflow step's callback id, its inputs and its output.
*/
const (
	FunctionCreateConversation = "create_dimmi_conversation"
	FunctionInputChannel       = "channel_id"
	FunctionInputUser          = "user"
	FunctionInputTitle         = "title"
	FunctionInputMessage       = "message"
	FunctionOutputURL          = "conversation_url"
	functionExecutedEvent      = "function_executed"
)

/*
Function is the step a function_executed event runs.
*/
type Function struct {
	ID         string `json:"id"`
	CallbackID string `json:"callback_id"`
}

/*
workflowFunctions are the steps a manifest offers, as Slack reads them.
*/
func workflowFunctions() map[string]any {
	return map[string]any{
		FunctionCreateConversation: map[string]any{
			"title":       "Create dimmi conversation",
			"description": "Open a support conversation in dimmi for a customer",
			"input_parameters": map[string]any{
				"properties": map[string]any{
					FunctionInputChannel: map[string]any{
						"type": "slack#/types/channel_id", "title": "Channel",
						"description": "A channel dimmi watches, where the conversation's thread starts",
					},
					FunctionInputUser: map[string]any{
						"type": "slack#/types/user_id", "title": "Customer",
						"description": "The person the conversation is with",
					},
					FunctionInputTitle: map[string]any{
						"type": "string", "title": "Title", "description": "The conversation's subject",
					},
					FunctionInputMessage: map[string]any{
						"type": "string", "title": "Message", "description": "What the customer needs",
					},
				},
				"required": []string{FunctionInputChannel, FunctionInputUser, FunctionInputMessage},
			},
			"output_parameters": map[string]any{
				"properties": map[string]any{
					FunctionOutputURL: map[string]any{
						"type": "string", "title": "Conversation link",
						"description": "The conversation's address in dimmi",
					},
				},
				"required": []string{FunctionOutputURL},
			},
		},
	}
}

/*
PostIntake posts Slack-formatted text as the bot, without link
previews, and returns its timestamp.
*/
func (a *API) PostIntake(ctx context.Context, channel, mrkdwn string) (string, error) {
	return a.postMessage(ctx, channel, slack.MsgOptionText(Truncate(mrkdwn, MaxBodyChars), false),
		slack.MsgOptionDisableLinkUnfurl())
}

/*
CompleteFunction completes a step's run with its outputs.
*/
func (a *API) CompleteFunction(ctx context.Context, executionID string, outputs map[string]string) error {
	err := a.client.FunctionCompleteSuccessContext(ctx, executionID,
		slack.FunctionCompleteSuccessRequestOptionOutput(outputs))

	return MapError("functions.completeSuccess", err)
}

/*
FailFunction completes a step's run with an error a person reads in
Slack.
*/
func (a *API) FailFunction(ctx context.Context, executionID, message string) error {
	return MapError("functions.completeError", a.client.FunctionCompleteErrorContext(ctx, executionID, message))
}
