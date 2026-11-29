package billing

import (
	"context"
	"errors"
	"fmt"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/encryption"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
ErrNoCard is returned when the card check saved no card that can be
charged again.
*/
var ErrNoCard = errors.New("billing: the card cannot be charged again")

/*
StartCardCheck opens a hosted checkout for the card check, in the
workspace's currency and at its price book's amount, and returns it: the
page the teammate pays on, and the token that opens it over the page.
*/
func (b *Billing) StartCardCheck(ctx context.Context, m authz.Membership) (Checkout, error) {
	if !m.Can("billing:write") {
		return Checkout{}, exceptions.ErrForbidden
	}

	charge, email, err := b.recordCardCheck(ctx, m)
	if err != nil {
		return Checkout{}, err
	}

	checkout, err := b.Gateway.StartCheckout(ctx, CheckoutRequest{
		Reference:   charge.Reference,
		Email:       email,
		AmountMinor: charge.AmountMinor,
		Currency:    Currency(charge.Currency),
		ReturnURL:   b.ReturnURL,
		Metadata:    map[string]string{metaWorkspace: m.Workspace.ID.String(), metaKind: kindCardCheck},
	})
	if err != nil {
		cause := fmt.Errorf("%w: open card checkout: %w", ErrGateway, err)

		return Checkout{}, errors.Join(cause, b.finish(ctx, charge, PaymentFailed, cause.Error()))
	}

	err = b.inWorkspace(ctx, m.Workspace.ID, func(ctx context.Context, q *models.Queries) error {
		return q.SetBillingChargeCheckout(ctx, models.SetBillingChargeCheckoutParams{
			ID: charge.ID, CheckoutUrl: &checkout.URL, Now: b.Clock.Now(),
		})
	})
	if err != nil {
		return Checkout{}, fmt.Errorf("keep checkout: %w", err)
	}

	return checkout, nil
}

/*
recordCardCheck records the card check to take, and returns it with the
email the gateway sends its receipt to.
*/
func (b *Billing) recordCardCheck(ctx context.Context, m authz.Membership) (models.BillingCharge, string, error) {
	var charge models.BillingCharge
	var email string

	err := b.inWorkspace(ctx, m.Workspace.ID, func(ctx context.Context, q *models.Queries) error {
		account, err := b.ensure(ctx, q, m.Workspace.ID)
		if err != nil {
			return err
		}

		prices, err := b.prices(account)
		if err != nil {
			return err
		}

		if email, err = b.email(ctx, q, account, m); err != nil {
			return err
		}

		charge, err = q.CreateBillingCharge(ctx, models.CreateBillingChargeParams{
			WorkspaceID: m.Workspace.ID, Gateway: b.Gateway.Name(), Kind: kindCardCheck,
			Reference: reference(kindCardCheck, m.Workspace.ID), AmountMinor: prices.CardCheck,
			Currency: account.Currency,
		})
		if err != nil {
			return fmt.Errorf("record card check: %w", err)
		}

		return nil
	})

	return charge, email, err
}

/*
finish records how a charge ended.
*/
func (b *Billing) finish(ctx context.Context, charge models.BillingCharge, status PaymentStatus, why string) error {
	return b.inWorkspace(ctx, charge.WorkspaceID, func(ctx context.Context, q *models.Queries) error {
		_, err := q.FinishBillingCharge(ctx, models.FinishBillingChargeParams{
			ID: charge.ID, Status: string(status), GatewayResponse: why, Now: b.Clock.Now(),
		})

		return err
	})
}

/*
ConfirmCardCheck finishes the teammate's card check when they come back
from the checkout, the same way its webhook would.
*/
func (b *Billing) ConfirmCardCheck(ctx context.Context, m authz.Membership, reference string) (Account, error) {
	if !m.Can("billing:write") {
		return Account{}, exceptions.ErrForbidden
	}

	if err := b.completeCardCheck(ctx, m.Workspace.ID, reference); err != nil {
		return Account{}, err
	}

	return b.Show(ctx, m)
}

/*
completeCardCheck asks the gateway how the card check ended and, when it
succeeded, saves the card and refunds the check. It is safe to run more
than once: a finished check is left as it is. The check is refunded
whether or not the card can be charged again: it was only ever a check.
*/
func (b *Billing) completeCardCheck(ctx context.Context, workspaceID ids.UUID, reference string) error {
	payment, err := b.Gateway.Verify(ctx, reference)
	if err != nil {
		return fmt.Errorf("%w: verify card check: %w", ErrGateway, err)
	}

	var paid bool

	err = b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		charge, err := q.LockBillingChargeByReference(ctx, models.LockBillingChargeByReferenceParams{
			WorkspaceID: workspaceID, Gateway: b.Gateway.Name(), Reference: reference,
		})
		if errors.Is(err, database.ErrNotFound) {
			return fmt.Errorf("%w: card check", exceptions.ErrNotFound)
		}
		if err != nil {
			return fmt.Errorf("lock card check: %w", err)
		}

		if charge.Kind != kindCardCheck || charge.Status == string(PaymentSucceeded) {
			return nil
		}

		paid = payment.Status == PaymentSucceeded

		return b.settleCardCheck(ctx, q, charge, payment)
	})

	if paid {
		if refundErr := b.refund(ctx, workspaceID, reference); refundErr != nil {
			return errors.Join(err, refundErr)
		}
	}

	if paid && err == nil {
		// A new card that works is the moment to try what is past due.
		return b.retryUnpaid(ctx, workspaceID)
	}

	return err
}

