/*
|--------------------------------------------------------------------------
| Billing Usage Controller
|--------------------------------------------------------------------------
|
| GET /billing/usage answers the workspace's usage so far this month,
| rated on its price book. GET /billing/invoices lists its invoices and
| GET /billing/invoices/{invoice} reads one with its lines.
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
