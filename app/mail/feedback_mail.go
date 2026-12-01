/*
|--------------------------------------------------------------------------
| Feature Request Mail
|--------------------------------------------------------------------------
|
| When a feature request moves, the people behind it hear once: who
| voted for it and who posted it. The mail says where it stands, carries
| the team's note, and links the update that shipped it. It says how to
| stop these mails, in its footer and in the List-Unsubscribe headers
| mail apps turn into a one-click button.
|
*/

package mail

import (
	"context"

	"github.com/dimmihq/dimmi/framework/i18n"
	"github.com/dimmihq/dimmi/framework/mail"

	"github.com/dimmihq/dimmi/resources/views/mail/feedback"
)

/*
FeedbackStatusMail tells one person a request they backed moved.
OneClick takes the mail app's one-click POST that stops these mails.
*/
type FeedbackStatusMail struct {
	Moved    feedback.Moved `json:"moved"`
	OneClick string         `json:"one_click,omitempty"`
}

/*
Envelope tags the mail as a feature request update and says how to
unsubscribe in one click.
*/
func (m FeedbackStatusMail) Envelope() mail.Envelope {
	e := mail.Envelope{Tags: map[string]string{"kind": "feedback_status"}}
	if m.OneClick != "" {
		e.Headers = map[string]string{
			"List-Unsubscribe":      "<" + m.OneClick + ">",
			"List-Unsubscribe-Post": "List-Unsubscribe=One-Click",
		}
	}
	return e
}

/*
Content renders the mail.
*/
func (m FeedbackStatusMail) Content(ctx context.Context) (mail.Content, error) {
	c := mail.View(feedback.StatusChanged(m.Moved))
	c.Subject = i18n.T(ctx, "mail.feedback_status.subject", i18n.Args{"title": m.Moved.Title, "status": m.Moved.Status})
	return c, nil
}
