/*
|--------------------------------------------------------------------------
| Operator Reports
|--------------------------------------------------------------------------
|
| A teammate can report an answer of Operator's that is offensive, wrong
| or otherwise should not have been written. The answer, the reason and
| the teammate's words go by mail to whoever answers for the install: on
| dimmi cloud that is dimmi, on a self-hosted server the address its
| operator set, or the workspace's owners when none is. A self-hosted
| server's reports never reach dimmi.
|
*/

package operatorchat

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/mail"
	"github.com/dimmihq/dimmi/framework/ratelimit"

	"github.com/dimmihq/dimmi/app/actions/conversations"
	"github.com/dimmihq/dimmi/app/ai/operator"
	"github.com/dimmihq/dimmi/app/auth"
	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/exceptions"
	appmail "github.com/dimmihq/dimmi/app/mail"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/config"
)

/*
cloudReports is where dimmi reads the reports of dimmi cloud.
*/
const cloudReports = "support@trydimmi.com"

/*
reportedPerHour is how many answers a teammate reports an hour.
*/
const reportedPerHour = 30

/*
ReportInput is one report: an answer on one of the teammate's threads,
why, and what they wrote about it.
*/
type ReportInput struct {
	Membership authz.Membership
	ThreadID   ids.UUID
	MessageID  ids.UUID
	Reason     string
	Details    string
}

/*
Reports sends teammates' reports of Operator's answers.

Rules:
  - Reporting needs conversations:read and a thread the teammate may
    read; only an answer can be reported, not a question.
  - The report carries the answer and any reply it drafted, never the
    rest of the thread or the conversation.
  - A teammate reports at most 30 answers an hour.

Errors: [exceptions.ErrForbidden], [exceptions.ErrNotFound],
[exceptions.ErrTooManyAttempts], or a wrapped database error.
*/
type Reports struct {
	DB      *database.DB
	Clock   clock.Clock
	Mail    *mail.Manager
	Limiter *ratelimit.Limiter
	Edition config.Edition

	// To is the address the install's operator reads reports at.
	To string
}

/*
Handle queues the report's mail.
*/
func (a *Reports) Handle(ctx context.Context, in ReportInput) error {
	m := in.Membership
	if err := conversations.CanRead(m); err != nil {
		return err
	}
	err := auth.Throttle(ctx, a.Limiter, auth.Rate{
		Key: "operator-reports:" + m.Member.ID.String(), Limit: reportedPerHour, Window: time.Hour,
	})
	if err != nil {
		return err
	}
	return a.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)
		answer, err := reported(ctx, q, in)
		if err != nil {
			return err
		}
		reporter, err := q.FindUser(ctx, m.Member.UserID)
		if err != nil {
			return fmt.Errorf("find reporter: %w", err)
		}
		to, err := a.readers(ctx, q, m)
		if err != nil {
			return err
		}
		for _, reader := range to {
			err := reader.QueueTx(ctx, tx, appmail.OperatorReportMail{
				Workspace: m.Workspace.Name, Reporter: reporter.Name, ReporterEmail: reporter.Email,
				Reason: in.Reason, Details: strings.TrimSpace(in.Details), Answer: answer,
				MessageID: models.PublicID(models.PrefixOperatorMessage, in.MessageID),
			})
			if err != nil {
				return fmt.Errorf("queue operator report: %w", err)
			}
		}
		return nil
	})
}

/*
reported is the text of the answer, a paragraph at a time: what
Operator said, then the replies it drafted.
*/
func reported(ctx context.Context, q *models.Queries, in ReportInput) ([]string, error) {
	thread, err := find(ctx, q, in.Membership, in.ThreadID)
	if err != nil {
		return nil, err
	}
	t, err := load(ctx, q, in.Membership, thread)
	if err != nil {
		return nil, err
	}
	at := slices.IndexFunc(t.Messages, func(m models.OperatorMessage) bool {
		switch m.Role {
		case "assistant":
			return m.ID == in.MessageID
		default:
			return false
		}
	})
	if at < 0 {
		return nil, exceptions.ErrNotFound
	}
	var steps []operator.Step
	if err := json.Unmarshal(t.Messages[at].Steps, &steps); err != nil {
		return nil, fmt.Errorf("read steps of reported answer: %w", err)
	}
	texts := []string{t.Messages[at].Body}
	for _, step := range steps {
		texts = append(texts, step.Draft)
	}
	var out []string
	for line := range strings.SplitSeq(strings.Join(texts, "\n"), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}
	return out, nil
}

/*
readers are the people a report goes to.
*/
func (a *Reports) readers(ctx context.Context, q *models.Queries, m authz.Membership) ([]*mail.PendingMail, error) {
	to := a.To
	if to == "" && a.Edition == config.EditionCloud {
		to = cloudReports
	}
	if to != "" {
		return []*mail.PendingMail{a.Mail.To(mail.Address{Email: to})}, nil
	}
	owners, err := q.ListActiveOwners(ctx, m.Workspace.ID)
	if err != nil {
		return nil, fmt.Errorf("list owners to tell: %w", err)
	}
	out := make([]*mail.PendingMail, 0, len(owners))
	for _, owner := range owners {
		out = append(out, appmail.ToUser(a.Mail, owner.User))
	}
	return out, nil
}
