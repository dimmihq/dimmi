/*
|--------------------------------------------------------------------------
| Billing Mail
|--------------------------------------------------------------------------
|
| The mail a workspace's owners and admins, or its billing email, get
| about a month's invoice: a receipt with the invoice attached once it is
| paid, a note when their bank wants them to confirm the payment, a
| warning when every card on file was declined, and word that the
| workspace was suspended once the last retry failed.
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
BillingReceiptMail tells Name that Workspace's invoice Number for Month
was paid, Total charged to Card. PDF is the invoice, attached.
*/
type BillingReceiptMail struct {
	Name       string `json:"name"`
	Workspace  string `json:"workspace"`
	Number     string `json:"number"`
	Month      string `json:"month"`
	Total      string `json:"total"`
	Card       string `json:"card"`
	InvoiceURL string `json:"invoice_url"`
	PDF        []byte `json:"pdf"`
}

/*
Envelope leaves the subject to the content, which translates it.
*/
func (BillingReceiptMail) Envelope() mail.Envelope {
	return mail.Envelope{}
}

/*
Content renders the receipt with the invoice attached.
*/
func (m BillingReceiptMail) Content(ctx context.Context) (mail.Content, error) {
	c := mail.View(accounts.BillingReceipt(m.Name, m.Workspace, m.Number, m.Month, m.Total, m.Card, m.InvoiceURL))
	c.Subject = i18n.T(ctx, "mail.billing_receipt.subject", i18n.Args{"month": m.Month, "workspace": m.Workspace})

	if len(m.PDF) > 0 {
		c.Attachments = []mail.Attachment{{
			Filename: "dimmi-invoice-" + m.Number + ".pdf", ContentType: "application/pdf", Content: m.PDF,
		}}
	}

	return c, nil
}

/*
BillingPaymentActionMail tells Name their bank wants them to confirm
Workspace's Total payment for Month at ConfirmURL.
*/
type BillingPaymentActionMail struct {
	Name       string `json:"name"`
	Workspace  string `json:"workspace"`
	Month      string `json:"month"`
	Total      string `json:"total"`
	ConfirmURL string `json:"confirm_url"`
}

/*
Envelope leaves the subject to the content, which translates it.
*/
func (BillingPaymentActionMail) Envelope() mail.Envelope {
	return mail.Envelope{}
}

/*
Content renders the mail.
*/
func (m BillingPaymentActionMail) Content(ctx context.Context) (mail.Content, error) {
	c := mail.View(accounts.BillingPaymentAction(m.Name, m.Workspace, m.Month, m.Total, m.ConfirmURL))
	c.Subject = i18n.T(ctx, "mail.billing_payment_action.subject",
		i18n.Args{"month": m.Month, "workspace": m.Workspace})

	return c, nil
}

/*
BillingPaymentFailedMail tells Name every card was declined for
Workspace's Total invoice for Month, and where to add one: BillingURL.
*/
type BillingPaymentFailedMail struct {
	Name       string `json:"name"`
	Workspace  string `json:"workspace"`
	Month      string `json:"month"`
	Total      string `json:"total"`
	BillingURL string `json:"billing_url"`
}

/*
Envelope leaves the subject to the content, which translates it.
*/
func (BillingPaymentFailedMail) Envelope() mail.Envelope {
	return mail.Envelope{}
}

/*
Content renders the mail.
*/
func (m BillingPaymentFailedMail) Content(ctx context.Context) (mail.Content, error) {
	c := mail.View(accounts.BillingPaymentFailed(m.Name, m.Workspace, m.Month, m.Total, m.BillingURL))
	c.Subject = i18n.T(ctx, "mail.billing_payment_failed.subject",
		i18n.Args{"month": m.Month, "workspace": m.Workspace})

	return c, nil
}

/*
BillingSuspendedMail tells Name that Workspace was suspended because its
Total invoice for Month stayed unpaid, and where to pay: BillingURL.
*/
type BillingSuspendedMail struct {
	Name       string `json:"name"`
	Workspace  string `json:"workspace"`
	Month      string `json:"month"`
	Total      string `json:"total"`
	BillingURL string `json:"billing_url"`
}

/*
Envelope leaves the subject to the content, which translates it.
*/
func (BillingSuspendedMail) Envelope() mail.Envelope {
	return mail.Envelope{}
}

/*
Content renders the mail.
*/
func (m BillingSuspendedMail) Content(ctx context.Context) (mail.Content, error) {
	c := mail.View(accounts.BillingSuspended(m.Name, m.Workspace, m.Month, m.Total, m.BillingURL))
	c.Subject = i18n.T(ctx, "mail.billing_suspended.subject", i18n.Args{"workspace": m.Workspace})

	return c, nil
}

/*
RegisterBillingMail lets the billing mail be queued.
*/
func RegisterBillingMail(m *mail.Manager) {
	mail.Register[BillingReceiptMail](m, "billing_receipt")
	mail.Register[BillingPaymentActionMail](m, "billing_payment_action")
	mail.Register[BillingPaymentFailedMail](m, "billing_payment_failed")
	mail.Register[BillingSuspendedMail](m, "billing_suspended")
	mail.Register[BillingCardRequiredMail](m, "billing_card_required")
	mail.Register[BillingFreeUsedMail](m, "billing_free_used")
}
