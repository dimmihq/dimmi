/*
|--------------------------------------------------------------------------
| Billing Card Mail
|--------------------------------------------------------------------------
|
| The mail a workspace's owners and admins get while it has no card: how
| many of its free conversations it used, at half, most and all of them,
| and word that the dashboard closed once it started owing
| money. It never goes to the billing email: only owners and admins can
| add a card.
|
*/

package mail

import (
	"context"
	"strconv"

	"github.com/dimmihq/dimmi/framework/i18n"
	"github.com/dimmihq/dimmi/framework/mail"

	"github.com/dimmihq/dimmi/resources/views/mail/accounts"
)

/*
BillingCardRequiredMail tells Name that Workspace started owing money
without a card, so its dashboard waits for one at BillingURL. AIPaused
means its free conversations ran out, so its AI agent waits too.
*/
type BillingCardRequiredMail struct {
	Name       string `json:"name"`
	Workspace  string `json:"workspace"`
	AIPaused   bool   `json:"ai_paused"`
	BillingURL string `json:"billing_url"`
}

/*
Envelope leaves the subject to the content, which translates it.
*/
func (BillingCardRequiredMail) Envelope() mail.Envelope {
	return mail.Envelope{}
}

/*
Content renders the mail.
*/
func (m BillingCardRequiredMail) Content(ctx context.Context) (mail.Content, error) {
	c := mail.View(accounts.BillingCardRequired(m.Name, m.Workspace, m.AIPaused, m.BillingURL))
	c.Subject = i18n.T(ctx, "mail.billing_card_required.subject", i18n.Args{"workspace": m.Workspace})

	return c, nil
}

/*
BillingFreeUsedMail tells Name that Workspace, without a card, used
Used of its Free conversations, when its free start ends at the latest,
what the plan then costs a month and includes, and where to add a card:
BillingURL.
*/
type BillingFreeUsedMail struct {
	Name       string `json:"name"`
	Workspace  string `json:"workspace"`
	Used       int64  `json:"used"`
	Free       int64  `json:"free"`
	Ends       string `json:"ends"`
	Fee        string `json:"fee"`
	Included   int64  `json:"included"`
	BillingURL string `json:"billing_url"`
}

/*
Envelope leaves the subject to the content, which translates it.
*/
func (BillingFreeUsedMail) Envelope() mail.Envelope {
	return mail.Envelope{}
}

/*
Content renders the mail.
*/
func (m BillingFreeUsedMail) Content(ctx context.Context) (mail.Content, error) {
	used, free := strconv.FormatInt(m.Used, 10), strconv.FormatInt(m.Free, 10)
	c := mail.View(accounts.BillingFreeUsed(accounts.FreeUsed{
		Name: m.Name, Workspace: m.Workspace, Used: used, Free: free, Ends: m.Ends, Fee: m.Fee,
		Included: strconv.FormatInt(m.Included, 10), All: m.Used >= m.Free, BillingURL: m.BillingURL,
	}))
	c.Subject = i18n.T(ctx, "mail.billing_free_used.subject", i18n.Args{
		"workspace": m.Workspace, "used": used, "free": free,
	})

	return c, nil
}
