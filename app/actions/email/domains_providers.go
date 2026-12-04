/*
|--------------------------------------------------------------------------
| Domain Providers
|--------------------------------------------------------------------------
|
| A provider that sets domains up over an API does so through the
| customer mailer's domain manager: it hands back its own records and
| says when it signs for the domain. What else it can do, look for the
| records again after giving up, move the return path or fill a Domain
| Connect template, it offers through optional interfaces, and the
| actions ask for those rather than for a provider by name. Each domain
| is created in the workspace's own tenant, which a provider that keeps
| tenants uses so one workspace's reputation never reaches another's.
|
*/

package email

import (
	"context"
	"errors"
	"fmt"

	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/mail"

	"github.com/dimmihq/dimmi/app/integrations/email/dns"
	"github.com/dimmihq/dimmi/app/models"
)

/*
ProviderDomains sets domains up through a provider's domain manager.
*/
type ProviderDomains struct {
	Manager mail.DomainManager
}

/*
Provisioned is what a provider returns for a new domain: its own id, the
records it asks for, and the return path when the provider lets it be
moved later.
*/
type Provisioned struct {
	ProviderID string
	MailFrom   string
	Records    []mail.DomainRecord
}

/*
Inspection is what a provider says about a domain: whether it signs for
it, its own words for the state, and its records. Restartable says the
provider gave up looking for the records and may be asked again.
*/
type Inspection struct {
	Signs       bool
	Status      string
	Records     []mail.DomainRecord
	Restartable bool
}

/*
tenantOf names the workspace's tenant at a provider that keeps them.
*/
func tenantOf(ws ids.UUID) string {
	return "ws-" + ws.String()
}

/*
Provision creates the domain at the provider, its return path on the
subdomain when the provider lets it be chosen. A domain whose tracking
could not be turned off is still kept, since its id must not be lost.
*/
func (p *ProviderDomains) Provision(ctx context.Context, ws ids.UUID, domain, subdomain string) (Provisioned, error) {
	created, err := p.Manager.CreateDomain(ctx, domain, mail.CreateDomainOptions{
		ReturnPath: subdomain, Tenant: tenantOf(ws),
	})
	if err != nil && !errors.Is(err, mail.ErrDomainTrackingLeftOn) {
		return Provisioned{}, err
	}

	out := Provisioned{ProviderID: created.ID, Records: created.Records}
	if p.MovesReturnPath() {
		out.MailFrom = returnPathOf(created.Records)
	}

	return out, nil
}

/*
returnPathOf returns the host a domain's bounces go to, read from its
records.
*/
func returnPathOf(records []mail.DomainRecord) string {
	for _, record := range records {
		if record.Purpose == mail.PurposeMX || record.Purpose == mail.PurposeReturnPath {
			return record.Host
		}
	}

	return ""
}

/*
Inspect asks the provider to look at DNS now. A domain the provider
lost signs nothing.
*/
func (p *ProviderDomains) Inspect(ctx context.Context, row models.EmailDomain) (Inspection, error) {
	if row.ProviderDomainID == nil {
		return Inspection{}, nil
	}

	got, err := p.Manager.VerifyDomain(ctx, *row.ProviderDomainID)
	if errors.Is(err, mail.ErrDomainNotFound) {
		return Inspection{Status: "not_found"}, nil
	}

	if err != nil {
		return Inspection{}, err
	}

	status := got.Status
	if status == "" {
		status = map[bool]string{true: "verified", false: "pending"}[got.Verified]
	}

	return Inspection{Signs: got.Verified, Status: status, Records: got.Records, Restartable: got.Restartable}, nil
}

/*
Restart asks the provider to look for the records again, when it can be
asked; the others look again on every Inspect.
*/
func (p *ProviderDomains) Restart(ctx context.Context, row models.EmailDomain) error {
	restarter, ok := p.Manager.(mail.DomainRestarter)
	if !ok || row.ProviderDomainID == nil {
		return nil
	}

	return restarter.RestartDomain(ctx, *row.ProviderDomainID)
}

/*
Remove deletes the domain at the provider.
*/
func (p *ProviderDomains) Remove(ctx context.Context, row models.EmailDomain) error {
	if row.ProviderDomainID == nil {
		return nil
	}

	err := p.Manager.DeleteDomain(ctx, *row.ProviderDomainID)
	if err != nil && !errors.Is(err, mail.ErrDomainNotFound) {
		return fmt.Errorf("delete provider domain: %w", err)
	}

	return nil
}

/*
MovesReturnPath reports whether the provider can move a domain's return
path after it exists.
*/
func (p *ProviderDomains) MovesReturnPath() bool {
	_, ok := p.Manager.(mail.ReturnPathMover)

	return ok
}

/*
MoveReturnPath points the row's return path at the host and returns the
domain's records as the provider now asks for them.
*/
func (p *ProviderDomains) MoveReturnPath(
	ctx context.Context, row models.EmailDomain, host string,
) ([]mail.DomainRecord, error) {
	mover, ok := p.Manager.(mail.ReturnPathMover)
	if !ok || row.ProviderDomainID == nil {
		return nil, nil
	}

	moved, err := mover.MoveReturnPath(ctx, *row.ProviderDomainID, host)
	if err != nil {
		return nil, err
	}

	return moved.Records, nil
}

/*
Template returns the provider's Domain Connect template for the row's
stored records, and false when the provider has none or the domain does
not fit it.
*/
func (p *ProviderDomains) Template(row models.EmailDomain) (string, map[string]string, bool) {
	connector, ok := p.Manager.(mail.DomainConnector)
	if !ok || row.ProviderDomainID == nil {
		return "", nil, false
	}

	domain := mail.ProviderDomain{ID: *row.ProviderDomainID}
	for _, record := range Records(row) {
		domain.Records = append(domain.Records, mail.DomainRecord{
			Purpose: providerPurpose(record), Type: record.Type, Host: record.Host, Value: record.Value,
			Priority: record.Priority, Valid: record.Status == dns.StatusVerified,
		})
	}

	return connector.Template(domain)
}

/*
providerPurpose turns a stored record's purpose back into the purpose a
provider gave it.
*/
func providerPurpose(record dns.Record) string {
	switch record.Purpose {
	case dns.PurposeDKIM:
		return mail.PurposeDKIM
	case dns.PurposeReturnPath:
		if record.Type == dns.TypeMX {
			return mail.PurposeMX
		}

		return mail.PurposeReturnPath
	case dns.PurposeSPF, dns.PurposeReturnPathSPF:
		return mail.PurposeSPF
	}

	return mail.PurposeOther
}
