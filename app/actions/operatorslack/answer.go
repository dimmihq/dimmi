/*
|--------------------------------------------------------------------------
| Answering In The Thread
|--------------------------------------------------------------------------
|
| The thread shows a placeholder at once, then Operator's answer in its
| place, with a quiet line naming what it looked at. When Operator can
| not answer, because it is off, has no model or the budget is spent,
| the placeholder says why instead. A follow-up in the same Slack thread
| continues the same Operator thread, which stays private to the
| teammate who started it. Every answer says it was written by AI and
| may be wrong, as Slack asks of AI apps. In a direct message, where the
| agent container lives, the thread shows Operator working while it does.
|
| Anywhere others read, a room or Operator's channel, the answer is for
| the asker alone: the thread says only that they were answered
| privately, the answer shows to them alone, and the changes Operator
| proposes come to their direct messages, since what Operator sees as
| them is not for everyone in the channel.
|
*/

package operatorslack

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/fault"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/operatorchat"
	"github.com/dimmihq/dimmi/app/actions/slackteam"
	"github.com/dimmihq/dimmi/app/ai/operator"
	slackdriver "github.com/dimmihq/dimmi/app/drivers/channel/slack"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
answer asks Operator as the teammate and answers in the Slack thread:
in the open in a direct message, to the asker alone anywhere else.
*/
func (o *Operator) answer(ctx context.Context, in Asked, who slackteam.Teammate) error {
	api, err := o.Bot(ctx, in.Connection)
	if err != nil {
		return err
	}

	if in.Event.ChannelType != "im" {
		return o.answerPrivately(ctx, api, in, who)
	}

	channel, root := in.Event.ChannelID(), rootOf(in.Event)

	_ = api.SetSession(ctx, channel, root, slackdriver.SessionProcessing)
	defer func() { _ = api.SetSession(ctx, channel, root, slackdriver.SessionActive) }()

	ts, err := api.PostReply(ctx, channel, root, placeholder)
	if err != nil {
		return fmt.Errorf("post operator placeholder: %w", err)
	}

	reply, err := o.ask(ctx, in, who)
	if err != nil {
		return api.UpdateCard(ctx, channel, ts, slackdriver.Card{Text: failure(err), Lines: []string{failure(err)}})
	}

	if err := api.UpdateCard(ctx, channel, ts, answerCard(reply.Message)); err != nil {
		return fmt.Errorf("post operator answer: %w", err)
	}

	return delivery{api: api, channel: channel, root: root, who: who}.changesets(ctx, reply)
}

/*
answerPrivately answers where others read: the thread says once that
the asker was answered privately, the answer shows to them alone and
the changes Operator proposes go to their direct messages.
*/
func (o *Operator) answerPrivately(ctx context.Context, api *slackdriver.API, in Asked,
	who slackteam.Teammate,
) error {
	channel, root, user := in.Event.ChannelID(), rootOf(in.Event), in.Event.User
	asker := slackdriver.Notice{Channel: channel, User: user, ThreadTS: root}

	ongoing, err := o.hasThread(ctx, in)
	if err != nil {
		return err
	}

	if !ongoing {
		said := "Answered privately for <@" + user + ">."
		if _, err := api.PostCard(ctx, channel, root, slackdriver.Card{Text: said, Lines: []string{said}}); err != nil {
			return fmt.Errorf("post operator notice: %w", err)
		}
	}

	reply, err := o.ask(ctx, in, who)
	if err != nil {
		return api.EphemeralCard(ctx, asker, slackdriver.Card{Text: failure(err), Lines: []string{failure(err)}})
	}

	if err := api.EphemeralCard(ctx, asker, answerCard(reply.Message)); err != nil {
		return fmt.Errorf("post operator answer: %w", err)
	}

	if !hasPending(reply) {
		return nil
	}

	dm, err := api.OpenDirect(ctx, user)
	if err != nil {
		return fmt.Errorf("open direct message: %w", err)
	}

	return delivery{api: api, channel: dm, who: who}.changesets(ctx, reply)
}

/*
hasPending reports whether the answer proposes changes still to decide.
*/
func hasPending(reply operator.Answer) bool {
	for _, c := range reply.Changesets {
		if c.Status == "pending" {
			return true
		}
	}

	return false
}

/*
delivery is where the changes Operator proposed to the teammate go: the
channel, and the thread in it when one is named.
*/
type delivery struct {
	api     *slackdriver.API
	channel string
	root    string
	who     slackteam.Teammate
}

