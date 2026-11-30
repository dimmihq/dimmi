/*
|--------------------------------------------------------------------------
| Billing Close Month Command
|--------------------------------------------------------------------------
|
| dimmi billing:close-month invoices every workspace for the month before
| the date given, today by default, and queues the charges the worker
| then makes. The scheduler runs the same close on the 1st; support runs
| this to close a month again after fixing what stopped it. A month
| already invoiced is left as it is.
|
*/

package commands

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dimmihq/dimmi/framework/console"
	"github.com/dimmihq/dimmi/framework/foundation"

	"github.com/dimmihq/dimmi/app"
)

/*
ErrBillingOff refuses a billing command on an install that does not
bill.
*/
var ErrBillingOff = errors.New("billing is not set up on this server")

/*
BillingCloseMonthCommand invoices the month before a date.
*/
type BillingCloseMonthCommand struct {
	App *app.App
}

var _ foundation.Command = BillingCloseMonthCommand{}

/*
Name returns billing:close-month.
*/
func (BillingCloseMonthCommand) Name() string {
	return "billing:close-month"
}

/*
Description says what the command does.
*/
func (BillingCloseMonthCommand) Description() string {
	return "Invoice every workspace for the month before a date"
}

/*
Flags declares the date whose previous month is invoiced.
*/
func (BillingCloseMonthCommand) Flags(flags *console.Flags) {
	flags.String("date", "", "a day in the month after the one to invoice, as 2026-12-01; today when empty")
}

/*
Handle closes the month.
*/
func (c BillingCloseMonthCommand) Handle(
	ctx context.Context, _ *foundation.Application, in *console.Input, out *console.Output,
) error {
	if c.App.Billing == nil {
		return ErrBillingOff
	}

	at := c.App.Clock.Now()
	if date := in.String("date"); date != "" {
		parsed, err := time.Parse(time.DateOnly, date)
		if err != nil {
			return fmt.Errorf("read --date: %w", err)
		}
		at = parsed
	}

	issued, err := c.App.Billing.CloseMonth(ctx, at)
	if err != nil {
		return err
	}

	out.Info("Issued %d invoices for the month before %s.", issued, at.Format(time.DateOnly))

	return nil
}
