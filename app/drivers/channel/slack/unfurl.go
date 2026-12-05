/*
|--------------------------------------------------------------------------
| Link Previews
|--------------------------------------------------------------------------
|
| A dimmi link pasted in Slack is shown as a small card: what it is,
| where it stands, who holds it, the customer and when it last moved.
| The card is plain blocks, never rich text, which Slack refuses in a
| preview. A preview names the message it decorates by channel and
| timestamp, or, while the message is still being written, by the id
| Slack gave the preview.
|
*/

package slack

import (
	"context"
	"strings"

	"github.com/slack-go/slack"
)

/*
The sources of a link_shared event: a message posted, or one still
being written.
*/
const (
	UnfurlFromMessage  = "conversations_history"
	UnfurlFromComposer = "composer"
)

/*
SharedLink is one link a link_shared event names.
*/
type SharedLink struct {
	Domain string `json:"domain"`
	URL    string `json:"url"`
}

/*
LinkCard is what a preview says about the thing a link opens: a
conversation, a ticket or a customer.
*/
type LinkCard struct {
	Kind     string
	Title    string
	Status   string
	Assignee string
	Customer string
	Updated  string
}

/*
linkCardBlocks returns the card as blocks.
*/
func linkCardBlocks(url string, c LinkCard) []slack.Block {
	title := "*<" + url + "|" + shown(Truncate(c.Title, 150)) + ">*"
	if c.Kind != "" {
		title = c.Kind + " · " + title
	}

	var facts []string
	if c.Status != "" {
		facts = append(facts, "Status: "+shown(c.Status))
	}

	if c.Kind != "Customer" {
		facts = append(facts, "Assignee: "+shown(orNobody(c.Assignee)))
	}

	if c.Customer != "" {
		facts = append(facts, "Customer: "+shown(Truncate(c.Customer, 80)))
	}

	if c.Updated != "" {
		facts = append(facts, "Updated "+c.Updated)
	}

	blocks := []slack.Block{slack.NewSectionBlock(teamMarkup(title), nil, nil)}
	if len(facts) > 0 {
		blocks = append(blocks, slack.NewContextBlock("", teamMarkup(strings.Join(facts, " · "))))
	}

	return blocks
}

/*
Unfurl is the previews of one message's links: the message by channel
and timestamp, or the preview's id and source, and a card per link.
*/
type Unfurl struct {
	Channel  string
	TS       string
	UnfurlID string
	Source   string
	Cards    map[string]LinkCard
}

/*
Unfurl shows the previews.
*/
func (a *API) Unfurl(ctx context.Context, u Unfurl) error {
	unfurls := make(map[string]any, len(u.Cards))
	for url, card := range u.Cards {
		unfurls[url] = map[string]any{"blocks": linkCardBlocks(url, card)}
	}

	body := map[string]any{"unfurls": unfurls}
	if u.UnfurlID != "" {
		body["unfurl_id"], body["source"] = u.UnfurlID, u.Source
	} else {
		body["channel"], body["ts"] = u.Channel, u.TS
	}

	resp, err := a.http.New().WithToken(a.token).Post(ctx, a.base+"chat.unfurl", body)
	if err != nil {
		return MapError("chat.unfurl", err)
	}

	var answer struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}

	if err := resp.JSON(&answer); err != nil {
		return MapError("chat.unfurl", err)
	}

	if !answer.OK {
		return MapError("chat.unfurl", slack.SlackErrorResponse{Err: answer.Error})
	}

	return nil
}
