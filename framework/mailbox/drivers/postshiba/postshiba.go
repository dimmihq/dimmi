/*
|--------------------------------------------------------------------------
| PostShiba Inbound Source
|--------------------------------------------------------------------------
|
| A PostShiba receiving address posts each message as signed JSON. The
| post carries the parsed message but not the raw one, so the source
| fetches the raw message from the API while the post is still waiting
| for an answer: once the post is answered with a 2xx, PostShiba deletes
| it unless retention is on. The signature is checked before anything is
| parsed, and each message is taken once.
|
| The authentication results come from PostShiba's own reading of the
| connection, in plain fields of the post, never from headers inside the
| message, which the sender writes.
|
*/

package postshiba

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/config"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/mailbox"
	"github.com/dimmihq/dimmi/framework/mailbox/drivers/postshiba/wire"
	"github.com/dimmihq/dimmi/framework/mailbox/internal/webhook"
	"github.com/dimmihq/dimmi/framework/manager"
)

/*
signatureWindow is how far a signature's timestamp may be from now.
*/
const signatureWindow = 5 * time.Minute

/*
apiTimeout bounds fetching one raw message.
*/
const apiTimeout = 30 * time.Second

/*
Options configure a postshiba source: the address's webhook secret, a Full
access API key that can read raw messages, the API base URL, and the
largest post and raw message taken.
*/
type Options struct {
	WebhookSecret   string `koanf:"webhook_secret"    secret:"true"`
	APIKey          string `koanf:"api_key"           secret:"true"`
	APIEndpoint     string `default:"https://app.postshiba.com" koanf:"api_endpoint"`
	MaxWebhookBytes int64  `default:"8388608"         koanf:"max_webhook_bytes"`
	MaxMessageBytes int64  `default:"41943040"        koanf:"max_message_bytes"`
}

/*
Source receives mail from PostShiba receiving webhooks.
*/
type Source struct {
	client  *httpclient.Client
	clock   clock.Clock
	replays *mailbox.Replays
	opts    Options
}

/*
Factory builds postshiba sources for the mailbox manager.
*/
func Factory(client *httpclient.Client, source clock.Clock, replays *mailbox.Replays) manager.Factory[mailbox.Source] {
	return func(name string, section config.Section) (mailbox.Source, error) {
		var opts Options
		if err := section.Decode(&opts); err != nil {
			return nil, err
		}

		if opts.WebhookSecret == "" {
			return nil, fmt.Errorf("mailbox.sources.%s.webhook_secret: %w", name, mailbox.ErrMissingOption)
		}

		if opts.APIKey == "" {
			return nil, fmt.Errorf("mailbox.sources.%s.api_key: %w", name, mailbox.ErrMissingOption)
		}

		return New(client, source, replays, opts), nil
	}
}

/*
New returns a source with the options.
*/
func New(client *httpclient.Client, source clock.Clock, replays *mailbox.Replays, opts Options) *Source {
	opts.APIEndpoint = strings.TrimSuffix(opts.APIEndpoint, "/")

	return &Source{client: client, clock: source, replays: replays, opts: opts}
}

/*
Name returns the driver name.
*/
func (s *Source) Name() string {
	return "postshiba"
}

/*
MaxWebhookBytes returns the largest post taken.
*/
func (s *Source) MaxWebhookBytes() int64 {
	return s.opts.MaxWebhookBytes
}

/*
FetchesRaw says the source reads the raw message itself.
*/
func (s *Source) FetchesRaw() bool {
	return true
}

/*
MXHosts returns the host PostShiba receives mail on.
*/
func (s *Source) MXHosts() []string {
	return []string{"inbound.postshiba.com"}
}

/*
Status answers a refused post as unauthorized, which PostShiba records
as a failure rather than retrying forever.
*/
func (s *Source) Status(err error) int {
	if errors.Is(err, mailbox.ErrRejected) {
		return http.StatusUnauthorized
	}

	return mailbox.DefaultStatus(err)
}

/*
Receive checks the signature, reads the post and fetches its raw message.
*/
func (s *Source) Receive(ctx context.Context, d mailbox.Delivery) (*mailbox.Envelope, error) {
	body, err := webhook.Read(d, s.opts.MaxWebhookBytes)
	if err != nil {
		return nil, err
	}

	if err := Verify(s.clock.Now(), s.opts.WebhookSecret, d.Header, body); err != nil {
		return nil, err
	}

	var post wire.Post
	if err := json.Unmarshal(body, &post); err != nil || post.ID == "" || post.Address == "" {
		return nil, fmt.Errorf("%w: post is not a received message", mailbox.ErrRejected)
	}

	if err := s.replays.Check(ctx, s.Name(), post.ID); err != nil {
		return nil, err
	}

	raw, err := s.fetchRaw(ctx, post.Address, post.ID)
	if err != nil {
		return nil, err
	}

	var (
		rcpt addresses
		auth authentication
	)

	if len(post.Envelope.RcptTo) > 0 {
		_ = json.Unmarshal(post.Envelope.RcptTo, &rcpt) //nolint:errcheck // a missing list falls back to "to"
	}

	if len(post.Authentication) > 0 {
		_ = json.Unmarshal(post.Authentication, &auth) //nolint:errcheck // unreadable results are no verdicts
	}

	return &mailbox.Envelope{
		Source:            s.Name(),
		ProviderMessageID: post.ID,
		EnvelopeFrom:      webhook.Sender(post.Envelope.MailFrom),
		Recipients:        webhook.Recipients(rcpt, []string{post.To}),
		SizeBytes:         int64(len(raw)),
		ReceivedAt:        s.clock.Now(),
		Verdicts:          auth.verdicts(),
		OpenRaw:           webhook.Opener(raw),
		Accepted:          s.replays.Accepted(s.Name(), post.ID),
	}, nil
}

