/*
|--------------------------------------------------------------------------
| PostShiba Mailer
|--------------------------------------------------------------------------
|
| PostShiba takes a whole MIME document through its HTTP inject endpoint,
| so the message is built here and sent as it is, keeping its Message-ID.
| PostShiba reports every event with that Message-ID, which is why it is
| also the id events are matched by. Recipients go beside the document,
| which is how Bcc recipients get a copy without being named in it. Tags
| ride along as unique args, which PostShiba strips before sending and
| echoes on every event.
|
| Inject authenticates with a cluster's SMTP credential. The account's API
| key is a separate, optional setting: with it the mailer also sets up
| sending domains, and with the events secret it reads the events webhook.
|
*/

package postshiba

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/mail"
	"strings"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/config"
	"github.com/dimmihq/dimmi/framework/httpclient"
	fmail "github.com/dimmihq/dimmi/framework/mail"
	"github.com/dimmihq/dimmi/framework/mail/internal/provider"
	"github.com/dimmihq/dimmi/framework/mail/mime"
	"github.com/dimmihq/dimmi/framework/manager"
)

/*
uniqueArgsHeader carries the tags; PostShiba removes it before sending.
*/
const uniqueArgsHeader = "X-Capsule-Unique-Args"

/*
Options configure a postshiba mailer.

Username and Password are the cluster's SMTP credential, which inject
uses. InjectEndpoint is the inject base URL. APIKey is a Full access
key and TeamID the team it belongs to; together they turn on domain
setup through APIEndpoint. EventsSecret is the signing secret of the
team's delivery webhook endpoint; with it the events webhook is mounted.
*/
type Options struct {
	Username       string `koanf:"username"`
	Password       string `koanf:"password"        secret:"true"`
	InjectEndpoint string `default:"https://inject.postshiba.com" koanf:"inject_endpoint"`
	APIKey         string `koanf:"api_key"         secret:"true"`
	TeamID         string `koanf:"team_id"`
	APIEndpoint    string `default:"https://app.postshiba.com"    koanf:"api_endpoint"`
	EventsSecret   string `koanf:"events_secret"   secret:"true"`
}

/*
Mailer sends through PostShiba's HTTP inject endpoint.
*/
type Mailer struct {
	client  *httpclient.Client
	clock   clock.Clock
	builder *mime.Builder
	opts    Options
}

/*
Factory builds postshiba mailers for the mail manager.
*/
func Factory(client *httpclient.Client, clk clock.Clock) manager.Factory[fmail.Mailer] {
	return func(_ string, section config.Section) (fmail.Mailer, error) {
		var opts Options
		if err := section.Decode(&opts); err != nil {
			return nil, err
		}

		return New(client, clk, opts), nil
	}
}

/*
New returns a mailer for the options, dating messages by the clock.
*/
func New(client *httpclient.Client, clk clock.Clock, opts Options) *Mailer {
	return &Mailer{client: client, clock: clk, builder: mime.NewBuilder(clk), opts: opts}
}

/*
Send injects the MIME document for its envelope recipients.
*/
func (m *Mailer) Send(ctx context.Context, msg fmail.Message) (fmail.SendResult, error) {
	sender, err := msg.Sender()
	if err != nil {
		return fmail.SendResult{}, err
	}

	recipients, err := msg.Recipients()
	if err != nil {
		return fmail.SendResult{}, err
	}

	raw, err := m.document(msg)
	if err != nil {
		return fmail.SendResult{}, err
	}

	id := messageID(raw)
	if id == "" {
		return fmail.SendResult{}, fmt.Errorf("postshiba send: message has no Message-ID: %w", fmail.ErrPermanent)
	}

	list := make([]injectRecipient, 0, len(recipients))
	for _, r := range recipients {
		list = append(list, injectRecipient{Email: r.Email})
	}

	resp, err := m.client.New().
		WithHeader("Authorization", "Basic "+basic(m.opts.Username, m.opts.Password)).
		Accept("application/json").
		Post(ctx, strings.TrimSuffix(m.opts.InjectEndpoint, "/")+"/api/inject/v1", injectRequest{
			EnvelopeSender: sender.Email, Content: string(raw), Recipients: list,
		})
	if err := provider.Check("postshiba", resp, err); err != nil {
		return fmail.SendResult{}, err
	}

	var answer injectAnswer
	if err := resp.JSON(&answer); err != nil {
		return fmail.SendResult{}, fmt.Errorf("postshiba send: %w: %w", fmail.ErrTemporary, err)
	}

	if answer.SuccessCount == 0 {
		return fmail.SendResult{}, answer.failure()
	}

	return fmail.SendResult{ProviderMessageID: id}, nil
}

