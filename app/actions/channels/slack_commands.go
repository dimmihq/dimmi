/*
|--------------------------------------------------------------------------
| Slack Slash Commands
|--------------------------------------------------------------------------
|
| A slash command is answered while Slack waits, unlike every other
| delivery: the person who typed it is looking at the box, the answer
| is only for them, and a modal it opens must open within three
| seconds. So a command is checked like any delivery, routed to the
| connection or installation of its team, and handed straight to the
| feature that claims it. A quick answer goes back in the response; a
| feature with slower work acknowledges at once and posts the answer
| to the command's response address later, within its own deadline.
|
| Down a socket nothing may hold up the loop, so a command is
| acknowledged at once and answered off it, through the response
| address.
|
| A command from a team nobody connected, or a workspace that is
| suspended, is told so. A failure is logged and the person is asked to
| try again, rather than shown Slack's own error.
|
*/

package channels

import (
	"context"
	"net/url"
	"time"

	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/log"
	"github.com/dimmihq/dimmi/framework/tenancy"

	slackdriver "github.com/dimmihq/dimmi/app/drivers/channel/slack"
	"github.com/dimmihq/dimmi/app/models"
)

/*
SlackCommand is one slash command on a connection, with the workspace
and installation as on an event, Connection likewise without an id for
an installation made without channels.
*/
type SlackCommand struct {
	Connection     models.ChannelConnection
	WorkspaceID    ids.UUID
	InstallationID *ids.UUID
	Command        slackdriver.Command
}

/*
Connected reports whether the command came on a channel connection.
*/
func (c SlackCommand) Connected() bool {
	return c.Connection.ID != ids.Nil()
}

/*
CommandHandler answers a command, reporting whether it did.
*/
type CommandHandler func(ctx context.Context, c SlackCommand) (slackdriver.Reply, bool, error)

/*
The answers a command gets when no feature can give one.
*/
const (
	commandUnconnected = "dimmi isn't connected to this Slack workspace yet. Ask an admin to add it from dimmi."
	commandSuspended   = "This dimmi workspace is suspended, so its commands are off for now."
	commandFailed      = "Something went wrong running that command. Try again in a moment."
	commandUnknown     = "dimmi doesn't know that command."
)

/*
CommandDeadline bounds the work of answering a command later.
*/
const CommandDeadline = 20 * time.Second

/*
RespondLater runs the work off the request, within CommandDeadline,
and posts its answer to the command's response address. A failure is
logged and the person asked to try again.
*/
func (s *Slack) RespondLater(
	ctx context.Context, cmd slackdriver.Command, work func(ctx context.Context) (slackdriver.Reply, error),
) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), CommandDeadline)

	go func() {
		defer cancel()

		reply, err := work(ctx)
		if err != nil {
			reply = s.commandFailed(ctx, cmd, err)
		}

		s.respond(ctx, cmd, reply)
	}()
}

/*
RunLater runs work off the request within CommandDeadline, logging a
failure, for answers that do not go through the response address.
*/
func (s *Slack) RunLater(ctx context.Context, cmd slackdriver.Command, work func(ctx context.Context) error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), CommandDeadline)

	go func() {
		defer cancel()

		if err := work(ctx); err != nil {
			s.commandFailed(ctx, cmd, err)
		}
	}()
}

/*
answerLater answers a command off the socket's loop, through its
response address.
*/
func (s *Slack) answerLater(ctx context.Context, own *routed, cmd slackdriver.Command) {
	s.RespondLater(ctx, cmd, func(ctx context.Context) (slackdriver.Reply, error) {
		return s.answerCommand(ctx, own, cmd), nil
	})
}

/*
respond posts the reply to the command's response address, logging a
failure.
*/
func (s *Slack) respond(ctx context.Context, cmd slackdriver.Command, reply slackdriver.Reply) {
	err := slackdriver.Respond(ctx, s.Driver.HTTP, cmd.ResponseURL, reply)
	if err != nil && s.Log != nil {
		s.Log.WarnContext(ctx, "slack command answer failed", log.String("command", cmd.Command), log.Err(err))
	}
}

/*
OnCommand claims the slash command, such as /dimmi.
*/
func (r *Router) OnCommand(command string, h CommandHandler) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.commands[command] = append(r.commands[command], h)
}

/*
DispatchCommand hands the command to the first handler that answers
it.
*/
func (r *Router) DispatchCommand(ctx context.Context, c SlackCommand) (slackdriver.Reply, bool, error) {
	r.mu.RLock()
	handlers := append([]CommandHandler(nil), r.commands[c.Command.Command]...)
	r.mu.RUnlock()

	for _, h := range handlers {
		reply, handled, err := h(ctx, c)
		if err != nil || handled {
			return reply, handled, err
		}
	}

	return slackdriver.Reply{}, false, nil
}

/*
receiveCommand answers a command posted to a webhook address.
*/
func (s *Slack) receiveCommand(ctx context.Context, own *routed, body []byte) (Answer, error) {
	cmd, ok := readCommand(body)
	if !ok {
		return Answer{Outcome: Unreadable}, nil
	}

	return Answer{Outcome: Accepted, Reply: s.answerCommand(ctx, own, cmd).JSON()}, nil
}

/*
readCommand reads a command's form, reporting false for one that is
not a command.
*/
func readCommand(body []byte) (slackdriver.Command, bool) {
	form, err := url.ParseQuery(string(body))
	cmd := slackdriver.ParseCommandForm(form)

	return cmd, err == nil && cmd.Command != "" && cmd.UserID != ""
}

/*
answerCommand routes the command to its connection and returns the
answer the person who typed it sees.
*/
func (s *Slack) answerCommand(ctx context.Context, own *routed, cmd slackdriver.Command) slackdriver.Reply {
	targets, err := s.targets(ctx, own, cmd.APIAppID, []string{cmd.TeamID})
	if err != nil {
		return s.commandFailed(ctx, cmd, err)
	}

	if len(targets) == 0 {
		return slackdriver.Reply{Text: commandUnconnected}
	}

	r := targets[0]
	if r.suspended {
		return slackdriver.Reply{Text: commandSuspended}
	}

	ctx = tenancy.With(ctx, r.workspaceID.String())

	conn, live, err := s.ownerConnection(ctx, models.ChannelInboundEvent{
		WorkspaceID: r.workspaceID, ChannelConnectionID: connectionOf(r), IntegrationInstallationID: r.installationID,
	})
	if err != nil {
		return s.commandFailed(ctx, cmd, err)
	}

	if !live {
		return slackdriver.Reply{Text: commandUnconnected}
	}

	reply, handled, err := s.Router.DispatchCommand(ctx, SlackCommand{
		Connection: conn, WorkspaceID: conn.WorkspaceID, InstallationID: conn.IntegrationInstallationID, Command: cmd,
	})
	if err != nil {
		return s.commandFailed(ctx, cmd, err)
	}

	if !handled {
		return slackdriver.Reply{Text: commandUnknown}
	}

	return reply
}

/*
commandFailed logs why a command failed and asks to try again.
*/
func (s *Slack) commandFailed(ctx context.Context, cmd slackdriver.Command, err error) slackdriver.Reply {
	if s.Log != nil {
		s.Log.ErrorContext(ctx, "slack command failed", log.String("command", cmd.Command),
			log.String("team_id", cmd.TeamID), log.Err(err))
	}

	return slackdriver.Reply{Text: commandFailed}
}
