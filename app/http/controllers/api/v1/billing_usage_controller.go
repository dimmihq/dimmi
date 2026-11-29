/*
|--------------------------------------------------------------------------
| Billing Usage Controller
|--------------------------------------------------------------------------
|
| GET /billing/usage answers the workspace's usage so far this month,
| rated on its price book. GET /billing/invoices lists its invoices,
| GET /billing/invoices/{invoice} reads one with its lines, and
| GET /billing/invoices/{invoice}/pdf downloads it as a PDF.
|
*/

package v1

import (
	"context"

	fhttp "github.com/dimmihq/dimmi/framework/http"

	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/http/requests"
	"github.com/dimmihq/dimmi/app/http/resources"
	"github.com/dimmihq/dimmi/app/models"
)

/*
BillingUsageOutput is this month's usage.
*/
type BillingUsageOutput struct {
	Body fhttp.Resource[resources.BillingUsage]
}

/*
BillingInvoicesOutput is the workspace's invoices.
*/
type BillingInvoicesOutput struct {
	Body fhttp.Resource[[]resources.BillingInvoice]
}

/*
BillingInvoiceOutput is one invoice with its lines.
*/
type BillingInvoiceOutput struct {
	Body fhttp.Resource[resources.BillingInvoice]
}

/*
ShowUsage answers this month's usage so far.
*/
func (c *BillingController) ShowUsage(ctx context.Context, _ *requests.NoInput) (*BillingUsageOutput, error) {
	if c.Billing == nil {
		return nil, exceptions.ErrBillingUnavailable
	}

	statement, err := c.Billing.ThisMonth(ctx, membership(ctx))
	if err != nil {
		return nil, billingError(err)
	}

	return &BillingUsageOutput{Body: fhttp.NewResource(resources.NewBillingUsage(statement))}, nil
}

/*
IndexInvoices lists the workspace's invoices, newest first.
*/
func (c *BillingController) IndexInvoices(
	ctx context.Context, _ *requests.NoInput,
) (*BillingInvoicesOutput, error) {
	if c.Billing == nil {
		return nil, exceptions.ErrBillingUnavailable
	}

	invoices, err := c.Billing.Invoices(ctx, membership(ctx))
	if err != nil {
		return nil, billingError(err)
	}

	out := make([]resources.BillingInvoice, 0, len(invoices))
	for _, invoice := range invoices {
		out = append(out, resources.NewBillingInvoice(invoice, nil))
	}

	return &BillingInvoicesOutput{Body: fhttp.NewResource(out)}, nil
}

/*
ShowInvoice reads one invoice with its lines.
*/
func (c *BillingController) ShowInvoice(
	ctx context.Context, in *requests.BillingInvoiceRequest,
) (*BillingInvoiceOutput, error) {
	if c.Billing == nil {
		return nil, exceptions.ErrBillingUnavailable
	}

	id, err := c.IDs.Decode(string(models.PrefixBillingInvoice), in.Invoice)
	if err != nil {
		return nil, exceptions.ErrNotFound
	}

	invoice, err := c.Billing.ShowInvoice(ctx, membership(ctx), id)
	if err != nil {
		return nil, billingError(err)
	}

	return &BillingInvoiceOutput{
		Body: fhttp.NewResource(resources.NewBillingInvoice(invoice.Invoice, invoice.Lines)),
	}, nil
}

/*
BillingInvoicePDFOutput is an invoice as a PDF file.
*/
type BillingInvoicePDFOutput struct {
	ContentType        string `header:"Content-Type"`
	ContentDisposition string `header:"Content-Disposition"`
	CacheControl       string `header:"Cache-Control"`
	Body               []byte
}

/*
ShowInvoicePDF answers one invoice as a PDF to download.
*/
func (c *BillingController) ShowInvoicePDF(
	ctx context.Context, in *requests.BillingInvoiceRequest,
) (*BillingInvoicePDFOutput, error) {
	if c.Billing == nil {
		return nil, exceptions.ErrBillingUnavailable
	}

	id, err := c.IDs.Decode(string(models.PrefixBillingInvoice), in.Invoice)
	if err != nil {
		return nil, exceptions.ErrNotFound
	}

	m := membership(ctx)

	invoice, err := c.Billing.ShowInvoice(ctx, m, id)
	if err != nil {
		return nil, billingError(err)
	}

	pdf, err := c.Billing.InvoiceFile(invoice, m.Workspace.Name)
	if err != nil {
		return nil, err
	}

	return &BillingInvoicePDFOutput{
		ContentType: "application/pdf", CacheControl: "private, no-store",
		ContentDisposition: `attachment; filename="dimmi-invoice-` + invoice.Invoice.Number + `.pdf"`, Body: pdf,
	}, nil
}

/*
StoreInvoicePayment charges an unpaid invoice straight away.
*/
func (c *BillingController) StoreInvoicePayment(
	ctx context.Context, in *requests.BillingInvoiceRequest,
) (*BillingInvoiceOutput, error) {
	if c.Billing == nil {
		return nil, exceptions.ErrBillingUnavailable
	}

	id, err := c.IDs.Decode(string(models.PrefixBillingInvoice), in.Invoice)
	if err != nil {
		return nil, exceptions.ErrNotFound
	}

	invoice, err := c.Billing.PayNow(ctx, membership(ctx), id)
	if err != nil {
		return nil, billingError(err)
	}

	return &BillingInvoiceOutput{
		Body: fhttp.NewResource(resources.NewBillingInvoice(invoice.Invoice, invoice.Lines)),
	}, nil
}
