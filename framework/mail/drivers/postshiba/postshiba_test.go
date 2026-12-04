package postshiba_test

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/config"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/httpclient/httpclienttest"
	"github.com/dimmihq/dimmi/framework/mail"
	"github.com/dimmihq/dimmi/framework/mail/drivers/postshiba"
	"github.com/dimmihq/dimmi/framework/mail/drivertest"
	mailmime "github.com/dimmihq/dimmi/framework/mail/mime"
)

const inject = "POST https://inject.postshiba.com/api/inject/v1"

func accepted() httpclient.Response {
	return httpclient.Response{Body: []byte(`{"success_count":1,"fail_count":0,"failed_recipients":[],"errors":[]}`)}
}

func newMailer(t *testing.T, resp httpclient.Response, section config.Section) (mail.Mailer, *httpclienttest.Fake) {
	t.Helper()

	client, err := httpclient.New(httpclient.Config{AllowFakes: true})
	require.NoError(t, err)
	fake := httpclienttest.New(client).PreventStrayRequests().Stub(inject, resp)

	base := config.Section{"username": "smtp_1", "password": "secret-1"}
	maps.Copy(base, section)

	mailer, err := postshiba.Factory(client, clock.System())("customer", base)
	require.NoError(t, err)

	return mailer, fake
}

type injected struct {
	EnvelopeSender string `json:"envelope_sender"`
	Content        string `json:"content"`
	Recipients     []struct {
		Email string `json:"email"`
	} `json:"recipients"`
}

/*
sent returns the inject request that carried the recipient.
*/
func sent(t *testing.T, fake *httpclienttest.Fake, recipient string) (httpclienttest.SentRequest, injected) {
	t.Helper()

	var (
		found httpclienttest.SentRequest
		body  injected
	)

	fake.AssertSent(t, func(req httpclienttest.SentRequest) bool {
		var candidate injected
		if json.Unmarshal(req.Body, &candidate) != nil {
			return false
		}

		for _, r := range candidate.Recipients {
			if r.Email == recipient {
				found, body = req, candidate

				return true
			}
		}

		return false
	})

	return found, body
}

func newHarness(t *testing.T) drivertest.Harness {
	t.Helper()

	mailer, fake := newMailer(t, accepted(), nil)

	return drivertest.Harness{
		Mailer: mailer,
		Received: func(t *testing.T, recipient string) mail.Message {
			t.Helper()

			_, body := sent(t, fake, recipient)
			msg, err := mailmime.Decompose(mail.Message{Raw: []byte(body.Content)})
			require.NoError(t, err)

			return msg
		},
	}
}

func TestMailer(t *testing.T) {
	t.Parallel()

	drivertest.Run(t, newHarness)
}

