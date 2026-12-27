/*
|--------------------------------------------------------------------------
| Cards
|--------------------------------------------------------------------------
|
| Claude, ChatGPT and any client that speaks MCP Apps can show a tool's
| result as a card in the conversation: the inbox as a list, a report as
| numbers and lines, a draft with a button to publish it. One page draws
| them all from the same structured result programs read. It loads
| nothing from anywhere, and what it does goes through the same tools,
| so a card can do no more than the person who sees it. A client that
| shows no cards loses nothing: the text says it all.
|
*/

package mcpserver

import (
	"context"
	_ "embed"
	"fmt"
	"slices"
	"strings"

	"github.com/dimmihq/dimmi/framework/mcp"
)

/*
cardURI is where clients read the page. Plugin stores keep the address
they reviewed, so a page that no longer fits old results gets a new one.
*/
const cardURI = "ui://dimmi/card/v1.html"

/*
cardType is the type clients know a card's page by.
*/
const cardType = "text/html;profile=mcp-app"

/*
cardPage is the page that draws every card.
*/
//go:embed card.html
var cardPage string

/*
CardFontPath is where the cards' page loads dimmi's typeface from: the
sandbox a client shows it in reaches no other file of the app.
*/
const CardFontPath = "/mcp/inter.woff2"

/*
CardFont is that typeface, Inter, under the license beside it.
*/
//go:embed fonts/inter-latin.woff2
var CardFont []byte

/*
cardTools names the tools whose results show as a card: those a person
reads at a glance, decides on, or looks over before going on.
*/
func cardTools() []string {
	return []string{
		"dimmi_list_conversations", "dimmi_reply_to_conversation", "dimmi_get_report_by_name",
		"dimmi_list_operator_suggestions", "dimmi_apply_operator_suggestion",
		"dimmi_save_article", "dimmi_save_changelog_entry", "dimmi_publish_content", "dimmi_unpublish_content",
		"dimmi_send_broadcast",
	}
}

/*
view is the address of the card that shows a tool's results, empty for a
tool without one.
*/
func (s *Selection) view(tool string) string {
	if slices.Contains(s.Cards, tool) {
		return cardURI
	}

	return ""
}

/*
addCards registers the page the cards are drawn by, which opens records
in the dashboard at url.
*/
func (s *Selection) addCards(server *mcp.Server, url string) error {
	if s == nil || len(s.Cards) == 0 {
		return nil
	}

	url = strings.TrimRight(url, "/")
	page := strings.NewReplacer("__DIMMI_URL__", url, "__DIMMI_FONT__", CardFontPath).Replace(cardPage)
	none, own := []string{}, []string{url}

	err := mcp.Resource(server, mcp.ResourceDef{
		URI: cardURI, Name: "dimmi-card", Title: "dimmi card", MIMEType: cardType,
		Description: "Shows a tool's result as a card in clients that render MCP Apps.",
		Meta: map[string]any{
			"ui": map[string]any{
				"prefersBorder": true,
				"csp":           map[string]any{"connectDomains": none, "resourceDomains": own},
			},
			"openai/widgetDomain": url,
			"openai/widgetCSP": map[string]any{
				"connect_domains": none, "resource_domains": own, "redirect_domains": own,
			},
			"openai/widgetDescription": "A card with the result of the dimmi tool. Do not repeat what it shows; " +
				"add only what the person needs next.",
		},
	}, func(context.Context, map[string]string) (string, error) { return page, nil })
	if err != nil {
		return fmt.Errorf("register card: %w", err)
	}

	return nil
}
