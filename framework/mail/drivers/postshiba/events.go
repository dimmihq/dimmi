/*
|--------------------------------------------------------------------------
| PostShiba Delivery Events
|--------------------------------------------------------------------------
|
| PostShiba posts each event as a one-item array in SendGrid's event
| format, signed with an HMAC of the timestamp and the exact body. The
| signature is checked before anything is parsed, and a timestamp far
| from now is refused, so a captured post cannot be replayed later.
|
| A hard bounce stops mail to the address for good and a refused message
| for a while. A message PostShiba dropped because the address is on its
| suppression list counts as a hard bounce, which keeps both lists the
| same. A spam report is a complaint. Every other event, delivered,
| deferred or processed, carries nothing to act on. The test event the
| dashboard sends is accepted and ignored.
|
*/

package postshiba

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/mail"
)

/*
signatureWindow is how far a signature's timestamp may be from now.
*/
const signatureWindow = 5 * time.Minute

/*
maxEventBytes caps an events post; PostShiba sends one event at a time.
*/
const maxEventBytes = 1 << 20

/*
Events reads PostShiba's delivery webhook.
*/
type Events struct {
	clock  clock.Clock
	secret string
}

/*
NewEvents returns a reader checking posts with the endpoint's secret.
*/
func NewEvents(clk clock.Clock, secret string) *Events {
	return &Events{clock: clk, secret: secret}
}

/*
MaxEventBytes returns the largest post taken.
*/
func (e *Events) MaxEventBytes() int64 {
	return maxEventBytes
}

/*
ReceiveEvents checks the post's signature and returns its bounces and
complaints.
*/
func (e *Events) ReceiveEvents(_ context.Context, header http.Header, body []byte) ([]mail.DeliveryEvent, error) {
	if err := Verify(e.clock.Now(), e.secret, header, body); err != nil {
		return nil, err
	}

	if header.Get("X-Capsule-Test") == "1" {
		return nil, nil
	}

	var posted []event
	if err := json.Unmarshal(body, &posted); err != nil {
		return nil, fmt.Errorf("%w: body is not an event list", mail.ErrEventsRejected)
	}

	var out []mail.DeliveryEvent
	for _, ev := range posted {
		if found, ok := ev.delivery(); ok {
			out = append(out, found)
		}
	}

	return out, nil
}

/*
Verify checks a post's signature, made with the secret over the
timestamp and the body, and refuses one signed too far from now.
*/
func Verify(now time.Time, secret string, header http.Header, body []byte) error {
	timestamp := header.Get("X-Capsule-Timestamp")

	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return fmt.Errorf("%w: post is not signed", mail.ErrEventsRejected)
	}

	age := now.Sub(time.Unix(seconds, 0))
	if age > signatureWindow || age < -signatureWindow {
		return fmt.Errorf("%w: signature outside its window", mail.ErrEventsRejected)
	}

	given, err := hex.DecodeString(strings.TrimPrefix(header.Get("X-Capsule-Signature"), "sha256="))
	if err != nil || !hmac.Equal(given, sum(secret, timestamp, body)) {
		return fmt.Errorf("%w: bad signature", mail.ErrEventsRejected)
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
event is one PostShiba event. SMTPID is the message's Message-ID header
in angle brackets, the id a sent message is known by here.
*/
type event struct {
	Event     string `json:"event"`
	Email     string `json:"email"`
	Type      string `json:"type"`
	Reason    string `json:"reason"`
	Response  string `json:"response"`
	Status    string `json:"status"`
	SMTPID    string `json:"smtp-id"` //nolint:tagliatelle // PostShiba names the field so
	MessageID string `json:"sg_message_id"`
	Test      bool   `json:"test"`
}

/*
delivery turns the event into a bounce or a complaint, and false for an
event that carries neither.
*/
func (ev event) delivery() (mail.DeliveryEvent, bool) {
	id := strings.Trim(strings.TrimSpace(ev.SMTPID), "<>")
	if ev.Test || id == "" || ev.Email == "" {
		return mail.DeliveryEvent{}, false
	}

	recipient := mail.EventRecipient{Address: ev.Email, Status: ev.Status, Diagnostic: cmpOr(ev.Reason, ev.Response)}
	out := mail.DeliveryEvent{MessageID: id, Recipients: []mail.EventRecipient{recipient}}

	switch ev.Event {
	case "bounce":
		out.Permanent = ev.Type == "bounce"
	case "dropped":
		if !strings.Contains(strings.ToLower(ev.Reason), "suppress") {
			return mail.DeliveryEvent{}, false
		}

		out.Permanent = true
	case "spamreport":
		out.Complaint = true
	default:
		return mail.DeliveryEvent{}, false
	}

	return out, true
}

func cmpOr(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}

	return ""
}
