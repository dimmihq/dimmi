/*
|--------------------------------------------------------------------------
| Billing Controller
|--------------------------------------------------------------------------
|
| GET /billing answers the workspace's billing account, PATCH /billing
| changes its currency, POST /billing/card-checks opens a hosted card
| checkout, and POST /billing/card-check-confirmations finishes one when
| the teammate comes back. On an install that does not bill, every route
| answers billing_unavailable.
|
*/

package v1

import (
	"context"
	"errors"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/billing"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/http/requests"
	"github.com/dimmihq/dimmi/app/http/resources"
	"github.com/dimmihq/dimmi/app/models"
)

/*
BillingAccountOutput is the workspace's billing account.
*/
type BillingAccountOutput struct {
	Body fhttp.Resource[resources.BillingAccount]
}

/*
BillingCheckoutOutput is a hosted checkout to send the teammate to.
*/
type BillingCheckoutOutput struct {
	Body fhttp.Resource[resources.BillingCheckout]
}

/*
BillingController serves the workspace's billing. Billing is nil on an
install that does not bill.
*/
type BillingController struct {
	Billing *billing.Billing
	IDs     *ids.Registry
}

/*
Show answers the billing account.
*/
func (c *BillingController) Show(ctx context.Context, _ *requests.NoInput) (*BillingAccountOutput, error) {
	if c.Billing == nil {
		return nil, exceptions.ErrBillingUnavailable
	}

	account, err := c.Billing.Show(ctx, membership(ctx))
	if err != nil {
		return nil, billingError(err)
	}

	return &BillingAccountOutput{Body: fhttp.NewResource(resources.NewBillingAccount(account))}, nil
}

/*
Update changes the workspace's billing currency and invoice details.
*/
func (c *BillingController) Update(
	ctx context.Context, in *requests.BillingUpdateRequest,
) (*BillingAccountOutput, error) {
	if c.Billing == nil {
		return nil, exceptions.ErrBillingUnavailable
	}

	body := in.Body
	changes := billing.Changes{
		BillingEmail: body.BillingEmail, LegalName: body.LegalName, Address: body.Address,
		Country: body.Country, TaxID: body.TaxID,
	}
	if body.Currency != nil {
		changes.Currency = new(billing.Currency(*body.Currency))
	}

	account, err := c.Billing.Update(ctx, membership(ctx), changes)
	if err != nil {
		return nil, billingError(err)
	}

	return &BillingAccountOutput{Body: fhttp.NewResource(resources.NewBillingAccount(account))}, nil
}

/*
StoreCardCheck opens a hosted card checkout.
*/
func (c *BillingController) StoreCardCheck(
	ctx context.Context, _ *requests.NoInput,
) (*BillingCheckoutOutput, error) {
	if c.Billing == nil {
		return nil, exceptions.ErrBillingUnavailable
	}

	checkout, err := c.Billing.StartCardCheck(ctx, membership(ctx))
	if err != nil {
		return nil, billingError(err)
	}

	return &BillingCheckoutOutput{
		Body: fhttp.NewResource(resources.NewBillingCheckout(c.Billing.Gateway.Name(), checkout)),
	}, nil
}

/*
StoreCardCheckConfirmation finishes the card check the teammate came
back from.
*/
func (c *BillingController) StoreCardCheckConfirmation(
	ctx context.Context, in *requests.BillingCardCheckConfirmationRequest,
) (*BillingAccountOutput, error) {
	if c.Billing == nil {
		return nil, exceptions.ErrBillingUnavailable
	}

	account, err := c.Billing.ConfirmCardCheck(ctx, membership(ctx), in.Body.Reference)
	if err != nil {
		return nil, billingError(err)
	}

	return &BillingAccountOutput{Body: fhttp.NewResource(resources.NewBillingAccount(account))}, nil
}

/*
billingError answers a card that cannot be kept, or a gateway that
refused, in words the teammate can act on.
*/
func billingError(err error) error {
	switch {
	case errors.Is(err, billing.ErrNoCard):
		return exceptions.ErrBillingCardNotReusable
	case errors.Is(err, billing.ErrGateway):
		return errors.Join(exceptions.ErrBillingGateway, err)
	}

	return err
}

/*
UpdateCard makes a saved card the one invoices are charged to first.
*/
func (c *BillingController) UpdateCard(
	ctx context.Context, in *requests.BillingCardUpdateRequest,
) (*BillingAccountOutput, error) {
	if c.Billing == nil {
		return nil, exceptions.ErrBillingUnavailable
	}

	id, err := c.IDs.Decode(string(models.PrefixBillingPaymentMethod), in.Card)
	if err != nil {
		return nil, exceptions.ErrNotFound
	}

	account, err := c.Billing.MakeCardDefault(ctx, membership(ctx), id)
	if err != nil {
		return nil, billingError(err)
	}

	return &BillingAccountOutput{Body: fhttp.NewResource(resources.NewBillingAccount(account))}, nil
}

/*
DestroyCard removes a saved card.
*/
func (c *BillingController) DestroyCard(
	ctx context.Context, in *requests.BillingCardRequest,
) (*BillingAccountOutput, error) {
	if c.Billing == nil {
		return nil, exceptions.ErrBillingUnavailable
	}

	id, err := c.IDs.Decode(string(models.PrefixBillingPaymentMethod), in.Card)
	if err != nil {
		return nil, exceptions.ErrNotFound
	}

	account, err := c.Billing.RemoveCard(ctx, membership(ctx), id)
	if err != nil {
		return nil, billingError(err)
	}

	return &BillingAccountOutput{Body: fhttp.NewResource(resources.NewBillingAccount(account))}, nil
}
