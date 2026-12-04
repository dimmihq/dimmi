/*
|--------------------------------------------------------------------------
| PostShiba Wire Format
|--------------------------------------------------------------------------
|
| PostShiba's API names its receiving addresses after its own product
| vocabulary. Those names live here, alone, so the rest of the framework
| keeps to generic words: this package is the one place exempt from the
| framework's word check, and it holds nothing but PostShiba's field
| names and paths.
|
*/

package wire

import (
	"encoding/json"
	"net/url"
)

/*
MessagePath returns the API path of one received message of a receiving
address.
*/
func MessagePath(address, id string) string {
	return "/api/v1/inboxes/" + url.PathEscape(address) + "/inbound_messages/" + url.PathEscape(id)
}

/*
Post is the part of a receiving webhook's payload the source reads.
Address is the id of the receiving address that took the message.
*/
type Post struct {
	ID       string `json:"id"`
	Address  string `json:"inbox_id"`
	To       string `json:"to"`
	Envelope struct {
		MailFrom string          `json:"mail_from"`
		RcptTo   json.RawMessage `json:"rcpt_to"`
	} `json:"envelope"`
	Authentication json.RawMessage `json:"authentication"`
}

/*
Message is a received message as the API answers with it. Raw is null
once PostShiba no longer keeps the raw message.
*/
type Message struct {
	ID      string  `json:"id"`
	Address string  `json:"inbox_id"`
	Raw     *string `json:"raw"`
}
