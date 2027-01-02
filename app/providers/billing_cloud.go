//go:build cloud

/*
|--------------------------------------------------------------------------
| Billing Provider
|--------------------------------------------------------------------------
|
| dimmi Cloud bills workspaces through the payment gateway the config
| names, Paystack first. Without the gateway's keys billing stays off
| and its routes answer billing_unavailable; production refuses to boot
| without them (see cloud_guards.go). Self-hosted builds never compile
| this file.
|
*/

package providers

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/queue"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/actions/workspaces"
	"github.com/dimmihq/dimmi/app/billing"
	"github.com/dimmihq/dimmi/app/drivers/billing/paystack"
	"github.com/dimmihq/dimmi/app/drivers/pdf"
	appmail "github.com/dimmihq/dimmi/app/mail"
	"github.com/dimmihq/dimmi/app/models"
)

/*
bootBillingGateway builds billing on the configured gateway and registers the
job that processes its webhooks.
*/
func bootBillingGateway(a *app.App) error {
	cfg := a.Config.Billing

	gateway, err := billingGateway(a)
	if err != nil || gateway == nil {
		return err
	}

	free, err := freeWorkspaces(a.IDs, cfg.FreeWorkspaces)
	if err != nil {
		return err
	}

	a.Billing = &billing.Billing{
		DB: a.DB, Keys: a.Keys, Queue: a.Queue, Clock: a.Clock, Gateway: gateway,
		Mail: a.Mail, Documents: pdf.Renderer{}, PriceBook: cfg.PriceBook,
		Suspender: workspaceSuspender{
			suspend: &workspaces.SuspendWorkspace{DB: a.DB, Clock: a.Clock, Audit: a.Actions.RecordAuditLog},
			unsuspend: &workspaces.UnsuspendWorkspace{
				DB: a.DB, Clock: a.Clock, Audit: a.Actions.RecordAuditLog, Queue: a.Queue,
			},
		},
		ReturnURL: strings.TrimRight(a.Application.Config.App.URL, "/") + "/d/settings/billing",
		AppURL:    strings.TrimRight(a.Application.Config.App.URL, "/") + "/d",
		Issuer:    billing.Issuer{Name: cfg.Issuer.Name, Address: cfg.Issuer.Address, TaxID: cfg.Issuer.TaxID},

		FreeWorkspaces: free,
	}
	appmail.RegisterBillingMail(a.Mail)

	if _, err := billing.LoadPriceBook(cfg.PriceBook); err != nil {
		return fmt.Errorf("billing price book: %w", err)
	}

	// The messenger's paid badge follows whether the workspace paid an invoice.
	a.BillingStatus = a.Billing
	// The dashboard and broadcasts wait for a card once the workspace owes money.
	a.CardGate = a.Billing
	// The free start has a few videos; past them, videos wait for a card.
	a.VideoAllowance = a.Billing
	if a.Actions.Broadcasts != nil {
		a.Actions.Broadcasts.Cards = a.Billing
	}
	// Calls cost dimmi money from the first second, so they wait for a card.
	if a.Actions.AI.Calls != nil {
		a.Actions.AI.Calls.Cards = a.Billing
	}

	return errors.Join(
		queue.Register(a.Queue, &billing.ProcessGatewayEvent{Billing: a.Billing}),
		queue.Register(a.Queue, &billing.CloseMonth{Billing: a.Billing}),
		queue.Register(a.Queue, &billing.ChargeInvoice{Billing: a.Billing}),
		queue.Register(a.Queue, &billing.GateCards{Billing: a.Billing}),
	)
}

/*
freeWorkspaces reads the public ids of the workspaces dimmi never bills.
One that is not a workspace's id stops the boot, so a typo never bills a
workspace meant to be free.
*/
func freeWorkspaces(registry *ids.Registry, public []string) ([]ids.UUID, error) {
	out := make([]ids.UUID, 0, len(public))

	for _, text := range public {
		id, err := registry.Decode(string(models.PrefixWorkspace), text)
		if err != nil {
			return nil, fmt.Errorf("billing.free_workspaces %q: %w", text, err)
		}

		out = append(out, id)
	}

	return out, nil
}

/*
billingGateway returns the configured gateway, or nil when its keys are
not set.
*/
func billingGateway(a *app.App) (billing.Gateway, error) {
	cfg := a.Config.Billing

	switch cfg.Gateway {
	case paystack.Name:
		if !cfg.Paystack.Configured() {
			return nil, nil
		}

		return paystack.New(a.HTTP, paystack.Options{
			URL: cfg.Paystack.URL, SecretKey: cfg.Paystack.SecretKey, WebhookSecret: cfg.Paystack.WebhookSecret,
			Now: a.Clock.Now,
		}), nil
	default:
		return nil, fmt.Errorf("billing: unknown gateway %q", cfg.Gateway)
	}
}

/*
workspaceSuspender freezes and thaws workspaces for billing, through the
same actions the command line uses.
*/
type workspaceSuspender struct {
	suspend   *workspaces.SuspendWorkspace
	unsuspend *workspaces.UnsuspendWorkspace
}

/*
Suspend freezes the workspace with the reason.
*/
func (s workspaceSuspender) Suspend(ctx context.Context, slug, reason string) error {
	_, err := s.suspend.Handle(ctx, slug, reason)

	return err
}

/*
Unsuspend thaws the workspace.
*/
func (s workspaceSuspender) Unsuspend(ctx context.Context, slug string) error {
	_, err := s.unsuspend.Handle(ctx, slug)

	return err
}
