/*
|--------------------------------------------------------------------------
| Phone Push Relay
|--------------------------------------------------------------------------
|
| Where the dimmi app trades its phone's token for a push address, and
| where dimmi servers, self hosted ones too, post what they push there.
| It answers servers as any web push service does: 201 for a push taken,
| 404 for a phone that is gone, 429 when it is time to slow down. Nobody
| signs in. The address is the permission, as with a browser's.
|
*/

package web

import (
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"
	"time"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/log"

	"github.com/dimmihq/dimmi/app/integrations/phonepush"
)

/*
longestTTL is the longest a push is kept for a phone that is off.
*/
const longestTTL = 7 * 24 * time.Hour

/*
maxPhoneBody bounds what a phone sends to get its address.
*/
const maxPhoneBody = 4 << 10

/*
PhonePushController serves the relay. BaseURL is where its addresses
start.
*/
type PhonePushController struct {
	Relay   *phonepush.Relay
	BaseURL string
	Errors  interface {
		Render(w fhttp.ResponseWriter, r *fhttp.Request, err error)
	}
}

/*
Register answers a phone's token with its push address.
*/
func (c *PhonePushController) Register(w fhttp.ResponseWriter, r *fhttp.Request) {
	var in struct {
		Kind        string `json:"kind"`
		Token       string `json:"token"`
		Development bool   `json:"development"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, maxPhoneBody)).Decode(&in); err != nil {
		c.Errors.Render(w, r, phonepush.ErrToken)
		return
	}
	address, err := c.Relay.Address(phonepush.Phone{Kind: in.Kind, Token: in.Token, Development: in.Development})
	if err != nil {
		c.Errors.Render(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(fhttp.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"endpoint": strings.TrimRight(c.BaseURL, "/") + phonepush.Path + address,
	})
}

/*
Send passes a push on to its phone.
*/
func (c *PhonePushController) Send(w fhttp.ResponseWriter, r *fhttp.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, phonepush.MaxBody+1))
	if err != nil || len(body) == 0 || r.Header.Get("Content-Encoding") != "aes128gcm" {
		w.WriteHeader(fhttp.StatusBadRequest)
		return
	}
	if len(body) > phonepush.MaxBody {
		w.WriteHeader(fhttp.StatusRequestEntityTooLarge)
		return
	}
	seconds, _ := strconv.Atoi(r.Header.Get("TTL"))
	err = c.Relay.Send(r.Context(), r.PathValue("address"), phonepush.Push{
		Body: body, TTL: min(max(time.Duration(seconds)*time.Second, 0), longestTTL),
		Topic: topicOf(r),
	})
	switch {
	case err == nil:
		w.WriteHeader(fhttp.StatusCreated)
	case errors.Is(err, phonepush.ErrGone):
		w.WriteHeader(fhttp.StatusNotFound)
	case errors.Is(err, phonepush.ErrBusy):
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(fhttp.StatusTooManyRequests)
	default:
		log.From(r.Context()).ErrorContext(r.Context(), "pass push to phone", log.Err(err))
		w.WriteHeader(fhttp.StatusBadGateway)
	}
}

/*
topicOf is the push's topic, at most the 32 characters web push allows.
*/
func topicOf(r *fhttp.Request) string {
	topic := r.Header.Get("Topic")
	if len(topic) > 32 {
		return ""
	}
	return topic
}
