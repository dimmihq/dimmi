/*
|--------------------------------------------------------------------------
| PostShiba Sending Domains
|--------------------------------------------------------------------------
|
| A sending domain at PostShiba needs two records: a DKIM key, usually a
| CNAME into PostShiba's zone so it can rotate the key, and a return path
| CNAME on rp. under the domain. PostShiba opens no tracking, so there is
| nothing to turn off. A domain added twice is refused by name, so create
| looks the existing one up instead, which keeps a retried setup from
| failing for good.
|
*/

package postshiba

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/mail"
	"github.com/dimmihq/dimmi/framework/mail/internal/provider"
)

/*
statusVerified is PostShiba's word for a record it found.
*/
const statusVerified = "verified"

/*
Domains manages sending domains through the PostShiba API.
*/
type Domains struct {
	client   *httpclient.Client
	endpoint string
	token    string
	team     string
}

/*
NewDomains returns a domain manager for the team, using a Full access key.
*/
func NewDomains(client *httpclient.Client, endpoint, token, team string) *Domains {
	return &Domains{client: client, endpoint: strings.TrimSuffix(endpoint, "/"), token: token, team: team}
}

/*
CreateDomain adds the domain to the team's default tenant, or returns it
when the team already has it.
*/
func (d *Domains) CreateDomain(
	ctx context.Context, domain string, _ mail.CreateDomainOptions,
) (mail.ProviderDomain, error) {
	body := map[string]any{"sending_domain": map[string]string{"name": domain}}
	resp, err := d.request().Post(ctx, d.endpoint+"/api/v1/teams/"+url.PathEscape(d.team)+"/sending_domains", body)

	if err == nil && resp.Status == http.StatusUnprocessableEntity && taken(resp.Body) {
		return d.find(ctx, domain)
	}

	return parse("create domain", resp, err)
}

/*
GetDomain reads the domain.
*/
func (d *Domains) GetDomain(ctx context.Context, id string) (mail.ProviderDomain, error) {
	if id == "" {
		return mail.ProviderDomain{}, provider.DomainNotFound("postshiba", "get domain")
	}

	resp, err := d.request().Get(ctx, d.endpoint+"/api/v1/sending_domains/"+url.PathEscape(id))

	return parse("get domain", resp, err)
}

/*
VerifyDomain asks PostShiba to look at DNS now.
*/
func (d *Domains) VerifyDomain(ctx context.Context, id string) (mail.ProviderDomain, error) {
	if id == "" {
		return mail.ProviderDomain{}, provider.DomainNotFound("postshiba", "verify domain")
	}

	resp, err := d.request().Post(ctx, d.endpoint+"/api/v1/sending_domains/"+url.PathEscape(id)+"/verify", nil)

	return parse("verify domain", resp, err)
}

/*
DeleteDomain removes the domain.
*/
func (d *Domains) DeleteDomain(ctx context.Context, id string) error {
	if id == "" {
		return provider.DomainNotFound("postshiba", "delete domain")
	}

	resp, err := d.request().Delete(ctx, d.endpoint+"/api/v1/sending_domains/"+url.PathEscape(id))

	return provider.CheckDomain("postshiba", "delete domain", resp, err)
}

/*
find returns the team's domain of that name.
*/
func (d *Domains) find(ctx context.Context, domain string) (mail.ProviderDomain, error) {
	resp, err := d.request().Get(ctx, d.endpoint+"/api/v1/teams/"+url.PathEscape(d.team)+"/sending_domains")
	if err := provider.CheckDomain("postshiba", "list domains", resp, err); err != nil {
		return mail.ProviderDomain{}, err
	}

	var answers []domainAnswer
	if err := provider.DecodeDomain("postshiba", "list domains", resp, &answers); err != nil {
		return mail.ProviderDomain{}, err
	}

	for _, answer := range answers {
		if strings.EqualFold(answer.Name, domain) {
			return answer.domain(), nil
		}
	}

	return mail.ProviderDomain{}, fmt.Errorf("postshiba create domain: %s is taken by another team: %w", domain,
		mail.ErrPermanent)
}

func (d *Domains) request() *httpclient.Request {
	return d.client.New().WithToken(d.token).Accept("application/json")
}

/*
taken reports whether a refusal says the name is already in use.
*/
func taken(body []byte) bool {
	text := strings.ToLower(string(body))

	return strings.Contains(text, "taken") || strings.Contains(text, "already")
}

func parse(action string, resp *httpclient.Response, err error) (mail.ProviderDomain, error) {
	if err := provider.CheckDomain("postshiba", action, resp, err); err != nil {
		return mail.ProviderDomain{}, err
	}

	var answer domainAnswer
	if err := provider.DecodeDomain("postshiba", action, resp, &answer); err != nil {
		return mail.ProviderDomain{}, err
	}

	return answer.domain(), nil
}

/*
domainAnswer is a sending domain as PostShiba answers with it.
DKIMManual means the key is a TXT record the customer publishes, rather
than a CNAME into PostShiba's zone.
*/
type domainAnswer struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	DKIMStatus       string `json:"dkim_status"`
	ReturnPathStatus string `json:"return_path_status"`
	SendingAllowed   bool   `json:"sending_allowed"`
	Suspended        bool   `json:"suspended"`
	SuspendedReason  string `json:"suspended_reason"`
	DKIMManual       bool   `json:"dkim_manual"`
	DKIMTXT          string `json:"dkim_txt"`
	DKIMHost         string `json:"dkim_cname_host"`
	DKIMTarget       string `json:"dkim_cname_target"`
	ReturnPathHost   string `json:"return_path_host"`
	ReturnPathTarget string `json:"return_path_target"`
}

func (a domainAnswer) domain() mail.ProviderDomain {
	dkim := mail.DomainRecord{
		Purpose: mail.PurposeDKIM, Type: "CNAME", Host: a.DKIMHost, Value: a.DKIMTarget,
		Valid: a.DKIMStatus == statusVerified,
	}
	if a.DKIMManual {
		dkim.Type, dkim.Value = "TXT", a.DKIMTXT
	}

	status := a.DKIMStatus
	if a.Suspended {
		status = "suspended: " + a.SuspendedReason
	}

	return mail.ProviderDomain{
		ID: a.ID, Verified: a.SendingAllowed, Status: status,
		Records: []mail.DomainRecord{dkim, {
			Purpose: mail.PurposeReturnPath, Type: "CNAME", Host: a.ReturnPathHost, Value: a.ReturnPathTarget,
			Valid: a.ReturnPathStatus == statusVerified,
		}},
	}
}
