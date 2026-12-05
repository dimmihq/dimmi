/*
|--------------------------------------------------------------------------
| The Workflow Builder Step
|--------------------------------------------------------------------------
|
| A workspace's own Slack app may offer a Workflow Builder step that
| opens a dimmi conversation, such as from a form a customer fills in.
| The step names a channel dimmi watches, the customer and what they
| need. The app posts the request in the channel, so the conversation
| has a thread there like any other, and opens the conversation on it
| for the customer, known by their Slack user as when they write
| themselves. The step's run completes with the conversation's address,
| or with an error a person can act on. The shared app never offers the
| step: Slack refuses workflow steps in apps other workspaces install.
|
*/

package channels

import (
	"context"
	"strings"

	"github.com/dimmihq/dimmi/framework/log"

	slackdriver "github.com/dimmihq/dimmi/app/drivers/channel/slack"
	"github.com/dimmihq/dimmi/app/enums"
)

/*
What a person reads in Slack when the step cannot open a conversation.
*/
const (
	stepNoMessage   = "Add a message for the conversation."
	stepNotWatched  = "dimmi does not watch that channel. Invite the dimmi app to it, or pick a channel it watches."
	stepNotCustomer = "That person is on your team in this channel, so dimmi cannot open a conversation for them."
	stepFailed      = "dimmi could not open the conversation. Try again in a moment."
)

/*
onFunctionExecuted runs the step that opens a conversation, on a
workspace's own app, and completes the step's run.
*/
func (s *Slack) onFunctionExecuted(ctx context.Context, ev SlackEvent) (bool, error) {
	step := ev.Event
	if step.Function.CallbackID != slackdriver.FunctionCreateConversation || step.ExecutionID == "" ||
		FactsOf(ev.Connection).Mode != ModeCustom {
		return false, nil
	}

	run := s.Driver.API(step.RunToken)

	link, refusal, err := s.stepConversation(ctx, ev)
	if err != nil {
		s.Log.ErrorContext(ctx, "slack workflow step failed", log.String("connection", ev.Connection.ID.String()),
			log.Err(err))

		refusal = stepFailed
	}

	if refusal != "" {
		return true, run.FailFunction(ctx, step.ExecutionID, refusal)
	}

	return true, run.CompleteFunction(ctx, step.ExecutionID, map[string]string{slackdriver.FunctionOutputURL: link})
}

/*
stepConversation opens the conversation the step asks for and returns
its address, or what stops it for a person to read.
*/
func (s *Slack) stepConversation(ctx context.Context, ev SlackEvent) (string, string, error) {
	step := ev.Event
	channel, user := step.Input(slackdriver.FunctionInputChannel), step.Input(slackdriver.FunctionInputUser)
	title := strings.TrimSpace(step.Input(slackdriver.FunctionInputTitle))
	text := strings.TrimSpace(step.Input(slackdriver.FunctionInputMessage))

	if text == "" {
		return "", stepNoMessage, nil
	}

	room, ok, err := s.watchedRoom(ctx, ev.Connection, channel)
	if err != nil || !ok || room.Mode == string(enums.RoomModeInternal) {
		return "", stepNotWatched, err
	}

	a, err := s.classify(ctx, ev.Connection, &room, user)
	if err != nil || a.kind != authorContact {
		return "", stepNotCustomer, err
	}

	api, err := s.api(ctx, ev.Connection)
	if err != nil {
		return "", "", err
	}

	ts, err := api.PostIntake(ctx, channel, intakeText(title, text, user))
	if err != nil {
		return "", "", err
	}

	posted := slackdriver.Event{Type: "message", User: user, Text: text, TS: ts, ChannelRaw: quotedChannel(channel)}

	result, ok, err := s.ingest(ctx, ingestion{
		conn: ev.Connection, room: &room, ev: posted, author: a, trigger: enums.RoomTriggerWorkflow,
		subject: title, threadKey: slackdriver.RoomThreadKey(room.ID, ts),
	})
	if err != nil || !ok {
		return "", stepFailed, err
	}

	return s.conversationLink(result.ConversationID), "", nil
}

/*
intakeText is what the app posts in the channel for the step: the
title, the message and who it is for.
*/
func intakeText(title, text, user string) string {
	lines := []string{}
	if title != "" {
		lines = append(lines, "*"+title+"*")
	}

	return strings.Join(append(lines, text, "_Opened in dimmi for <@"+user+">_"), "\n")
}
