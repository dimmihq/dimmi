package billing

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	resources "github.com/dimmihq/dimmi/resources/billing"
)

/*
Currency is the currency a workspace is billed in.
*/
type Currency string

/*
The currencies dimmi Cloud bills in.
*/
const (
	USD Currency = "USD"
	NGN Currency = "NGN"
)

/*
Valid reports whether dimmi bills in the currency.
*/
func (c Currency) Valid() bool {
	return c == USD || c == NGN
}

/*
ErrUnknownPriceBook is returned for a price book id with no file.
*/
var ErrUnknownPriceBook = errors.New("billing: unknown price book")

/*
PriceBook is one version of dimmi's prices, in every currency it bills.
A workspace is billed on the book it is pinned to, so publishing a new
book never changes an existing customer's bill. Model is how the book
charges; "usage" is the only one today.
*/
type PriceBook struct {
	ID         string              `json:"id"`
	Model      string              `json:"model"`
	Currencies map[Currency]Prices `json:"currencies"`
}

/*
Prices are a book's prices in one currency. Every amount is in the
currency's minor unit, cents or kobo, and band rates may hold fractions
of one; only invoice lines round to whole minor units. FreeOnce means
the free conversations and the free credits are given once, to a new
workspace; without it they come back every month.
*/
type Prices struct {
	MinorUnit          int64   `json:"minor_unit"`
	FreeConversations  int64   `json:"free_conversations"`
	FreeOnce           bool    `json:"free_once"`
	PublishedLimit     int64   `json:"published_limit"`
	Bands              []Band  `json:"bands"`
	EmailPerThousand   int64   `json:"email_per_thousand"`
	CreditMarkup       float64 `json:"credit_markup"`
	FreeCredits        int64   `json:"free_credits"`
	TypicalOperatorRun float64 `json:"typical_operator_run"`
	CarryUnder         int64   `json:"carry_under"`
	UsdRate            int64   `json:"usd_rate"`
	CardCheck          int64   `json:"card_check"`
}

/*
Band prices the conversations up to UpTo in a month, after the band
below it.
*/
type Band struct {
	UpTo  int64   `json:"up_to"`
	AI    float64 `json:"ai"`
	Human float64 `json:"human"`
}

/*
LoadPriceBook reads the price book with the id from the shipped files.
*/
func LoadPriceBook(id string) (PriceBook, error) {
	if id == "" || strings.ContainsAny(id, "/\\.") {
		return PriceBook{}, fmt.Errorf("%w: %q", ErrUnknownPriceBook, id)
	}

	raw, err := fs.ReadFile(resources.Files, "price-books/"+id+".json")
	if err != nil {
		return PriceBook{}, fmt.Errorf("%w: %q", ErrUnknownPriceBook, id)
	}

	var book PriceBook
	if err := json.Unmarshal(raw, &book); err != nil {
		return PriceBook{}, fmt.Errorf("read price book %s: %w", id, err)
	}

	if book.ID != id {
		return PriceBook{}, fmt.Errorf("price book %s names itself %q", id, book.ID)
	}

	return book, nil
}

/*
In returns the book's prices in the currency.
*/
func (b PriceBook) In(currency Currency) (Prices, error) {
	prices, ok := b.Currencies[currency]
	if !ok {
		return Prices{}, fmt.Errorf("price book %s has no %s prices", b.ID, currency)
	}

	return prices, nil
}
