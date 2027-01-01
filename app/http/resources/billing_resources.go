/*
|--------------------------------------------------------------------------
| Billing Resources
|--------------------------------------------------------------------------
|
| A workspace's billing on dimmi Cloud as the dashboard reads it: the
| currency and price book it is billed on, where it stands, and its saved
| cards. A card's token never leaves the server.
|
*/

package resources

import (
	"time"

	"github.com/dimmihq/dimmi/app/billing"
	"github.com/dimmihq/dimmi/app/models"
)

/*
BillingAccount is a workspace's billing account.
*/
type BillingAccount struct {
	Object         string        `json:"object"`
	Currency       string        `json:"currency"`
	PriceBook      string        `json:"price_book"`
	Gateway        string        `json:"gateway"`
	Status         string        `json:"status"`
	BillingEmail   *string       `json:"billing_email"`
	LegalName      string        `json:"legal_name"`
	Address        string        `json:"address"`
	Country        string        `json:"country"`
	TaxID          string        `json:"tax_id"`
	CardRequiredAt *time.Time    `json:"card_required_at"`
	AIPausedAt     *time.Time    `json:"ai_paused_at"`
	Cards          []BillingCard `json:"cards"`
}

/*
BillingCard is a saved card, shown by its brand and last four digits.
*/
type BillingCard struct {
	Object    string    `json:"object"`
	ID        string    `json:"id"`
	Brand     string    `json:"brand"`
	Last4     string    `json:"last4"`
	ExpMonth  string    `json:"exp_month"`
	ExpYear   string    `json:"exp_year"`
	Bank      string    `json:"bank"`
	Currency  string    `json:"currency"`
	IsDefault bool      `json:"is_default"`
	CreatedAt time.Time `json:"created_at"`
}

/*
BillingCheckout is a hosted checkout the teammate pays on.
*/
type BillingCheckout struct {
	Object      string `json:"object"`
	Gateway     string `json:"gateway"`
	URL         string `json:"url"`
	ClientToken string `json:"client_token"`
}

/*
NewBillingAccount returns the account as the dashboard reads it.
*/
func NewBillingAccount(a billing.Account) BillingAccount {
	cards := make([]BillingCard, 0, len(a.Cards))
	for _, card := range a.Cards {
		cards = append(cards, newBillingCard(card))
	}

	return BillingAccount{
		Object:         "billing_account",
		Currency:       a.Account.Currency,
		PriceBook:      a.Account.PriceBook,
		Gateway:        a.Account.Gateway,
		Status:         a.Account.Status,
		BillingEmail:   a.Account.BillingEmail,
		LegalName:      a.Account.LegalName,
		Address:        a.Account.Address,
		Country:        a.Account.Country,
		TaxID:          a.Account.TaxID,
		CardRequiredAt: a.Account.CardRequiredAt,
		AIPausedAt:     a.Account.AiPausedAt,
		Cards:          cards,
	}
}

func newBillingCard(m models.BillingPaymentMethod) BillingCard {
	return BillingCard{
		Object:    "billing_card",
		ID:        models.PublicID(models.PrefixBillingPaymentMethod, m.ID),
		Brand:     m.Brand,
		Last4:     m.Last4,
		ExpMonth:  m.ExpMonth,
		ExpYear:   m.ExpYear,
		Bank:      m.Bank,
		Currency:  m.Currency,
		IsDefault: m.IsDefault,
		CreatedAt: m.CreatedAt,
	}
}

/*
NewBillingCheckout returns the hosted checkout: the gateway it is at, its
page, and the token the gateway's script opens it with over the page.
*/
func NewBillingCheckout(gateway string, checkout billing.Checkout) BillingCheckout {
	return BillingCheckout{
		Object: "billing_checkout", Gateway: gateway, URL: checkout.URL, ClientToken: checkout.ClientToken,
	}
}
