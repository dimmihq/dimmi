package postshiba_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/httpclient/httpclienttest"
	"github.com/dimmihq/dimmi/framework/mail"
	"github.com/dimmihq/dimmi/framework/mail/drivers/postshiba"
	"github.com/dimmihq/dimmi/framework/mail/drivertest"
)

const (
	api       = "https://app.postshiba.com/api/v1"
	domainID  = "HsVtYk"
	domainDNS = "example.com"
)

func domainBody(status string, allowed bool) string {
	return fmt.Sprintf(`{"id":%q,"name":%q,"tenant":"default","dkim_status":%[3]q,"return_path_status":%[3]q,`+
		`"sending_allowed":%[4]t,"dkim_selector":"ps1","dkim_manual":false,`+
		`"dkim_cname_host":"ps1._domainkey.example.com","dkim_cname_target":"HsVtYk.customers.postshiba.com",`+
		`"return_path_host":"rp.example.com","return_path_target":"rp.postshiba.com","suspended":false}`,
		domainID, domainDNS, status, allowed)
}

func answer(body string) httpclient.Response {
	return httpclient.Response{Status: http.StatusOK, Body: []byte(body)}
}

func postshibaDomains() drivertest.DomainAPI {
	pending := answer(domainBody("pending", false))

	return drivertest.DomainAPI{
		ID:     domainID,
		Status: "pending",
		Records: []mail.DomainRecord{
			{
				Purpose: mail.PurposeDKIM, Type: "CNAME", Host: "ps1._domainkey.example.com",
				Value: "HsVtYk.customers.postshiba.com",
			},
			{Purpose: mail.PurposeReturnPath, Type: "CNAME", Host: "rp.example.com", Value: "rp.postshiba.com"},
		},
		Create: drivertest.DomainRoute{Pattern: "POST " + api + "/teams/T1/sending_domains", Answer: pending},
		Read:   drivertest.DomainRoute{Pattern: "GET " + api + "/sending_domains/" + domainID, Answer: pending},
		Delete: drivertest.DomainRoute{
			Pattern: "DELETE " + api + "/sending_domains/" + domainID,
			Answer:  httpclient.Response{Status: http.StatusNoContent},
		},
		Verify: []drivertest.DomainRoute{{
			Pattern: "POST " + api + "/sending_domains/" + domainID + "/verify",
			Answer:  answer(domainBody("verified", true)),
		}},
		NotFound: httpclient.Response{Status: http.StatusNotFound, Body: []byte(`{"error":"not_found"}`)},
		Credential: func(req httpclienttest.SentRequest) bool {
			return req.Header.Get("Authorization") == "Bearer "+drivertest.DomainToken
		},
	}
}

func newDomains(client *httpclient.Client) mail.DomainManager {
	return postshiba.NewDomains(client, "https://app.postshiba.com", drivertest.DomainToken, "T1")
}

func TestDomains(t *testing.T) {
	t.Parallel()

	drivertest.RunDomains(t, postshibaDomains(), newDomains)

	start := func(t *testing.T, routes map[string]httpclient.Response) (mail.DomainManager, *httpclienttest.Fake) {
		t.Helper()

		client, err := httpclient.New(httpclient.Config{AllowFakes: true})
		require.NoError(t, err)

		fake := httpclienttest.New(client).PreventStrayRequests()
		for pattern, resp := range routes {
			fake.Stub(pattern, resp)
		}

		return newDomains(client), fake
	}

	t.Run("posts the name wrapped as PostShiba expects", func(t *testing.T) {
		t.Parallel()
		manager, fake := start(t, map[string]httpclient.Response{
			"POST " + api + "/teams/T1/sending_domains": answer(domainBody("pending", false)),
		})

		_, err := manager.CreateDomain(t.Context(), domainDNS, mail.CreateDomainOptions{})
		require.NoError(t, err)

		fake.AssertSent(t, func(req httpclienttest.SentRequest) bool {
			var body struct {
				SendingDomain struct {
					Name string `json:"name"`
				} `json:"sending_domain"`
			}

			return json.Unmarshal(req.Body, &body) == nil && body.SendingDomain.Name == domainDNS
		})
	})

	t.Run("returns the domain the team already has", func(t *testing.T) {
		t.Parallel()
		manager, _ := start(t, map[string]httpclient.Response{
			"POST " + api + "/teams/T1/sending_domains": {
				Status: http.StatusUnprocessableEntity, Body: []byte(`{"errors":["Name has already been taken"]}`),
			},
			"GET " + api + "/teams/T1/sending_domains": answer("[" + domainBody("verified", true) + "]"),
		})

		got, err := manager.CreateDomain(t.Context(), domainDNS, mail.CreateDomainOptions{})
		require.NoError(t, err)
		assert.Equal(t, domainID, got.ID)
		assert.True(t, got.Verified)
	})

	t.Run("refuses a name PostShiba will not take", func(t *testing.T) {
		t.Parallel()
		manager, _ := start(t, map[string]httpclient.Response{
			"POST " + api + "/teams/T1/sending_domains": {
				Status: http.StatusUnprocessableEntity,
				Body:   []byte(`{"errors":["Name cannot start with a reserved label"]}`),
			},
		})

		_, err := manager.CreateDomain(t.Context(), "inbound.example.com", mail.CreateDomainOptions{})
		require.ErrorIs(t, err, mail.ErrPermanent)
	})

	t.Run("reports a manual key as a TXT record and a suspension as its status", func(t *testing.T) {
		t.Parallel()
		manager, _ := start(t, map[string]httpclient.Response{
			"GET " + api + "/sending_domains/" + domainID: answer(`{"id":"HsVtYk","name":"example.com",` +
				`"dkim_status":"verified","return_path_status":"verified","sending_allowed":false,"dkim_manual":true,` +
				`"dkim_txt":"v=DKIM1; k=rsa; p=AAA","dkim_cname_host":"ps1._domainkey.example.com",` +
				`"return_path_host":"rp.example.com","return_path_target":"rp.postshiba.com",` +
				`"suspended":true,"suspended_reason":"dbl_listed"}`),
		})

		got, err := manager.GetDomain(t.Context(), domainID)
		require.NoError(t, err)
		assert.Equal(t, "suspended: dbl_listed", got.Status)
		assert.Equal(t, mail.DomainRecord{
			Purpose: mail.PurposeDKIM, Type: "TXT", Host: "ps1._domainkey.example.com", Value: "v=DKIM1; k=rsa; p=AAA",
			Valid: true,
		}, got.Records[0])
	})
}
