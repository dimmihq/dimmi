package billing

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/encryption"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/mail"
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
workspaces start on, where a checkout returns to, the dashboard's
address its mail links to, and who issues the invoices. FreeWorkspaces
are never billed and never asked for a card.
*/
type Billing struct {
	DB        *database.DB
	Keys      *encryption.Keys
	Queue     *queue.Queue
	Clock     clock.Clock
	Mail      *mail.Manager
	Documents DocumentRenderer
	Suspender Suspender
	Gateway   Gateway
	PriceBook string
	ReturnURL string
	AppURL    string
	Issuer    Issuer

	FreeWorkspaces []ids.UUID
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
Changes are what a teammate changes about the workspace's billing. A nil
field is left as it is; an empty billing email sends receipts to the
teammate who saves the card again.
*/
type Changes struct {
	Currency     *Currency
	BillingEmail *string
	LegalName    *string
	Address      *string
	Country      *string
	TaxID        *string
}

/*
check refuses a billing email that is not an address and a country that
is not a two-letter code. Either may be empty, to clear it.
*/
func (c Changes) check() error {
	if email := deref(c.BillingEmail); email != "" {
		if address, err := mail.ParseAddress(email); err != nil || address.Email != email {
			return exceptions.ErrBillingEmail
		}
	}

	if country := deref(c.Country); country != "" && !twoLetters(country) {
		return exceptions.ErrBillingCountry
	}

	return nil
}

func twoLetters(code string) bool {
	return len(code) == 2 && code[0] >= 'A' && code[0] <= 'Z' && code[1] >= 'A' && code[1] <= 'Z'
}

/*
Update changes the workspace's billing currency and invoice details.
*/
func (b *Billing) Update(ctx context.Context, m authz.Membership, changes Changes) (Account, error) {
	if !m.Can("billing:write") {
		return Account{}, exceptions.ErrForbidden
	}

	if err := changes.check(); err != nil {
		return Account{}, err
	}

	var currency *string
	if changes.Currency != nil {
		if !changes.Currency.Valid() {
			return Account{}, exceptions.ErrBillingCurrency
		}
		currency = new(string(*changes.Currency))
	}

	err := b.inWorkspace(ctx, m.Workspace.ID, func(ctx context.Context, q *models.Queries) error {
		if _, err := b.ensure(ctx, q, m.Workspace.ID); err != nil {
			return err
		}

		_, err := q.UpdateBillingAccount(ctx, models.UpdateBillingAccountParams{
			WorkspaceID: m.Workspace.ID, Currency: currency,
			SetBillingEmail: changes.BillingEmail != nil, BillingEmail: deref(changes.BillingEmail),
			LegalName: changes.LegalName, Address: changes.Address, Country: changes.Country,
			TaxID: changes.TaxID, Now: b.Clock.Now(),
		})
		if err != nil {
			return fmt.Errorf("update billing account: %w", err)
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

func deref(text *string) string {
	if text == nil {
		return ""
	}

	return *text
}

func optional(text string) *string {
	if text == "" {
		return nil
	}

	return &text
}

/*
MakeCardDefault makes the saved card the one invoices are charged to
first.
*/
func (b *Billing) MakeCardDefault(ctx context.Context, m authz.Membership, cardID ids.UUID) (Account, error) {
	if !m.Can("billing:write") {
		return Account{}, exceptions.ErrForbidden
	}

	err := b.inWorkspace(ctx, m.Workspace.ID, func(ctx context.Context, q *models.Queries) error {
		card, err := b.lockCard(ctx, q, m.Workspace.ID, cardID)
		if err != nil {
			return err
		}

		return b.makeDefault(ctx, q, card)
	})
	if err != nil {
		return Account{}, err
	}

	return b.Show(ctx, m)
}

/*
RemoveCard removes a saved card. The workspace keeps at least one card
once it has one; removing the default makes the newest other card the
default.
*/
func (b *Billing) RemoveCard(ctx context.Context, m authz.Membership, cardID ids.UUID) (Account, error) {
	if !m.Can("billing:write") {
		return Account{}, exceptions.ErrForbidden
	}

	err := b.inWorkspace(ctx, m.Workspace.ID, func(ctx context.Context, q *models.Queries) error {
		return b.dropCard(ctx, q, m.Workspace.ID, cardID)
	})
	if err != nil {
		return Account{}, err
	}

	return b.Show(ctx, m)
}

func (b *Billing) dropCard(ctx context.Context, q *models.Queries, workspaceID, cardID ids.UUID) error {
	card, err := b.lockCard(ctx, q, workspaceID, cardID)
	if err != nil {
		return err
	}

	cards, err := q.ListBillingPaymentMethods(ctx, workspaceID)
	if err != nil {
		return fmt.Errorf("list cards: %w", err)
	}

	if len(cards) < 2 {
		return exceptions.ErrBillingLastCard
	}

	if err := q.DeactivateBillingPaymentMethod(ctx, models.DeactivateBillingPaymentMethodParams{
		WorkspaceID: workspaceID, ID: card.ID, Now: new(b.Clock.Now()),
	}); err != nil {
		return fmt.Errorf("remove card: %w", err)
	}

	if !card.IsDefault {
		return nil
	}

	// The list holds the default first, then the newest: the next is the newest other card.
	for _, other := range cards {
		if other.ID != card.ID {
			return b.makeDefault(ctx, q, other)
		}
	}

	return nil
}

func (b *Billing) lockCard(
	ctx context.Context, q *models.Queries, workspaceID, cardID ids.UUID,
) (models.BillingPaymentMethod, error) {
	card, err := q.LockBillingPaymentMethod(ctx, models.LockBillingPaymentMethodParams{
		WorkspaceID: workspaceID, ID: cardID,
	})
	if errors.Is(err, database.ErrNotFound) {
		return models.BillingPaymentMethod{}, exceptions.ErrNotFound
	}
	if err != nil {
		return models.BillingPaymentMethod{}, fmt.Errorf("lock card: %w", err)
	}

	return card, nil
}

func (b *Billing) makeDefault(ctx context.Context, q *models.Queries, card models.BillingPaymentMethod) error {
	now := b.Clock.Now()
	if err := q.MakeBillingPaymentMethodDefault(ctx, models.MakeBillingPaymentMethodDefaultParams{
		WorkspaceID: card.WorkspaceID, ID: card.ID, Now: now,
	}); err != nil {
		return fmt.Errorf("make card default: %w", err)
	}

	if err := q.ClearOtherDefaultPaymentMethods(ctx, models.ClearOtherDefaultPaymentMethodsParams{
		WorkspaceID: card.WorkspaceID, KeepID: card.ID, Now: now,
	}); err != nil {
		return fmt.Errorf("clear default cards: %w", err)
	}

	return nil
}
