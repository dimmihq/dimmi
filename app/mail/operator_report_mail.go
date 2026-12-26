/*
|--------------------------------------------------------------------------
| Operator Report Mail
|--------------------------------------------------------------------------
|
| A teammate reported an answer of Operator's. The mail holds the answer,
| why they reported it and what they wrote, and a reply to it reaches
| them.
|
*/

package mail

import (
	"context"

	"github.com/dimmihq/dimmi/framework/i18n"
	"github.com/dimmihq/dimmi/framework/mail"

	"github.com/dimmihq/dimmi/resources/views/mail/accounts"
)

/*
OperatorReportMail is one report from Reporter in Workspace: the Reason
(offensive, wrong, private or other), their Details and the Answer, a
paragraph at a time.
*/
type OperatorReportMail struct {
	Workspace     string   `json:"workspace"`
	Reporter      string   `json:"reporter"`
	ReporterEmail string   `json:"reporter_email"`
	Reason        string   `json:"reason"`
	Details       string   `json:"details"`
	Answer        []string `json:"answer"`
	MessageID     string   `json:"message_id"`
}

/*
Envelope sends replies to whoever reported.
*/
func (m OperatorReportMail) Envelope() mail.Envelope {
	return mail.Envelope{ReplyTo: mail.Address{Name: m.Reporter, Email: m.ReporterEmail}}
}

/*
Content renders the mail, its subject naming the workspace.
*/
func (m OperatorReportMail) Content(ctx context.Context) (mail.Content, error) {
	args := i18n.Args{"workspace": m.Workspace, "name": m.Reporter, "email": m.ReporterEmail, "id": m.MessageID}
	subject := i18n.T(ctx, "mail.operator_report.subject", args)
	c := mail.View(accounts.OperatorReport(accounts.OperatorReportView{
		Subject: subject, Intro: i18n.T(ctx, "mail.operator_report.intro", args),
		Reason:  i18n.T(ctx, "mail.operator_report.reason_"+m.Reason, nil),
		Details: m.Details, Answer: m.Answer, Footer: i18n.T(ctx, "mail.operator_report.footer", args),
	}))
	c.Subject = subject
	return c, nil
}

/*
RegisterOperatorReports lets report mails be queued.
*/
func RegisterOperatorReports(m *mail.Manager) {
	mail.Register[OperatorReportMail](m, "operator_report")
}