func TestRequest(t *testing.T) {
	t.Parallel()

	t.Run("injects with the SMTP credential, the sender and tags as unique args", func(t *testing.T) {
		t.Parallel()
		mailer, fake := newMailer(t, accepted(), nil)
		to := drivertest.Address("Ana")
		msg := drivertest.Message(to)
		msg.Headers = map[string]string{"Message-ID": "<reply-1@example.com>"}
		msg.Tags = map[string]string{"stream": "customer", "kind": "reply"}

		result, err := mailer.Send(t.Context(), msg)
		require.NoError(t, err)

		req, body := sent(t, fake, to.Email)
		credentials := base64.StdEncoding.EncodeToString([]byte("smtp_1:secret-1"))
		assert.Equal(t, "Basic "+credentials, req.Header.Get("Authorization"))
		assert.Equal(t, msg.From.Email, body.EnvelopeSender)
		assert.Contains(t, body.Content, `X-Capsule-Unique-Args: {"kind":"reply","stream":"customer"}`)
		assert.Equal(t, "reply-1@example.com", result.ProviderMessageID, "events are matched by the Message-ID")
		assert.Empty(t, result.MessageID, "the Message-ID is kept")
	})

	t.Run("puts unique args in front of a prebuilt document", func(t *testing.T) {
		t.Parallel()
		mailer, fake := newMailer(t, accepted(), nil)
		to := drivertest.Address("Ana")
		built := drivertest.Message(to)
		built.Headers = map[string]string{"Message-ID": "<raw-1@example.com>"}
		raw, err := mailmime.NewBuilder(clock.System()).Build(built)
		require.NoError(t, err)

		result, err := mailer.Send(t.Context(), mail.Message{Raw: raw, Tags: map[string]string{"kind": "broadcast"}})
		require.NoError(t, err)

		_, body := sent(t, fake, to.Email)
		assert.True(t, strings.HasPrefix(body.Content, `X-Capsule-Unique-Args: {"kind":"broadcast"}`+"\r\n"))
		assert.True(t, strings.HasSuffix(body.Content, string(raw)))
		assert.Equal(t, "raw-1@example.com", result.ProviderMessageID)
	})

	t.Run("sends bcc recipients in the envelope only", func(t *testing.T) {
		t.Parallel()
		mailer, fake := newMailer(t, accepted(), nil)
		to, hidden := drivertest.Address("Ana"), drivertest.Address("Ben")
		msg := drivertest.Message(to)
		msg.Bcc = []mail.Address{hidden}

		_, err := mailer.Send(t.Context(), msg)
		require.NoError(t, err)

		_, body := sent(t, fake, hidden.Email)
		assert.NotContains(t, body.Content, hidden.Email)
	})
}

func TestErrors(t *testing.T) {
	t.Parallel()

	refused := func(reply string) httpclient.Response {
		body, err := json.Marshal(map[string]any{
			"success_count": 0, "fail_count": 1, "failed_recipients": []string{"a@example.com"},
			"errors": []string{"a@example.com: " + reply + "\nstack traceback:\n\t[C]: in function 'kumo.reject'"},
		})
		if err != nil {
			panic(err)
		}

		return httpclient.Response{Body: body}
	}

	cases := map[string]struct {
		resp httpclient.Response
		want error
	}{
		"a 5xx refusal is permanent": {refused("550 unverified domain"), mail.ErrPermanent},
		"a 4xx refusal is temporary": {refused("451 send limit reached"), mail.ErrTemporary},
		"a 429 asks to slow down": {
			httpclient.Response{Status: http.StatusTooManyRequests}, &mail.RateLimitedError{},
		},
		"a refused credential is temporary": {httpclient.Response{Status: http.StatusUnauthorized}, mail.ErrTemporary},
		"a server error is temporary":       {httpclient.Response{Status: http.StatusBadGateway}, mail.ErrTemporary},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			mailer, _ := newMailer(t, c.resp, nil)

			_, err := mailer.Send(t.Context(), drivertest.Message(drivertest.Address("Ana")))

			if _, ok := errors.AsType[*mail.RateLimitedError](c.want); ok {
				var rate *mail.RateLimitedError
				require.ErrorAs(t, err, &rate)

				return
			}

			require.ErrorIs(t, err, c.want)
			assert.NotContains(t, err.Error(), "stack traceback", "only the reply is kept")
		})
	}
}

func TestCapabilities(t *testing.T) {
	t.Parallel()

	t.Run("offers domains and events only when configured", func(t *testing.T) {
		t.Parallel()
		bare, _ := newMailer(t, accepted(), nil)

		_, err := mail.DomainsOf(bare)
		require.ErrorIs(t, err, mail.ErrDomainsUnsupported)

		_, ok := mail.EventsOf(bare)
		assert.False(t, ok)

		full, _ := newMailer(t, accepted(), config.Section{"api_key": "k", "team_id": "T1", "events_secret": "s"})

		domains, err := mail.DomainsOf(full)
		require.NoError(t, err)
		assert.NotNil(t, domains)

		_, ok = mail.EventsOf(full)
		assert.True(t, ok)
	})

	t.Run("names missing credentials", func(t *testing.T) {
		t.Parallel()
		client, err := httpclient.New(httpclient.Config{AllowFakes: true})
		require.NoError(t, err)

		mailer, err := postshiba.Factory(client, clock.System())("customer", config.Section{})
		require.NoError(t, err)

		checker, ok := mailer.(mail.Checker)
		require.True(t, ok)
		assert.Equal(t, []string{"username", "password"}, checker.Missing())
	})
}

