package channels_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	wadriver "github.com/dimmihq/dimmi/app/drivers/channel/whatsapp"
	"github.com/dimmihq/dimmi/app/models"
)

/*
phoneAppReply is a reply the business typed on the WhatsApp Business
app to the customer's phone, as Meta echoes it.
*/
func phoneAppReply(id, to, text string, at time.Time) map[string]any {
	return map[string]any{"message_echoes": []any{map[string]any{
		"from": "15550001111", "to": to, "id": id, "type": "text",
		"timestamp": formatUnix(at), "text": map[string]any{"body": text},
	}}}
}

func TestWhatsAppBusinessAppReplies(t *testing.T) {
	t.Parallel()

	t.Run("a reply typed on the WhatsApp Business app joins the conversation as the team's", func(t *testing.T) {
		t.Parallel()
		wc := newWhatsAppCase(t)
		wc.deliverWA(customerText("Where is my order?", wc.Clock.Now()))
		conv := wc.conversations()[0]
		convID := models.PublicID(models.PrefixConversation, conv.ID)

		wc.Clock.Travel(23 * time.Hour)
		echo := phoneAppReply("wamid.PHONE1", waCustomer, "It ships *today*.", wc.Clock.Now())
		wc.deliverField(wadriver.FieldEchoes, echo).AssertOK()
		wc.deliverField(wadriver.FieldEchoes, phoneAppReply("wamid.PHONE1", waCustomer, "It ships *today*.",
			wc.Clock.Now()))

		require.Len(t, wc.conversations(), 1)
		msgs := replies(wc.messages(conv))
		require.Len(t, msgs, 2, "the echo lands once")
		assert.Equal(t, "It ships **today**.", body(msgs[1]))
		assert.Equal(t, "member", msgs[1].AuthorType)
		assert.Nil(t, msgs[1].AuthorID)
		require.NotNil(t, msgs[1].DeliveryStatus)
		assert.Equal(t, "sent", *msgs[1].DeliveryStatus)
		assert.Empty(t, wc.graph.sends(), "the reply is never sent again")

		timeline := wc.ActingAsOwner().GetJSON("/api/v1/conversations/" + convID + "/messages").AssertOK()
		assert.Contains(t, string(timeline.Body), `"WhatsApp Business app"`)

		wc.Clock.Travel(2 * time.Hour)
		state := wc.ActingAsOwner().GetJSON("/api/v1/conversations/" + convID + "/whatsapp").AssertOK()
		assert.Equal(t, "false", state.String("data.window.open"), "only the customer reopens the window")
	})

	t.Run("an echo of a reply dimmi sent is skipped", func(t *testing.T) {
		t.Parallel()
		wc := newWhatsAppCase(t)
		wc.deliverWA(customerText("hello", wc.Clock.Now()))
		conv := wc.conversations()[0]
		convID := models.PublicID(models.PrefixConversation, conv.ID)

		wc.ActingAsOwner().PostJSON("/api/v1/conversations/"+convID+"/replies", map[string]any{
			"body": "Checking now.",
		}).AssertCreated()
		wc.Drain()
		require.Len(t, wc.graph.sends(), 1)

		wc.deliverField(wadriver.FieldEchoes, phoneAppReply("wamid.OUT1", waCustomer, "Checking now.", wc.Clock.Now()))

		assert.Len(t, replies(wc.messages(conv)), 2, "the echo of our own reply adds nothing")
	})

	t.Run("an echo outside any conversation is dropped", func(t *testing.T) {
		t.Parallel()
		wc := newWhatsAppCase(t)

		wc.deliverField(wadriver.FieldEchoes, phoneAppReply("wamid.PHONE2", "447700900999", "Hi there!",
			wc.Clock.Now())).AssertOK()

		assert.Empty(t, wc.conversations())
	})
}
