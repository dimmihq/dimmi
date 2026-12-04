package mail_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/config"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/mail"
	"github.com/dimmihq/dimmi/framework/mail/drivers/mailgun"
	"github.com/dimmihq/dimmi/framework/mail/drivers/postmark"
	"github.com/dimmihq/dimmi/framework/mail/drivers/resend"
	"github.com/dimmihq/dimmi/framework/mail/drivers/sendgrid"
)

func TestGuideRecords(t *testing.T) {
	t.Parallel()

	client, err := httpclient.New(httpclient.Config{AllowFakes: true})
	require.NoError(t, err)

	build := map[string]func() (mail.Mailer, error){
		"<yyyymmddhhmmss>pm": func() (mail.Mailer, error) { return postmark.Factory(client)("c", config.Section{}) },
		"resend":             func() (mail.Mailer, error) { return resend.Factory(client)("c", config.Section{}) },
		"k1": func() (mail.Mailer, error) {
			return mailgun.Factory(client, clock.System())("c", config.Section{})
		},
		"s1": func() (mail.Mailer, error) { return sendgrid.Factory(client)("c", config.Section{}) },
	}

	for selector, make := range build {
		mailer, err := make()
		require.NoError(t, err)

		guide, ok := mailer.(mail.DomainGuide)
		require.True(t, ok, selector)

		records := guide.GuideRecords("acme.test")
		require.Len(t, records, 3, selector)
		assert.Equal(t, selector+"._domainkey.acme.test", records[0].Host)
		assert.Equal(t, mail.PurposeReturnPath, records[1].Purpose)
		assert.Equal(t, "acme.test", records[2].Host)
		assert.Contains(t, records[2].Value, "v=spf1 include:")
	}
}