func signed(t *testing.T, secret string, at time.Time, body string) http.Header {
	t.Helper()

	timestamp := strconv.FormatInt(at.Unix(), 10)
	header := http.Header{}
	header.Set("X-Capsule-Timestamp", timestamp)
	header.Set("X-Capsule-Signature", postshiba.Sign(secret, timestamp, []byte(body)))

	return header
}

func TestEvents(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	events := postshiba.NewEvents(clock.NewFake(now), "hook-secret")

	receive := func(t *testing.T, body string) []mail.DeliveryEvent {
		t.Helper()

		got, err := events.ReceiveEvents(t.Context(), signed(t, "hook-secret", now, body), []byte(body))
		require.NoError(t, err)

		return got
	}

	t.Run("a hard bounce is permanent and names the recipient", func(t *testing.T) {
		t.Parallel()
		got := receive(t, `[{"event":"bounce","type":"bounce","email":"gone@example.com","status":"5.1.1",`+
			`"reason":"550 5.1.1 no such user","smtp-id":"<reply-1@example.com>","sg_message_id":"x@capsule"}]`)

		require.Len(t, got, 1)
		assert.Equal(t, mail.DeliveryEvent{
			MessageID: "reply-1@example.com", Permanent: true,
			Recipients: []mail.EventRecipient{
				{Address: "gone@example.com", Status: "5.1.1", Diagnostic: "550 5.1.1 no such user"},
			},
		}, got[0])
	})

	t.Run("a blocked message is a transient bounce", func(t *testing.T) {
		t.Parallel()
		got := receive(t, `[{"event":"bounce","type":"blocked","email":"a@example.com","smtp-id":"<m@example.com>"}]`)

		require.Len(t, got, 1)
		assert.False(t, got[0].Permanent)
		assert.False(t, got[0].Complaint)
	})

	t.Run("a spam report is a complaint", func(t *testing.T) {
		t.Parallel()
		got := receive(t, `[{"event":"spamreport","email":"a@example.com","smtp-id":"<m@example.com>"}]`)

		require.Len(t, got, 1)
		assert.True(t, got[0].Complaint)
	})

	t.Run("a drop for a suppressed address is permanent, other drops are ignored", func(t *testing.T) {
		t.Parallel()
		dropped := func(reason string) string {
			return `[{"event":"dropped","reason":"` + reason + `","email":"a@example.com","smtp-id":"<m@example.com>"}]`
		}
		suppressed := receive(t, dropped("suppressed"))
		other := receive(t, dropped("firewall"))

		require.Len(t, suppressed, 1)
		assert.True(t, suppressed[0].Permanent)
		assert.Empty(t, other)
	})

	t.Run("deliveries, deferrals and the test event carry nothing", func(t *testing.T) {
		t.Parallel()

		for _, body := range []string{
			`[{"event":"delivered","email":"a@example.com","smtp-id":"<m@example.com>"}]`,
			`[{"event":"deferred","email":"a@example.com","smtp-id":"<m@example.com>"}]`,
			`[{"event":"bounce","type":"bounce","email":"a@example.com","smtp-id":"<m@example.com>","test":true}]`,
		} {
			assert.Empty(t, receive(t, body))
		}
	})

	t.Run("refuses a bad signature, an old one and an unsigned post", func(t *testing.T) {
		t.Parallel()
		body := `[{"event":"spamreport","email":"a@example.com","smtp-id":"<m@example.com>"}]`

		for name, header := range map[string]http.Header{
			"wrong secret": signed(t, "other", now, body),
			"too old":      signed(t, "hook-secret", now.Add(-10*time.Minute), body),
			"unsigned":     {},
		} {
			_, err := events.ReceiveEvents(t.Context(), header, []byte(body))
			require.ErrorIs(t, err, mail.ErrEventsRejected, name)
		}
	})
}