/*
fetchRaw reads the message's raw MIME. PostShiba answers with no raw
message when the key may not read it, which only a setting fixes.
*/
func (s *Source) fetchRaw(ctx context.Context, address, id string) ([]byte, error) {
	target := s.opts.APIEndpoint + wire.MessagePath(address, id)

	resp, err := s.client.New().Timeout(apiTimeout).MaxBody(2*s.opts.MaxMessageBytes).
		WithToken(s.opts.APIKey).Accept("application/json").Get(ctx, target)
	if errors.Is(err, httpclient.ErrTooLarge) {
		return nil, fmt.Errorf("%w: raw message over %d bytes", mailbox.ErrTooLarge, s.opts.MaxMessageBytes)
	}

	if err != nil {
		return nil, fmt.Errorf("fetch inbound message: %w", err)
	}

	if resp.Status == http.StatusUnauthorized || resp.Status == http.StatusForbidden {
		return nil, &mailbox.MisconfiguredError{Source: s.Name(), Setting: "api_key"}
	}

	if resp.Status != http.StatusOK {
		return nil, fmt.Errorf("fetch inbound message: status %d", resp.Status)
	}

	var message wire.Message
	if err := resp.JSON(&message); err != nil {
		return nil, fmt.Errorf("fetch inbound message: %w", err)
	}

	if message.Raw == nil || *message.Raw == "" {
		return nil, &mailbox.MisconfiguredError{Source: s.Name(), Setting: "api_key (a Full access key of a team admin)"}
	}

	if int64(len(*message.Raw)) > s.opts.MaxMessageBytes {
		return nil, fmt.Errorf("%w: raw message over %d bytes", mailbox.ErrTooLarge, s.opts.MaxMessageBytes)
	}

	return []byte(*message.Raw), nil
}

/*
Verify checks a post's signature, made with the address's secret over the
timestamp and the body, and refuses one signed too far from now.
*/
func Verify(now time.Time, secret string, header http.Header, body []byte) error {
	timestamp := header.Get("X-Capsule-Timestamp")

	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return fmt.Errorf("%w: post is not signed", mailbox.ErrRejected)
	}

	age := now.Sub(time.Unix(seconds, 0))
	if age > signatureWindow || age < -signatureWindow {
		return fmt.Errorf("%w: signature outside its window", mailbox.ErrRejected)
	}

	given, err := hex.DecodeString(strings.TrimPrefix(header.Get("X-Capsule-Signature"), "sha256="))
	if err != nil || !hmac.Equal(given, sum(secret, timestamp, body)) {
		return fmt.Errorf("%w: bad signature", mailbox.ErrRejected)
	}

	return nil
}

/*
Sign returns the signature header value PostShiba sends with a timestamp
and a body.
*/
func Sign(secret, timestamp string, body []byte) string {
	return "sha256=" + hex.EncodeToString(sum(secret, timestamp, body))
}

func sum(secret, timestamp string, body []byte) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)

	return mac.Sum(nil)
}

/*
addresses reads a field PostShiba sends as one address or a list.
*/
type addresses []string

/*
UnmarshalJSON takes a string or a list of strings.
*/
func (a *addresses) UnmarshalJSON(data []byte) error {
	var one string
	if err := json.Unmarshal(data, &one); err == nil {
		*a = strings.Split(one, ",")

		return nil
	}

	var many []string
	if err := json.Unmarshal(data, &many); err != nil {
		return err
	}

	*a = many

	return nil
}

/*
authentication holds PostShiba's results for the connection.
*/
type authentication struct {
	SPF   result `json:"spf"`
	DKIM  result `json:"dkim"`
	DMARC result `json:"dmarc"`
}

/*
result reads one check, sent as an object with a result field or as a
list of them, as DKIM may be; any passing signature passes.
*/
type result struct {
	word string
}

/*
UnmarshalJSON takes {"result": ...}, a list of those, or a bare word.
*/
func (r *result) UnmarshalJSON(data []byte) error {
	var one struct {
		Result string `json:"result"`
	}
	if err := json.Unmarshal(data, &one); err == nil {
		r.word = one.Result

		return nil
	}

	var many []struct {
		Result string `json:"result"`
	}
	if err := json.Unmarshal(data, &many); err == nil {
		for _, item := range many {
			if r.word == "" || strings.EqualFold(item.Result, "pass") {
				r.word = item.Result
			}
		}

		return nil
	}

	var word string
	if err := json.Unmarshal(data, &word); err != nil {
		return nil //nolint:nilerr // an unreadable result is no verdict, not a bad post
	}

	r.word = word

	return nil
}

func (a authentication) verdicts() mailbox.Verdicts {
	return mailbox.Verdicts{
		SPF:   webhook.Verdict(a.SPF.word),
		DKIM:  webhook.Verdict(a.DKIM.word),
		DMARC: webhook.Verdict(a.DMARC.word),
	}
}