/*
document builds the message with its tags as unique args. A message
already built keeps every byte, with the header put in front.
*/
func (m *Mailer) document(msg fmail.Message) ([]byte, error) {
	args, err := uniqueArgs(msg.Tags)
	if err != nil {
		return nil, err
	}

	if len(msg.Raw) > 0 {
		if args == "" {
			return msg.Raw, nil
		}

		return append([]byte(uniqueArgsHeader+": "+args+"\r\n"), msg.Raw...), nil
	}

	if args != "" {
		headers := make(map[string]string, len(msg.Headers)+1)
		for name, value := range msg.Headers {
			headers[name] = value
		}

		headers[uniqueArgsHeader] = args
		msg.Headers = headers
	}

	return m.builder.Build(msg)
}

/*
uniqueArgs encodes the tags as the JSON object PostShiba reads, empty
when there are none.
*/
func uniqueArgs(tags map[string]string) (string, error) {
	if len(tags) == 0 {
		return "", nil
	}

	encoded, err := json.Marshal(tags)
	if err != nil {
		return "", fmt.Errorf("postshiba tags: %w", err)
	}

	return string(encoded), nil
}

/*
messageID returns the document's Message-ID without angle brackets.
*/
func messageID(raw []byte) string {
	parsed, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return ""
	}

	return strings.Trim(strings.TrimSpace(parsed.Header.Get("Message-Id")), "<>")
}

/*
injectRequest is the body inject takes: the envelope sender, the document
and its recipients.
*/
type injectRequest struct {
	EnvelopeSender string            `json:"envelope_sender"`
	Content        string            `json:"content"`
	Recipients     []injectRecipient `json:"recipients"`
}

type injectRecipient struct {
	Email string `json:"email"`
}

/*
injectAnswer is what inject reports. It answers 200 even when every
recipient was refused, naming each refusal with its SMTP reply.
*/
type injectAnswer struct {
	SuccessCount int      `json:"success_count"`
	FailCount    int      `json:"fail_count"`
	Errors       []string `json:"errors"`
}

/*
failure turns refused recipients into a mail error: a 5xx reply will
never be accepted, anything else may be.
*/
func (a injectAnswer) failure() error {
	detail := "no recipient accepted"
	if len(a.Errors) > 0 {
		detail = firstLine(a.Errors[0])
	}

	if permanentReply(detail) {
		return fmt.Errorf("postshiba send: %s: %w", detail, fmail.ErrPermanent)
	}

	return fmt.Errorf("postshiba send: %s: %w", detail, fmail.ErrTemporary)
}

/*
permanentReply reports whether a refusal, "address: 550 reason", carries
a 5xx SMTP code.
*/
func permanentReply(detail string) bool {
	_, reply, found := strings.Cut(detail, ": ")
	if !found {
		reply = detail
	}

	return strings.HasPrefix(strings.TrimSpace(reply), "5")
}

/*
basic returns the credential for HTTP Basic authentication.
*/
func basic(username, password string) string {
	return base64.StdEncoding.EncodeToString([]byte(username + ":" + password))
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")

	return strings.TrimSpace(line)
}

/*
Missing names the required settings left empty.
*/
func (m *Mailer) Missing() []string {
	var missing []string
	if m.opts.Username == "" {
		missing = append(missing, "username")
	}

	if m.opts.Password == "" {
		missing = append(missing, "password")
	}

	return missing
}

/*
Domains returns the domain manager, built from the API key and team.
*/
func (m *Mailer) Domains() (fmail.DomainManager, error) {
	if m.opts.APIKey == "" || m.opts.TeamID == "" {
		return nil, fmt.Errorf("postshiba: no api_key or team_id: %w", fmail.ErrDomainsUnsupported)
	}

	return NewDomains(m.client, m.opts.APIEndpoint, m.opts.APIKey, m.opts.TeamID), nil
}

/*
Events returns the events webhook reader, when the secret is set.
*/
func (m *Mailer) Events() (fmail.EventReceiver, bool) {
	if m.opts.EventsSecret == "" {
		return nil, false
	}

	return NewEvents(m.clock, m.opts.EventsSecret), true
}
