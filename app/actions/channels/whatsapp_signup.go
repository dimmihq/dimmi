/*
|--------------------------------------------------------------------------
| Meta's Embedded Signup
|--------------------------------------------------------------------------
|
| What finishing Meta's Embedded Signup takes on the server, as Meta
| documents it for Tech Providers: the signup's code exchanged for a
| token of the customer's business, and the number registered on the
| Cloud API with a PIN of its own. The account and number come from the
| signup's session info and nowhere else; a refusal from Meta is an
| error with Meta's own words behind it.
|
| https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/onboarding-customers-as-a-tech-provider
|
*/

package channels

import (
	"context"
	"net/url"
	"strings"

	wadriver "github.com/dimmihq/dimmi/app/drivers/channel/whatsapp"
	"github.com/dimmihq/dimmi/app/exceptions"
)

/*
exchange swaps the signup's code for a token of the customer's business.
*/
func (w *WhatsApp) exchange(ctx context.Context, code string) (string, error) {
	if strings.TrimSpace(code) == "" {
		return "", exceptions.ErrWhatsAppSignupExpired
	}

	var out struct {
		AccessToken string `json:"access_token"`
	}

	query := url.Values{"client_id": {w.Service.AppID}, "client_secret": {w.Service.AppSecret}, "code": {code}}

	if err := w.graph("").Get(ctx, "oauth/access_token", query, &out); err != nil {
		return "", w.refusal(err, exceptions.ErrWhatsAppSignupExpired)
	}

	if out.AccessToken == "" {
		return "", exceptions.ErrWhatsAppSignupExpired
	}

	return out.AccessToken, nil
}

/*
register puts the number on the Cloud API with the PIN of its two-step
verification. Meta answers a number already registered with success,
leaving its PIN as it was.
*/
func (w *WhatsApp) register(ctx context.Context, graph *wadriver.Graph, phoneID, pin string) error {
	err := graph.Post(ctx, phoneID+"/register", map[string]any{"messaging_product": "whatsapp", "pin": pin}, nil)
	if err != nil {
		return w.refusal(err, exceptions.ErrWhatsAppNumberNotRegistered)
	}

	return nil
}
