/*
|--------------------------------------------------------------------------
| Email Channel
|--------------------------------------------------------------------------
|
| The email channel's actions, its adapter and its job. Received mail is
| kept on the raw disk, the configured one or the default, and replies
| leave through the customer-stream mailer, whose driver names the
| transport every sent email records. Stamps are keyed by a key derived
| from the application key, so only this install can make them.
|
| Every new workspace gets its first forwarding address while it is
| created, once the install receives mail.
|
*/

package providers

import (
	"cmp"
	"errors"
	"fmt"
	"time"

	fconfig "github.com/dimmihq/dimmi/framework/config"
	"github.com/dimmihq/dimmi/framework/foundation"
	"github.com/dimmihq/dimmi/framework/ids"
	fmail "github.com/dimmihq/dimmi/framework/mail"
	"github.com/dimmihq/dimmi/framework/mailbox"
	"github.com/dimmihq/dimmi/framework/queue"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/actions/conversations"
	"github.com/dimmihq/dimmi/app/actions/email"
	appbroadcasting "github.com/dimmihq/dimmi/app/broadcasting"
	inbound "github.com/dimmihq/dimmi/app/integrations/email"
	"github.com/dimmihq/dimmi/app/jobs"
	"github.com/dimmihq/dimmi/app/models"
	appconfig "github.com/dimmihq/dimmi/config"
)

/*
stampsKeyPurpose names the key that signs the email channel's stamps.
*/
const stampsKeyPurpose = "email-stamps"

/*
bytesPerMB converts the memory budget's setting to bytes.
*/
const bytesPerMB = 1 << 20

/*
registerEmail registers the email channel's workspace defaults. It runs
after the default inbox is registered, since the first address lands
in that inbox.
*/
func registerEmail(a *app.App, fa *foundation.Application) {
	a.WorkspaceInitializers.Register(&email.EnsureDefaultEmailAddress{
		Clock: fa.Clock, Config: a.Config.Channels.Email,
	})
}

/*
bootEmail builds the email channel's actions and adapter and registers
its job.
*/
func bootEmail(a *app.App) error {
	acts := a.Actions
	cfg := a.Config.Channels.Email
	stamps := inbound.NewStamps(a.DerivedKey(stampsKeyPurpose))
	transport, reports := customerTransport(a), reportsDeliveries(a)
	diskName := cmp.Or(cfg.Inbound.RawDisk, a.Application.Config.Filesystems.Default)

	disk, err := a.Storage.Disk(diskName)
	if err != nil {
		return fmt.Errorf("email disk: %w", err)
	}

	acts.CreateEmailAddress = &email.CreateEmailAddress{DB: a.DB, Clock: a.Clock, Config: cfg}
	acts.ListEmailAddresses = &email.ListEmailAddresses{DB: a.DB}
	acts.ListSuppressions = &email.ListContactSuppressions{DB: a.DB, Clock: a.Clock}
	acts.LiftSuppression = &email.LiftSuppression{DB: a.DB}
	acts.ShowEmailAddress = &email.ShowEmailAddress{DB: a.DB}
	acts.RecommendGuide = &email.RecommendGuide{DNS: a.DNS, Cache: a.Cache}
	acts.UpdateEmailAddress = &email.UpdateEmailAddress{DB: a.DB, Clock: a.Clock}
	acts.DeleteEmailAddress = &email.DeleteEmailAddress{DB: a.DB, Clock: a.Clock}
	acts.ListInboundEmails = &email.ListInboundEmails{DB: a.DB}
	acts.ReceiveInboundEmail = &email.ReceiveInboundEmail{
		DB: a.DB, Clock: a.Clock, Queue: a.Queue, Disk: disk, DiskName: diskName, Config: cfg,
	}
	if err := bootInboundSources(a); err != nil {
		return err
	}

	acts.ProcessInboundEmail = &email.ProcessInboundEmail{
		DB: a.DB, Clock: a.Clock, Storage: a.Storage, DNS: a.DNS, Limiter: a.Limiter, Config: cfg, Stamps: stamps,
		Events: a.Events, Queue: a.Queue, Receiver: &conversations.ReceiveInboundMessage{
			DB: a.DB, Events: a.Events, Clock: a.Clock, Disk: disk, DiskName: diskName, Queue: a.Queue,
			ReopenWindow: cfg.Inbound.ReopenWindow,
		},
	}
	acts.SendEmailMessage = &email.SendEmailMessage{
		DB: a.DB, Clock: a.Clock, Mail: a.Mail, IDs: a.IDs, Config: cfg, Stamps: stamps, Transport: transport,
		Links: fileLinks{app: a},
	}
	a.EmailChannel = &inbound.Channel{Sender: acts.SendEmailMessage, Transport: transport, ReportsDeliveries: reports}
	if err := a.Channels.Register(a.EmailChannel); err != nil {
		return err
	}

	return errors.Join(
		queue.Register(a.Queue, &jobs.ProcessInboundEmail{Processor: &email.MeteredInboundProcessor{
			Processor: acts.ProcessInboundEmail, DB: a.DB, Metrics: acts.InboundMetrics,
		}}),
		bootEmailTests(a, stamps, transport),
	)
}

