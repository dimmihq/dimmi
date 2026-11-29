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

	"github.com/dimmihq/dimmi/app/billing"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/http/requests"
	"github.com/dimmihq/dimmi/app/http/resources"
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
Update changes the currency the workspace is billed in.
*/
func (c *BillingController) Update(
	ctx context.Context, in *requests.BillingUpdateRequest,
) (*BillingAccountOutput, error) {
	if c.Billing == nil {
		return nil, exceptions.ErrBillingUnavailable
	}

	account, err := c.Billing.SetCurrency(ctx, membership(ctx), billing.Currency(in.Body.Currency))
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

	url, err := c.Billing.StartCardCheck(ctx, membership(ctx))
	if err != nil {
		return nil, billingError(err)
	}

	return &BillingCheckoutOutput{Body: fhttp.NewResource(resources.NewBillingCheckout(url))}, nil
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
