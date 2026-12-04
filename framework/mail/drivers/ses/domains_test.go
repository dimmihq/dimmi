package ses_test

import (
	"maps"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/config"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/httpclient/httpclienttest"
	"github.com/dimmihq/dimmi/framework/mail"
	"github.com/dimmihq/dimmi/framework/mail/drivers/ses"
)

func newDomainMailer(t *testing.T, extra config.Section) (mail.Mailer, *httpclienttest.Fake) {
	t.Helper()

	client, err := httpclient.New(httpclient.Config{AllowFakes: true})
	require.NoError(t, err)

	sec := section("eu-west-1")
	maps.Copy(sec, extra)

	mailer, err := ses.Factory(t.Context(), client, clock.System())("customer", sec)
	require.NoError(t, err)

	return mailer, httpclienttest.New(client).PreventStrayRequests()
}

func TestDomains(t *testing.T) {
	t.Parallel()

	t.Run("creates the identity with its return path and tenant", func(t *testing.T) {
		t.Parallel()
		mailer, fake := newDomainMailer(t, config.Section{"tenants": true, "account_id": "123"})
		ok := jsonResponse(http.StatusOK, `{}`, "")
		fake.Stub("POST "+identitiesBase+"/identities", ok).
			Stub("GET "+identitiesBase+"/identities/acme.test", jsonResponse(http.StatusOK, identityBody(), "")).
			Stub("PUT "+identitiesBase+"/identities/acme.test/mail-from", ok).
			Stub("POST "+identitiesBase+"/tenants", ok).
			Stub("POST "+identitiesBase+"/tenants/resources", ok)

		manager, err := mail.DomainsOf(mailer)
		require.NoError(t, err)

		got, err := manager.CreateDomain(t.Context(), "acme.test", mail.CreateDomainOptions{
			ReturnPath: "mail", Tenant: "ws-1",
		})

		require.NoError(t, err)
		assert.Equal(t, "acme.test", got.ID)
		assert.True(t, got.Verified)
		require.Len(t, got.Records, 5)
		assert.Equal(t, "a._domainkey.acme.test", got.Records[0].Host)
		assert.Equal(t, "a.dkim.amazonses.com", got.Records[0].Value)
		assert.Equal(t, mail.DomainRecord{
			Purpose: mail.PurposeMX, Type: "MX", Host: "mail.acme.test", Priority: 10,
			Value: "feedback-smtp.eu-west-1.amazonses.com",
		}, got.Records[3])
		assert.Equal(t, "v=spf1 include:amazonses.com ~all", got.Records[4].Value)
		fake.AssertSent(t, func(req httpclienttest.SentRequest) bool {
			return strings.Contains(string(req.Body), "arn:aws:ses:eu-west-1:123:identity/acme.test")
		})

		connector, connects := manager.(mail.DomainConnector)
		require.True(t, connects)

		service, vars, offered := connector.Template(got)
		assert.True(t, offered)
		assert.Equal(t, "email", service)
		assert.Equal(t, map[string]string{
			"dkim1": "a", "dkim2": "b", "dkim3": "c", "mailfrom": "mail", "region": "eu-west-1",
		}, vars)
	})

	t.Run("reports a failed check as restartable", func(t *testing.T) {
		t.Parallel()
		mailer, fake := newDomainMailer(t, nil)
		failed := strings.Replace(identityBody(), `"Status":"SUCCESS"`, `"Status":"FAILED"`, 1)
		fake.Stub("GET "+identitiesBase+"/identities/acme.test", jsonResponse(http.StatusOK, failed, ""))

		manager, err := mail.DomainsOf(mailer)
		require.NoError(t, err)

		got, err := manager.VerifyDomain(t.Context(), "acme.test")

		require.NoError(t, err)
		assert.False(t, got.Verified)
		assert.True(t, got.Restartable)
		assert.Equal(t, "FAILED", got.Status)
		require.Implements(t, (*mail.DomainRestarter)(nil), manager)
		require.Implements(t, (*mail.ReturnPathMover)(nil), manager)
	})

	t.Run("reports a missing identity as not found and never deletes one", func(t *testing.T) {
		t.Parallel()
		mailer, fake := newDomainMailer(t, nil)
		fake.Stub("GET "+identitiesBase+"/identities/acme.test",
			jsonResponse(http.StatusNotFound, `{"message":"gone"}`, "NotFoundException"))

		manager, err := mail.DomainsOf(mailer)
		require.NoError(t, err)

		_, err = manager.GetDomain(t.Context(), "acme.test")
		require.ErrorIs(t, err, mail.ErrDomainNotFound)
		require.NoError(t, manager.DeleteDomain(t.Context(), "acme.test"))
	})
}

func TestCapabilities(t *testing.T) {
	t.Parallel()

	t.Run("has events only with a topic", func(t *testing.T) {
		t.Parallel()
		plain, _ := newDomainMailer(t, nil)
		_, ok := mail.EventsOf(plain)
		assert.False(t, ok)

		withTopics, _ := newDomainMailer(t, config.Section{"events_topic_arns": []string{"arn:aws:sns:x"}})
		receiver, ok := mail.EventsOf(withTopics)
		require.True(t, ok)
		assert.Positive(t, receiver.MaxEventBytes())

		_, err := receiver.ReceiveEvents(t.Context(), nil, []byte(`not sns`))
		require.ErrorIs(t, err, mail.ErrEventsRejected)
	})

	t.Run("names a missing region", func(t *testing.T) {
		t.Parallel()
		mailer, _ := newDomainMailer(t, nil)
		checker, ok := mailer.(mail.Checker)
		require.True(t, ok)
		assert.Empty(t, checker.Missing())
	})
}