/*
settleCardCheck records a verified card check and, when it succeeded,
keeps its card. It returns ErrNoCard for a card that cannot be charged
again.
*/
func (b *Billing) settleCardCheck(
	ctx context.Context, q *models.Queries, charge models.BillingCharge, payment Payment,
) error {
	params := models.FinishBillingChargeParams{
		ID: charge.ID, Status: string(payment.Status), GatewayResponse: payment.GatewayResponse, Now: b.Clock.Now(),
	}

	if payment.Status != PaymentSucceeded {
		_, err := q.FinishBillingCharge(ctx, params)

		return err
	}

	if payment.AmountMinor != charge.AmountMinor || string(payment.Currency) != charge.Currency {
		return fmt.Errorf("card check %s paid %d %s, expected %d %s",
			charge.Reference, payment.AmountMinor, payment.Currency, charge.AmountMinor, charge.Currency)
	}

	params.PaidAt = payment.PaidAt

	card := payment.Card
	if card != nil && card.Reusable {
		method, err := b.saveCard(ctx, q, charge, *card)
		if err != nil {
			return err
		}

		params.PaymentMethodID = &method.ID

		if _, err := q.MarkBillingCardOnFile(ctx, models.MarkBillingCardOnFileParams{
			WorkspaceID: charge.WorkspaceID, GatewayCustomerID: optional(payment.CustomerID), Now: b.Clock.Now(),
		}); err != nil {
			return fmt.Errorf("mark card on file: %w", err)
		}
	}

	if _, err := q.FinishBillingCharge(ctx, params); err != nil {
		return fmt.Errorf("finish card check: %w", err)
	}

	if params.PaymentMethodID == nil {
		return ErrNoCard
	}

	return nil
}

/*
refund refunds the charge with the reference and records how it stands.
*/
func (b *Billing) refund(ctx context.Context, workspaceID ids.UUID, reference string) error {
	result, err := b.Gateway.Refund(ctx, reference)
	if err != nil {
		return fmt.Errorf("%w: refund card check: %w", ErrGateway, err)
	}

	return b.recordRefund(ctx, workspaceID, reference, result.Status)
}

func (b *Billing) recordRefund(ctx context.Context, workspaceID ids.UUID, reference string, status RefundStatus) error {
	return b.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries) error {
		charge, err := q.LockBillingChargeByReference(ctx, models.LockBillingChargeByReferenceParams{
			WorkspaceID: workspaceID, Gateway: b.Gateway.Name(), Reference: reference,
		})
		if errors.Is(err, database.ErrNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("lock refunded charge: %w", err)
		}

		return q.SetBillingChargeRefund(ctx, models.SetBillingChargeRefundParams{
			ID: charge.ID, RefundStatus: string(status), Now: b.Clock.Now(),
		})
	})
}

/*
saveCard seals the card's token and saves it as the workspace's default,
in the currency the charge that proved it was in.
*/
func (b *Billing) saveCard(
	ctx context.Context, q *models.Queries, charge models.BillingCharge, card Card,
) (models.BillingPaymentMethod, error) {
	sealed, err := encryption.Seal(ctx, b.Keys, cardSlot(charge.WorkspaceID, card.Fingerprint), card.Token)
	if err != nil {
		return models.BillingPaymentMethod{}, fmt.Errorf("seal card: %w", err)
	}

	method, err := q.SaveBillingPaymentMethod(ctx, models.SaveBillingPaymentMethodParams{
		WorkspaceID: charge.WorkspaceID, Gateway: b.Gateway.Name(), TokenEncrypted: sealed,
		Fingerprint: card.Fingerprint, Email: card.Email, Currency: charge.Currency, Brand: card.Brand,
		Last4: card.Last4, ExpMonth: card.ExpMonth, ExpYear: card.ExpYear, Bank: card.Bank,
		CountryCode: card.CountryCode,
	})
	if err != nil {
		return models.BillingPaymentMethod{}, fmt.Errorf("save card: %w", err)
	}

	if err := q.ClearOtherDefaultPaymentMethods(ctx, models.ClearOtherDefaultPaymentMethodsParams{
		WorkspaceID: charge.WorkspaceID, KeepID: method.ID, Now: b.Clock.Now(),
	}); err != nil {
		return models.BillingPaymentMethod{}, fmt.Errorf("clear default cards: %w", err)
	}

	return method, nil
}

/*
cardSlot binds a sealed card token to its workspace and card.
*/
func cardSlot(workspaceID ids.UUID, fingerprint string) encryption.Slot {
	return encryption.Slot{
		Scope: encryption.Scope{Kind: "workspace", ID: workspaceID.String()},
		AAD:   cardAAD(workspaceID, fingerprint),
	}
}

func cardAAD(workspaceID ids.UUID, fingerprint string) []byte {
	return []byte("billing_payment_methods.token_encrypted:" + workspaceID.String() + ":" + fingerprint)
}

/*
CardToken opens a saved card's token, to charge it.
*/
func (b *Billing) CardToken(ctx context.Context, method models.BillingPaymentMethod) (string, error) {
	return encryption.Open[string](ctx, b.Keys, method.TokenEncrypted, cardAAD(method.WorkspaceID, method.Fingerprint))
}
