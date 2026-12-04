/*
|--------------------------------------------------------------------------
| SES Domains
|--------------------------------------------------------------------------
|
| SES sets a sending domain up as an identity: three signing aliases it
| makes itself, and a return path on a subdomain that bounces back to
| SES. An identity is named by its domain and shared by the whole
| account, so a domain's id is its name, and deleting it is left to the
| operator: another customer may still be verifying the same domain.
|
| SES gives up looking for the signing records after a while, and then
| has to be asked to look again. On an install that keeps one tenant
| per customer, every new identity joins the tenant the caller names.
|
*/

package ses

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/dimmihq/dimmi/framework/mail"
)

/*
SES statuses a domain reads.
*/
const (
	statusSuccess = "SUCCESS"
	statusFailed  = "FAILED"
)

/*
mailFromPriority is the preference of the return path's MX record.
*/
const mailFromPriority = 10

/*
Domains manages sending domains as SES identities.
*/
type Domains struct {
	identities *Identities
	region     string
	opts       Options
}

/*
Domains returns the manager of the mailer's sending domains, in the
mailer's own account and region.
*/
func (m *Mailer) Domains() (mail.DomainManager, error) {
	if m.region == "" {
		return nil, fmt.Errorf("ses: no region: %w", mail.ErrDomainsUnsupported)
	}

	return &Domains{identities: NewIdentities(m.cfg), region: m.region, opts: m.opts}, nil
}

/*
CreateDomain creates the identity, or takes the one already there,
points its return path at the subdomain the options name, the mailer's
mail_from_subdomain otherwise, and ties it to the tenant when the mailer
keeps one per customer.
*/
func (d *Domains) CreateDomain(
	ctx context.Context, domain string, opts mail.CreateDomainOptions,
) (mail.ProviderDomain, error) {
	identity, err := d.identities.Create(ctx, domain)
	if err != nil {
		return mail.ProviderDomain{}, err
	}

	mailFrom := cmp.Or(opts.ReturnPath, d.opts.MailFromSubdomain, "bounce") + "." + domain
	if err := d.identities.SetMailFrom(ctx, domain, mailFrom); err != nil {
		return mail.ProviderDomain{}, err
	}

	if d.opts.Tenants && d.opts.AccountID != "" && opts.Tenant != "" {
		arn := fmt.Sprintf("arn:aws:ses:%s:%s:identity/%s", d.region, d.opts.AccountID, domain)
		if err := d.identities.AssociateTenant(ctx, opts.Tenant, arn); err != nil {
			return mail.ProviderDomain{}, err
		}
	}

	identity.MailFromDomain = mailFrom

	return d.domain(domain, identity), nil
}

/*
GetDomain reads the identity.
*/
func (d *Domains) GetDomain(ctx context.Context, id string) (mail.ProviderDomain, error) {
	identity, err := d.identities.Get(ctx, id)
	if err != nil {
		return mail.ProviderDomain{}, notFound(err)
	}

	return d.domain(id, identity), nil
}

/*
VerifyDomain reads the identity: SES looks at DNS on its own schedule,
and a DomainRestarter asks it to look again once it gave up.
*/
func (d *Domains) VerifyDomain(ctx context.Context, id string) (mail.ProviderDomain, error) {
	return d.GetDomain(ctx, id)
}

/*
DeleteDomain leaves the identity in place: SES keeps one per domain for
the whole account, and another customer may still be verifying the same
domain with it.
*/
func (d *Domains) DeleteDomain(context.Context, string) error {
	return nil
}

/*
RestartDomain makes SES look for the signing records again.
*/
func (d *Domains) RestartDomain(ctx context.Context, id string) error {
	return notFound(d.identities.RestartDKIM(ctx, id))
}

/*
MoveReturnPath points the identity's return path at the host and
returns the domain with its new records.
*/
func (d *Domains) MoveReturnPath(ctx context.Context, id, host string) (mail.ProviderDomain, error) {
	if err := d.identities.SetMailFrom(ctx, id, host); err != nil {
		return mail.ProviderDomain{}, notFound(err)
	}

	identity, err := d.identities.Get(ctx, id)
	if err != nil {
		return mail.ProviderDomain{}, notFound(err)
	}

	identity.MailFromDomain = host

	return d.domain(id, identity), nil
}

/*
Template returns the variables of the Domain Connect template for SES
records: the three signing tokens, the return path label and the region.
A domain without exactly three tokens cannot be set up that way.
*/
func (d *Domains) Template(domain mail.ProviderDomain) (string, map[string]string, bool) {
	vars := map[string]string{"region": d.region, "mailfrom": cmp.Or(d.opts.MailFromSubdomain, "bounce")}
	tokens := 0

	for _, record := range domain.Records {
		switch {
		case record.Purpose == mail.PurposeDKIM:
			tokens++
			vars[fmt.Sprintf("dkim%d", tokens)] = strings.TrimSuffix(record.Host, "._domainkey."+domain.ID)
		case record.Type == "MX":
			vars["mailfrom"] = strings.TrimSuffix(record.Host, "."+domain.ID)
		}
	}

	return "email", vars, tokens == 3
}

/*
domain turns an identity into the shape every provider shares. SES
signs once its own check of the signing records passed.
*/
func (d *Domains) domain(name string, identity Identity) mail.ProviderDomain {
	signs := identity.DKIMStatus == statusSuccess
	out := mail.ProviderDomain{
		ID: name, Verified: signs, Status: identity.DKIMStatus, Restartable: identity.DKIMStatus == statusFailed,
	}

	for _, token := range identity.Tokens {
		out.Records = append(out.Records, mail.DomainRecord{
			Purpose: mail.PurposeDKIM, Type: "CNAME", Host: token + "._domainkey." + name,
			Value: token + "." + identity.SigningHostedZone, Valid: signs,
		})
	}

	if identity.MailFromDomain == "" {
		return out
	}

	bounces := identity.MailFromStatus == statusSuccess

	out.Records = append(out.Records,
		mail.DomainRecord{
			Purpose: mail.PurposeMX, Type: "MX", Host: identity.MailFromDomain, Priority: mailFromPriority,
			Value: "feedback-smtp." + d.region + ".amazonses.com", Valid: bounces,
		},
		mail.DomainRecord{
			Purpose: mail.PurposeSPF, Type: "TXT", Host: identity.MailFromDomain,
			Value: "v=spf1 include:amazonses.com ~all", Valid: bounces,
		},
	)

	return out
}

/*
notFound turns SES's missing identity into the error every domain
manager returns for it.
*/
func notFound(err error) error {
	if errors.Is(err, ErrIdentityNotFound) {
		return fmt.Errorf("ses: %w: %w", mail.ErrDomainNotFound, err)
	}

	return err
}