/*
bootEmailTests builds the forwarding test's actions and registers its
jobs, and makes the settings page follow each test live.
*/
func bootEmailTests(a *app.App, stamps inbound.Stamps, transport string) error {
	acts := a.Actions

	acts.SendEmailAddressTest = &email.SendEmailAddressTest{
		DB: a.DB, Clock: a.Clock, Mail: a.Mail, Queue: a.Queue, Events: a.Events, Limiter: a.Limiter,
		Config: a.Config.Channels.Email, Stamps: stamps, Transport: transport,
	}
	acts.ShowEmailAddressTest = &email.ShowEmailAddressTest{DB: a.DB}

	(&appbroadcasting.EmailSetup{Server: a.Broadcast}).Listen(a.Events)

	return errors.Join(
		queue.Register(a.Queue, &jobs.CheckEmailAddressTest{Checker: &email.CheckEmailAddressTest{
			DB: a.DB, Clock: a.Clock, Events: a.Events, Guides: acts.RecommendGuide,
		}}),
		queue.Register(a.Queue, &jobs.PruneEmailAddressTests{
			Pruner: &email.PruneEmailAddressTests{DB: a.DB, Clock: a.Clock},
		}),
	)
}

/*
bootInboundSources builds the actions behind the provider webhooks and
the operator's checks of them, after the receiving action exists.
*/
func bootInboundSources(a *app.App) error {
	acts := a.Actions
	cfg := a.Config.Channels.Email

	metrics, err := email.NewInboundMetrics(a.Telemetry)
	if err != nil {
		return err
	}

	acts.InboundMetrics = metrics
	acts.InboundHealth = &email.InboundHealth{Cache: a.Cache, Log: a.Log}
	acts.InboundBudget = mailbox.NewBudget(cfg.Inbound.ParseMemoryBudgetMB * bytesPerMB)
	acts.BackfillInbound = &email.BackfillInbound{Sources: a.Mailbox, Receive: acts.ReceiveInboundEmail, Config: cfg}
	acts.InboundDoctor = &email.InboundDoctor{
		DB: a.DB, Clock: a.Clock, DNS: a.DNS, Sources: a.Mailbox, Health: acts.InboundHealth, Config: cfg,
		AppURL: a.Application.Config.App.URL,
	}

	return checkInboundSources(a)
}

/*
checkInboundSources builds every enabled source, so an install with a
missing secret or an unknown source refuses to start and names the key,
rather than failing on the first mail. The test source has no mailbox
source of its own.
*/
func checkInboundSources(a *app.App) error {
	for _, source := range a.Config.Channels.Email.Inbound.Drivers {
		if source == appconfig.InboundSourceTest {
			continue
		}

		if _, err := a.Mailbox.Receiver(source); err != nil {
			return fmt.Errorf("channels.email.inbound.drivers %s: %w", source, err)
		}
	}

	return nil
}

/*
customerSection returns the configuration of the customer-stream
mailer, the default mailer's when it has none of its own.
*/
func customerSection(a *app.App) fconfig.Section {
	mail := a.Application.Config.Mail

	section, ok := mail.Mailers[a.Config.Channels.Email.Mailer]
	if !ok {
		section = mail.Mailers[mail.Default]
	}

	return section
}

/*
customerTransport returns the driver of the customer-stream mailer,
which falls back to the default mailer, as the transport sent email
records.
*/
func customerTransport(a *app.App) string {
	return customerSection(a).String("driver")
}

/*
broadcastMailer returns the name of the mailer broadcasts send through:
the configured broadcast mailer, or the customer stream's when the mail
configuration lacks it.
*/
func broadcastMailer(a *app.App) string {
	cfg := a.Config.Channels.Email
	if _, ok := a.Application.Config.Mail.Mailers[cfg.BroadcastMailer]; ok {
		return cfg.BroadcastMailer
	}

	return cfg.Mailer
}

/*
broadcastTransport returns the driver of the broadcast mailer, as the
transport broadcast email records.
*/
func broadcastTransport(a *app.App) string {
	mail := a.Application.Config.Mail
	if section, ok := mail.Mailers[broadcastMailer(a)]; ok {
		return section.String("driver")
	}

	return customerTransport(a)
}

/*
reportsDeliveries reports whether the customer mailer's provider reports
what became of sent mail on a webhook.
*/
func reportsDeliveries(a *app.App) bool {
	mailer, err := a.Mail.Mailer(a.Config.Channels.Email.Mailer)
	if err != nil {
		return false
	}

	_, ok := fmail.EventsOf(mailer)

	return ok
}

/*
fileLinkTTL is how long the download link of a file too large to attach
to an email keeps working.
*/
const fileLinkTTL = 90 * 24 * time.Hour

/*
fileLinks signs the download links of emailed files with the
application's URL signer.
*/
type fileLinks struct {
	app *app.App
}

/*
FileLink returns the signed link that downloads the file.
*/
func (l fileLinks) FileLink(workspaceID, attachmentID ids.UUID) (string, error) {
	return l.app.URL.SignedRoute("files.download", map[string]string{
		"workspace":  models.PublicID(models.PrefixWorkspace, workspaceID),
		"attachment": models.PublicID(models.PrefixAttachment, attachmentID),
	}, fileLinkTTL)
}