/*
changesets posts a card for each change the answer proposes.
*/
func (d delivery) changesets(ctx context.Context, reply operator.Answer) error {
	for _, c := range reply.Changesets {
		if c.Status != "pending" {
			continue
		}

		if _, err := d.api.PostCard(ctx, d.channel, d.root, ChangesetCard(c, d.who.Name)); err != nil {
			return fmt.Errorf("post operator changeset: %w", err)
		}
	}

	return nil
}

/*
ask finds or starts the Operator thread of the Slack thread and asks on
it.
*/
func (o *Operator) ask(ctx context.Context, in Asked, who slackteam.Teammate) (operator.Answer, error) {
	thread, err := o.thread(ctx, in, who)
	if err != nil {
		return operator.Answer{}, err
	}

	return o.Threads.Ask(ctx, operatorchat.AskInput{Membership: who.Membership, ThreadID: thread, Body: question(in)})
}

/*
thread returns the Operator thread of the Slack thread, starting one
about the conversation the message links to, or the whole workspace.
*/
func (o *Operator) thread(ctx context.Context, in Asked, who slackteam.Teammate) (ids.UUID, error) {
	channel, root := in.Event.ChannelID(), rootOf(in.Event)

	var found models.OperatorSlackThread

	err := o.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error
		connection, installation := ownerOf(in)
		found, err = models.New(tx).FindOperatorSlackThread(ctx, models.FindOperatorSlackThreadParams{
			WorkspaceID: in.Connection.WorkspaceID, ChannelConnectionID: connection,
			IntegrationInstallationID: installation, SlackChannel: channel, ThreadTs: root,
		})

		return err
	})
	if err == nil {
		return found.OperatorThreadID, nil
	}

	if !errors.Is(err, database.ErrNotFound) {
		return ids.UUID{}, fmt.Errorf("find operator slack thread: %w", err)
	}

	started, err := o.Threads.Open(ctx, who.Membership, o.mentioned(in.Event.Text), true)
	if err != nil {
		return ids.UUID{}, err
	}

	return started.Thread.ID, o.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		connection, installation := ownerOf(in)
		_, err := models.New(tx).CreateOperatorSlackThread(ctx, models.CreateOperatorSlackThreadParams{
			WorkspaceID: in.Connection.WorkspaceID, OperatorThreadID: started.Thread.ID,
			ChannelConnectionID: connection, IntegrationInstallationID: installation, SlackChannel: channel,
			ThreadTs: root, Now: o.Clock.Now(),
		})

		return err
	})
}

/*
ownerOf is what a Slack thread of the message belongs to: its channel
connection, or its installation when it came without one.
*/
func ownerOf(in Asked) (*ids.UUID, *ids.UUID) {
	if in.connected() {
		return &in.Connection.ID, nil
	}

	return nil, in.Connection.IntegrationInstallationID
}

/*
hasThread reports whether the Slack thread of the message is already a
talk with Operator.
*/
func (o *Operator) hasThread(ctx context.Context, in Asked) (bool, error) {
	err := o.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		connection, installation := ownerOf(in)
		_, err := models.New(tx).FindOperatorSlackThread(ctx, models.FindOperatorSlackThreadParams{
			WorkspaceID: in.Connection.WorkspaceID, ChannelConnectionID: connection,
			IntegrationInstallationID: installation, SlackChannel: in.Event.ChannelID(), ThreadTs: rootOf(in.Event),
		})

		return err
	})
	if errors.Is(err, database.ErrNotFound) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("find operator slack thread: %w", err)
	}

	return true, nil
}

/*
failure explains why Operator could not answer.
*/
func failure(err error) string {
	if errors.Is(err, exceptions.ErrNotFound) {
		return "This thread belongs to another teammate's talk with Operator. Start a new thread to ask your own."
	}

	if f, ok := errors.AsType[*fault.Error](err); ok {
		return f.Message()
	}

	return "Operator could not answer just now. Try again in a moment."
}

/*
Disclaimer is the line under every answer: Slack asks AI apps to say
their answers are generated and may be wrong.
*/
const Disclaimer = "AI-generated by Operator. It can be wrong, so check what matters."

/*
answerCard is Operator's answer as a card, with the disclaimer and what
it looked at.
*/
func answerCard(m models.OperatorMessage) slackdriver.Card {
	card := slackdriver.Card{Text: slackdriver.Truncate(m.Body, 3000), Markdown: slackdriver.ToSlack(m.Body)}

	var steps []operator.Step
	_ = json.Unmarshal(m.Steps, &steps)

	var looked []string

	for _, s := range steps {
		if s.Summary != "" {
			looked = append(looked, slackdriver.Escape(s.Summary))
		}
	}

	card.Context = Disclaimer
	if len(looked) > 0 {
		card.Context += " Looked at: " + strings.Join(looked, " · ")
	}

	return card
}
