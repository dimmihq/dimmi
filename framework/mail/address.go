package mail

import "context"

/*
addressKey holds the sender's postal address in a mail's context.
*/
type addressKey struct{}

/*
PostalAddress returns the postal address of whoever sends the mail
being rendered, empty when the install names none. Mail views close
with it, as anti-spam law asks of commercial mail.
*/
func PostalAddress(ctx context.Context) string {
	address, _ := ctx.Value(addressKey{}).(string)

	return address
}
