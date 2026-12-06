/*
|--------------------------------------------------------------------------
| WhatsApp Business App Replies
|--------------------------------------------------------------------------
|
| A number shared with the WhatsApp Business app still answers from the
| phone. Each reply typed there arrives as an echo, written to the
| customer, and joins the customer's conversation as the team's reply:
| already delivered, it answers the conversation and stops the agent.
|
| An echo of a reply this install sent is already in the conversation
| and is skipped. An echo outside any conversation starts none, and an
| echo never reopens the customer's 24-hour window: only the customer
| writing does that.
|
*/

package channels

import (
	"context"
	"errors"
	"fmt"

	"github.com/dimmihq/dimmi/framework/database"

	"github.com/dimmihq/dimmi/app/actions/conversations"
	"github.com/dimmihq/dimmi/app/contracts"
	wadriver "github.com/dimmihq/dimmi/app/drivers/channel/whatsapp"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/models"
)

/*
businessAppName names the business's replies typed on the phone.
*/
const businessAppName = "WhatsApp Business app"

/*
echo hands a reply the business typed on the WhatsApp Business app to
the inbox, reporting false for one it has no use for.
*/
func (w *WhatsApp) echo(ctx context.Context, conn models.ChannelConnection, m wadriver.Message) (bool, error) {
	if m.ID == "" || m.Type == "reaction" || m.Type == "system" || m.Type == "ephemeral" || album(m) {
		return false, nil
	}

	if w.sentByUs(ctx, conn, m.ID) {
		return false, nil
	}

	key, err := w.customerThread(ctx, conn, m)
	if key == "" || err != nil {
		return false, err
	}

	body, files, err := w.content(ctx, conn, m, "The business")
	if err != nil {
		return false, err
	}

	msg := contracts.InboundMessage{
		ConnectionID: conn.ID, DedupeKey: wadriver.DedupeKey(m.ID), ExternalThreadKey: key,
		Body: body, BodyFormat: enums.BodyFormatMarkdown, Attachments: files,
		ChannelMessageID: m.ID, SentAt: m.SentAt(w.Clock.Now()),
		FromWorkspace: true, FromMemberName: businessAppName, Echo: &contracts.EchoAuthor{Business: true},
		Metadata: map[string]any{"type": m.Type, "business_app": true},
	}

	if m.Context != nil && m.Context.ID != "" {
		msg.ReplyToChannelMessageID = m.Context.ID
	}

	_, err = w.Receiver.ReceiveInboundMessage(ctx, msg)
	if errors.Is(err, conversations.ErrEchoWithoutConversation) || errors.Is(err, conversations.ErrConnectionGone) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("receive whatsapp echo: %w", err)
	}

	return true, nil
}

/*
sentByUs reports whether the message is a reply this install sent,
which the conversation already holds.
*/
func (w *WhatsApp) sentByUs(ctx context.Context, conn models.ChannelConnection, messageID string) bool {
	found := false

	_ = w.read(ctx, func(q *models.Queries) error {
		_, err := q.FindChannelMessageRef(ctx, models.FindChannelMessageRefParams{
			WorkspaceID: conn.WorkspaceID, ChannelConnectionID: conn.ID, ExternalMessageID: messageID,
		})
		found = err == nil

		return nil
	})

	return found
}

/*
customerThread is the thread of the customer the echo was written to.
A customer's thread is keyed by their user id when WhatsApp sent one,
so an echo naming only their phone finds their user id on the contact
holding that phone.
*/
func (w *WhatsApp) customerThread(ctx context.Context, conn models.ChannelConnection, m wadriver.Message) (
	string, error,
) {
	userID := m.ToUserID
	if userID != "" || m.To == "" {
		return wadriver.ThreadKey(userID, m.To), nil
	}

	err := w.read(ctx, func(q *models.Queries) error {
		contact, err := q.FindContactByIdentity(ctx, models.FindContactByIdentityParams{
			WorkspaceID: conn.WorkspaceID, Type: string(enums.IdentityTypePhone), Value: wadriver.PhoneOf(m.To),
		})
		if errors.Is(err, database.ErrNotFound) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("find whatsapp customer: %w", err)
		}

		identities, err := q.ListContactIdentities(ctx, models.ListContactIdentitiesParams{
			WorkspaceID: conn.WorkspaceID, ContactID: contact.ID,
		})
		if err != nil {
			return fmt.Errorf("list whatsapp customer identities: %w", err)
		}

		for _, identity := range identities {
			if identity.Type == string(enums.IdentityTypeWhatsAppUser) {
				userID = identity.Value
			}
		}

		return nil
	})

	return wadriver.ThreadKey(userID, m.To), err
}
