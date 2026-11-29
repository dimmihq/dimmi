package billing

import (
	"context"
	"fmt"
	"strings"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/encryption"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/queue"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
The metadata keys a checkout carries, so its webhook finds its way back.
*/
const (
	metaWorkspace = "workspace_id"
	metaKind      = "kind"
)

/*
The kinds of charge.
*/
const (
	kindCardCheck = "card_check"
)

/*
Billing is dimmi Cloud's billing: one gateway, the price book new
workspaces start on, and where a checkout returns to.
*/
type Billing struct {
	DB        *database.DB
	Keys      *encryption.Keys
	Queue     *queue.Queue
	Clock     clock.Clock
	Gateway   Gateway
	PriceBook string
	ReturnURL string
}

/*
Account is a workspace's billing account with its saved cards.
*/
type Account struct {
	Account models.BillingAccount
	Cards   []models.BillingPaymentMethod
}

/*
Show returns the workspace's billing account, opening it on first look.
*/
func (b *Billing) Show(ctx context.Context, m authz.Membership) (Account, error) {
	if !m.Can("billing:read") {
		return Account{}, exceptions.ErrForbidden
	}

	var out Account

	err := b.inWorkspace(ctx, m.Workspace.ID, func(ctx context.Context, q *models.Queries) error {
		account, err := b.ensure(ctx, q, m.Workspace.ID)
		if err != nil {
			return err
		}

		cards, err := q.ListBillingPaymentMethods(ctx, m.Workspace.ID)
		if err != nil {
			return fmt.Errorf("list cards: %w", err)
		}

		out = Account{Account: account, Cards: cards}

		return nil
	})

	return out, err
}

/*
SetCurrency changes the currency the workspace is billed in.
*/
func (b *Billing) SetCurrency(ctx context.Context, m authz.Membership, currency Currency) (Account, error) {
	if !m.Can("billing:write") {
		return Account{}, exceptions.ErrForbidden
	}

	if !currency.Valid() {
		return Account{}, exceptions.ErrBillingCurrency
	}

	err := b.inWorkspace(ctx, m.Workspace.ID, func(ctx context.Context, q *models.Queries) error {
		if _, err := b.ensure(ctx, q, m.Workspace.ID); err != nil {
			return err
		}

		_, err := q.SetBillingCurrency(ctx, models.SetBillingCurrencyParams{
			WorkspaceID: m.Workspace.ID, Currency: string(currency), Now: b.Clock.Now(),
		})
		if err != nil {
			return fmt.Errorf("set currency: %w", err)
		}

		return nil
	})
	if err != nil {
		return Account{}, err
	}

	return b.Show(ctx, m)
}

/*
ensure returns the workspace's billing account, opening it on the
configured price book when it has none.
*/
func (b *Billing) ensure(ctx context.Context, q *models.Queries, workspaceID ids.UUID) (models.BillingAccount, error) {
	account, err := q.EnsureBillingAccount(ctx, models.EnsureBillingAccountParams{
		WorkspaceID: workspaceID, PriceBook: b.PriceBook, Currency: string(USD), Gateway: b.Gateway.Name(),
	})
	if err != nil {
		return models.BillingAccount{}, fmt.Errorf("open billing account: %w", err)
	}

	return account, nil
}

/*
prices returns the account's prices: its price book, in its currency.
*/
func (b *Billing) prices(account models.BillingAccount) (Prices, error) {
	book, err := LoadPriceBook(account.PriceBook)
	if err != nil {
		return Prices{}, err
	}

	return book.In(Currency(account.Currency))
}

/*
email is where the gateway sends receipts: the account's billing email,
else the teammate's own.
*/
func (b *Billing) email(
	ctx context.Context, q *models.Queries, account models.BillingAccount, m authz.Membership,
) (string, error) {
	if account.BillingEmail != nil && *account.BillingEmail != "" {
		return *account.BillingEmail, nil
	}

	user, err := q.FindUser(ctx, m.Member.UserID)
	if err != nil {
		return "", fmt.Errorf("find billing email: %w", err)
	}

	return user.Email, nil
}

func (b *Billing) inWorkspace(
	ctx context.Context, workspaceID ids.UUID, fn func(context.Context, *models.Queries) error,
) error {
	return b.DB.Transaction(tenancy.With(ctx, workspaceID.String()), func(ctx context.Context, tx *database.Tx) error {
		return fn(ctx, models.New(tx))
	})
}

/*
reference returns a new charge reference. It names the workspace, so an
event that carries no metadata, such as a refund, still finds it.
*/
func reference(kind string, workspaceID ids.UUID) string {
	prefix := "ch"
	if kind == kindCardCheck {
		prefix = "cc"
	}

	return prefix + "_" + workspaceID.String() + "_" + ids.New().String()
}

/*
workspaceOf reads the workspace a charge reference names.
*/
func workspaceOf(reference string) (ids.UUID, error) {
	parts := strings.Split(reference, "_")
	if len(parts) != 3 {
		return ids.UUID{}, fmt.Errorf("billing: reference %q names no workspace", reference)
	}

	return ids.Parse(parts[1])
}

func optional(text string) *string {
	if text == "" {
		return nil
	}

	return &text
}
