/*
|--------------------------------------------------------------------------
| Mailer Capabilities
|--------------------------------------------------------------------------
|
| Sending is the one thing every mailer does. A provider may also set up
| sending domains over its API and report bounces and complaints on a
| webhook. A mailer offers each of these by implementing an optional
| interface below, built from its own configuration section, so the
| application asks the configured mailer what it can do and never looks
| at a driver's name. A capability the configuration leaves unset answers
| as unsupported, and whatever depends on it, a route or a check, does
| not exist.
|
*/

package mail

import (
	"context"
	"errors"
	"net/http"
)

/*
DomainProvider is a mailer that sets sending domains up at its provider.
Domains returns ErrDomainsUnsupported when the mailer's configuration
lacks what the provider's domain API needs.
*/
type DomainProvider interface {
	/*
		Domains returns the mailer's domain manager.
	*/
	Domains() (DomainManager, error)
}

/*
DomainsOf returns the domain manager of a mailer, or
ErrDomainsUnsupported when it has none.
*/
func DomainsOf(m Mailer) (DomainManager, error) {
	provider, ok := m.(DomainProvider)
	if !ok {
		return nil, ErrDomainsUnsupported
	}

	return provider.Domains()
}

/*
DomainRestarter is a domain manager whose provider stops looking for a
domain's records after a while and must be asked to look again. A
ProviderDomain it returns says Restartable when that is the case.
*/
type DomainRestarter interface {
	/*
		RestartDomain asks the provider to look for the domain's records
		again.
	*/
	RestartDomain(ctx context.Context, id string) error
}

/*
ReturnPathMover is a domain manager that can move a domain's return path
to another subdomain after the domain exists. Host is fully qualified.
*/
type ReturnPathMover interface {
	/*
		MoveReturnPath points the domain's return path at the host and
		returns the domain with its new records.
	*/
	MoveReturnPath(ctx context.Context, id, host string) (ProviderDomain, error)
}

/*
DomainConnector is a domain manager with a Domain Connect template, so a
customer's DNS host can add every record in one approval. Template
returns the template's service id and its variables for the domain, and
false when the domain cannot be set up that way.
*/
type DomainConnector interface {
	/*
		Template returns the template's service id and variables for the
		domain, and false when the domain does not fit it.
	*/
	Template(domain ProviderDomain) (service string, variables map[string]string, ok bool)
}

/*
DomainGuide is a mailer whose domains are set up by hand in the
provider's dashboard. GuideRecords returns the records such a domain
usually needs, with the provider's usual names; their values live in the
dashboard, so they are guidance a check reports on and never blocks on.
*/
type DomainGuide interface {
	/*
		GuideRecords returns the usual records of the domain, with fully
		qualified hosts and no values where only the dashboard knows them.
	*/
	GuideRecords(domain string) []DomainRecord
}

/*
GuideRecordsFor returns the provider's usual records for a domain set
up by hand: a signing key under the selector, a return path, and the
SPF include. Selector, return path or include left empty leaves its
record out. Hosts in the result are fully qualified.
*/
func GuideRecordsFor(domain, selector, returnPath, include string) []DomainRecord {
	var out []DomainRecord
	if selector != "" {
		out = append(out, DomainRecord{Purpose: PurposeDKIM, Type: "TXT", Host: selector + "._domainkey." + domain})
	}

	if returnPath != "" {
		out = append(out, DomainRecord{Purpose: PurposeReturnPath, Type: "CNAME", Host: returnPath + "." + domain})
	}

	if include != "" {
		spf := "v=spf1 " + include + " ~all"
		out = append(out, DomainRecord{Purpose: PurposeSPF, Type: "TXT", Host: domain, Value: spf})
	}

	return out
}

/*
ErrEventsRejected means an events webhook failed its signature, came
from an unexpected sender or was replayed. The caller answers it as
unauthorized and the provider does not retry.
*/
var ErrEventsRejected = errors.New("mail: events webhook rejected")

/*
EventProvider is a mailer whose provider reports what happened to sent
mail on a webhook. Events returns false when the mailer's configuration
does not turn the webhook on, and no route is mounted for it.
*/
type EventProvider interface {
	/*
		Events returns the mailer's events receiver, and false when its
		configuration turns the webhook off.
	*/
	Events() (EventReceiver, bool)
}

/*
EventsOf returns the event receiver of a mailer, and false when it has
none.
*/
func EventsOf(m Mailer) (EventReceiver, bool) {
	provider, ok := m.(EventProvider)
	if !ok {
		return nil, false
	}

	return provider.Events()
}

/*
EventReceiver reads one events webhook delivery. Body is the request
body, already read and no longer than MaxEventBytes. ReceiveEvents
checks the delivery's signature before anything else, answers any
handshake the provider expects, and returns the bounces and complaints
it carried; other events are left out. An error matches
ErrEventsRejected, or is temporary and the provider retries.
*/
type EventReceiver interface {
	/*
		ReceiveEvents checks and reads one delivery of the webhook.
	*/
	ReceiveEvents(ctx context.Context, header http.Header, body []byte) ([]DeliveryEvent, error)

	/*
		MaxEventBytes returns the largest body the webhook reads.
	*/
	MaxEventBytes() int64
}

/*
DeliveryEvent is a provider's report on one message it took. MessageID
is the id SendResult.ProviderMessageID returned for it. A bounce is
Permanent when the provider will never deliver to the recipients. A
complaint names the recipients who reported the message; one the
recipient withdrew names nobody.
*/
type DeliveryEvent struct {
	MessageID  string
	Complaint  bool
	Permanent  bool
	Recipients []EventRecipient
}

/*
EventRecipient is one address an event is about, with the provider's
status code and diagnostic when it gave them.
*/
type EventRecipient struct {
	Address    string
	Status     string
	Diagnostic string
}

/*
Checker is a mailer that can say what its configuration lacks, for the
setup checks an operator reads. Missing returns the names of required
settings that are empty, relative to the mailer's section.
*/
type Checker interface {
	/*
		Missing returns the required settings that are empty.
	*/
	Missing() []string
}

/*
MessageSigner is a mailer that signs each message with the SigningKey
the message carries, such as a relay that sends for many domains. The
application then keeps a signing key of its own for every domain such a
mailer sends as. SignsMessages returns false when it ignores the key.
*/
type MessageSigner interface {
	/*
		SignsMessages reports whether the mailer signs with the message's
		key.
	*/
	SignsMessages() bool
}

/*
Discarder is a mailer that delivers nothing, such as one that only writes
mail to the log, so setup that only matters for delivered mail can say
so.
*/
type Discarder interface {
	/*
		DiscardsMail reports whether the mailer delivers nothing.
	*/
	DiscardsMail() bool
}
