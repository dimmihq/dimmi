/*
|--------------------------------------------------------------------------
| Email Sending
|--------------------------------------------------------------------------
|
| Sending domains are set up with whoever sends the install's customer
| mail, asked of the customer mailer itself: a mailer with a domain API
| sets them up through it, a relay that signs each message gets a key of
| ours per domain, and any other provider is set up by hand and listed
| in configuration. Due checks are queued every minute.
|
*/

package providers

import (
	"errors"
	"fmt"

	"github.com/dimmihq/dimmi/framework/mail"
	"github.com/dimmihq/dimmi/framework/queue"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/actions/audit"
	"github.com/dimmihq/dimmi/app/actions/email"
	appbroadcasting "github.com/dimmihq/dimmi/app/broadcasting"
	"github.com/dimmihq/dimmi/app/jobs"
	appmail "github.com/dimmihq/dimmi/app/mail"
)

/*
bootEmailSending builds the sending domain actions, registers their jobs
and broadcasts their changes.
*/
func bootEmailSending(a *app.App) error {
	cfg := a.Config.Channels.Email

	sender, err := a.Mail.Mailer(cfg.Mailer)
	if err != nil {
		return fmt.Errorf("customer mailer: %w", err)
	}

	domains := &email.Domains{
		DB: a.DB, Clock: a.Clock, Events: a.Events, Keys: a.Keys, DNS: a.DNS, Driver: customerTransport(a),
		Mailer: customerSection(a), Sender: sender, Provider: domainProvider(sender), Relay: signsMessages(sender),
		Delivers: delivers(sender), Config: cfg, Edition: a.Config.App.Edition,
	}

	a.EmailDomains = domains
	a.Actions.SendEmailMessage.Senders = domains

	a.EmailReputation = &email.Reputation{
		DB: a.DB, Clock: a.Clock, Mail: a.Mail, Links: a.Links, Rates: cfg.Sending.Reputation,
		Audit: &audit.RecordAuditLog{DB: a.DB, Clock: a.Clock},
	}
	a.Actions.SendEmailMessage.Reputation = a.EmailReputation
	a.Actions.ProcessInboundEmail.Reputation = a.EmailReputation
	a.Actions.RecordDeliveryEvent = &email.RecordDeliveryEvent{
		DB: a.DB, Clock: a.Clock, Events: a.Events, Reputation: a.EmailReputation,
	}
	appmail.RegisterSendingNotices(a.Mail)

	(&appbroadcasting.EmailSending{Server: a.Broadcast}).Listen(a.Events)

	return errors.Join(
		queue.Register(a.Queue, &jobs.CheckEmailDomain{Checker: &email.CheckEmailDomain{Domains: domains}}),
		queue.Register(a.Queue, &jobs.ScheduleEmailDomainChecks{DB: a.DB, Queue: a.Queue, Clock: a.Clock}),
	)
}

/*
domainProvider returns the provider side of domains for the mailer: nil
when it has no domain API, or its configuration gives none, and domains
are set up by hand.
*/
func domainProvider(mailer mail.Mailer) *email.ProviderDomains {
	manager, err := mail.DomainsOf(mailer)
	if err != nil {
		return nil
	}

	return &email.ProviderDomains{Manager: manager}
}

/*
signsMessages reports whether the mailer signs each message with the key
the message carries.
*/
func signsMessages(mailer mail.Mailer) bool {
	signer, ok := mailer.(mail.MessageSigner)

	return ok && signer.SignsMessages()
}

/*
delivers reports whether the mailer sends mail at all, rather than only
writing it down.
*/
func delivers(mailer mail.Mailer) bool {
	discarder, ok := mailer.(mail.Discarder)

	return !ok || !discarder.DiscardsMail()
}
