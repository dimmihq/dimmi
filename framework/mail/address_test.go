package mail_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/mail"
)

/*
signed is a mailable whose body ends with the sender's postal address.
*/
type signed struct{}

func (signed) Envelope() mail.Envelope { return mail.Envelope{Subject: "Hello"} }

func (signed) Content(ctx context.Context) (mail.Content, error) {
	return mail.Content{Text: "Hi.\n" + mail.PostalAddress(ctx)}, nil
}

func TestPostalAddress(t *testing.T) {
	t.Parallel()

	t.Run("puts the configured address in the context mail renders in", func(t *testing.T) {
		t.Parallel()
		m := mail.NewManager(mail.Config{
			AllowFakes: true, From: mail.Address{Email: "app@example.com"}, Address: "1 Main Street, Lagos",
		})
		fake := m.Fake()

		_, err := m.To(mail.Address{Email: "ana@example.com"}).Send(t.Context(), signed{})
		require.NoError(t, err)

		_, body, _ := sentTo(t, fake, "ana@example.com")
		assert.Equal(t, "Hi.\n1 Main Street, Lagos", body)
	})

	t.Run("is empty when the install names no address", func(t *testing.T) {
		t.Parallel()
		assert.Empty(t, mail.PostalAddress(t.Context()))
	})
}
