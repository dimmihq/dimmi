/*
|--------------------------------------------------------------------------
| Conversation Ticket Resource
|--------------------------------------------------------------------------
|
| A list of conversations can name the customer ticket each one belongs
| to, enough to show it on the row and to open it.
|
*/

package resources

import (
	"github.com/dimmihq/dimmi/app/actions/tickets"
	"github.com/dimmihq/dimmi/app/models"
)

/*
ConversationTicket is the customer ticket of a conversation: its
reference, such as T-482, its title and where it stands.
*/
type ConversationTicket struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	Reference  string `json:"reference"`
	Title      string `json:"title"`
	StateGroup string `json:"state_group"`
}

/*
NewConversationTicket shapes the ticket as its conversation names it.
*/
func NewConversationTicket(t models.Ticket) ConversationTicket {
	return ConversationTicket{
		ID: models.PublicID(models.PrefixTicket, t.ID), Object: "ticket", Reference: tickets.Reference(t.Number),
		Title: t.Title, StateGroup: t.StateGroup,
	}
}
