/*
|--------------------------------------------------------------------------
| Billing Usage Resources
|--------------------------------------------------------------------------
|
| What a workspace used and owes, as the dashboard reads it: this month so
| far, and its invoices. Every amount is in the currency's minor unit,
| cents or kobo, beside the currency it is in.
|
*/

package resources

import (
	"time"

	"github.com/dimmihq/dimmi/app/billing"
	"github.com/dimmihq/dimmi/app/models"
)

/*
BillingLine is one line of a bill or an invoice.
*/
type BillingLine struct {
	Kind        string `json:"kind"`
	Description string `json:"description"`
	Quantity    int64  `json:"quantity"`
	Rate        string `json:"rate"`
	AmountMinor int64  `json:"amount_minor"`
}

/*
BillingUsageCounts are the counts a month's bill is rated from.
*/
type BillingUsageCounts struct {
	AIConversations    int64 `json:"ai_conversations"`
	AIOnOwnKey         int64 `json:"ai_on_own_key"`
	HumanConversations int64 `json:"human_conversations"`
	ExtraAIUnits       int64 `json:"extra_ai_units"`
	CreditRuns         int64 `json:"credit_runs"`
	Emails             int64 `json:"emails"`
	Videos             int64 `json:"videos"`
}

/*
BillingUsage is the workspace's usage so far this month, rated as it
would be billed if the month ended now. Free is how many conversations
its price book gives free, once per workspace, and FreeUsed how many of
them are used. FreeOnce is always true; it stays for existing API clients.
FreeEndsAt is when the free start ends at the latest, or when it did.
Included is how many conversations the monthly plan covers and
IncludedUsed how many of them this month used. Videos is how many of the
month's videos cost nothing. PlanMinor is the plan's
fee, charged for the month ahead and never part of TotalMinor;
PlanStartedAt and PlanBilledUntil are null until the plan starts.
*/
type BillingUsage struct {
	Object      string             `json:"object"`
	PeriodStart time.Time          `json:"period_start"`
	PeriodEnd   time.Time          `json:"period_end"`
	Currency    string             `json:"currency"`
	PriceBook   string             `json:"price_book"`
	Counts      BillingUsageCounts `json:"counts"`
	Free        int64              `json:"free_conversations"`
	FreeOnce    bool               `json:"free_conversations_once"`
	FreeUsed    int64              `json:"free_conversations_used"`
	Lines       []BillingLine      `json:"lines"`
	TotalMinor  int64              `json:"total_minor"`

	FreeEndsAt      time.Time  `json:"free_ends_at"`
	FreeEnded       bool       `json:"free_ended"`
	Included        int64      `json:"included_conversations"`
	IncludedUsed    int64      `json:"included_conversations_used"`
	Videos          int64      `json:"included_videos"`
	PlanMinor       int64      `json:"plan_amount_minor"`
	PlanStartedAt   *time.Time `json:"plan_started_at"`
	PlanBilledUntil *time.Time `json:"plan_billed_until"`
}

/*
BillingInvoice is one of the workspace's invoices; Lines is set when one
invoice is read.
*/
type BillingInvoice struct {
	Object      string        `json:"object"`
	ID          string        `json:"id"`
	Number      string        `json:"number"`
	PeriodStart time.Time     `json:"period_start"`
	PeriodEnd   time.Time     `json:"period_end"`
	Currency    string        `json:"currency"`
	Status      string        `json:"status"`
	TotalMinor  int64         `json:"total_minor"`
	CheckoutURL *string       `json:"checkout_url"`
	NextAttempt *time.Time    `json:"next_attempt_at"`
	PaidAt      *time.Time    `json:"paid_at"`
	Refunded    int64         `json:"refunded_minor"`
	RefundedAt  *time.Time    `json:"refunded_at"`
	Dispute     string        `json:"dispute_status"`
	CreatedAt   time.Time     `json:"created_at"`
	Lines       []BillingLine `json:"lines,omitempty"`
}

/*
NewBillingUsage returns this month's statement as the dashboard reads it.
*/
func NewBillingUsage(s billing.Statement) BillingUsage {
	lines := make([]BillingLine, 0, len(s.Bill.Lines))
	for _, line := range s.Bill.Lines {
		lines = append(lines, BillingLine{
			Kind: string(line.Kind), Description: line.Description, Quantity: line.Quantity, Rate: line.Rate,
			AmountMinor: line.AmountMinor,
		})
	}

	u := s.Usage

	return BillingUsage{
		Object: "billing_usage", PeriodStart: s.Period.Start, PeriodEnd: s.Period.End,
		Currency: string(s.Bill.Currency), PriceBook: s.PriceBook,
		Counts: BillingUsageCounts{
			AIConversations: u.AIManaged, AIOnOwnKey: u.AIOwn, HumanConversations: u.Human,
			ExtraAIUnits: u.AIManagedExtra + u.AIOwnExtra, CreditRuns: u.CreditRuns, Emails: u.Emails,
			Videos: u.Videos,
		},
		Free: s.Free, FreeOnce: true, FreeUsed: min(s.FreeUsed, s.Free), Lines: lines, TotalMinor: s.Bill.Total,
		FreeEndsAt: s.FreeEndsAt, FreeEnded: s.FreeEnded,
		Included: s.Plan.Included, IncludedUsed: s.Plan.IncludedUsed, Videos: s.Videos, PlanMinor: s.Plan.FeeMinor,
		PlanStartedAt: s.Plan.StartedAt, PlanBilledUntil: s.Plan.BilledUntil,
	}
}

/*
NewBillingInvoice returns an invoice as the dashboard reads it, with its
lines when they are given.
*/
func NewBillingInvoice(invoice models.BillingInvoice, lines []models.BillingInvoiceLine) BillingInvoice {
	out := BillingInvoice{
		Object: "billing_invoice", ID: models.PublicID(models.PrefixBillingInvoice, invoice.ID),
		Number: invoice.Number, PeriodStart: invoice.PeriodStart.Time, PeriodEnd: invoice.PeriodEnd.Time,
		Currency: invoice.Currency, Status: invoice.Status, TotalMinor: invoice.TotalMinor,
		CheckoutURL: invoice.CheckoutUrl, NextAttempt: invoice.NextAttemptAt, PaidAt: invoice.PaidAt,
		Refunded: invoice.RefundedMinor, RefundedAt: invoice.RefundedAt, Dispute: invoice.DisputeStatus,
		CreatedAt: invoice.CreatedAt,
	}

	for _, line := range lines {
		out.Lines = append(out.Lines, BillingLine{
			Kind: line.Kind, Description: line.Description, Quantity: line.Quantity, Rate: line.Rate,
			AmountMinor: line.AmountMinor,
		})
	}

	return out
}
