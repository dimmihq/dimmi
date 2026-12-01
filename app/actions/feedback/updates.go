/*
|--------------------------------------------------------------------------
| Stopping Feature Request Updates
|--------------------------------------------------------------------------
|
| Every mail that tells someone a request moved carries a link that
| stops those mails for the workspace. The link names the contact and
| a keyed hash of the workspace, the contact and the address it went
| to, so it stops working when the address changes. Opening it changes
| nothing; a POST, from the page's button or a mail app's one-click
| unsubscribe, suppresses the address for feature request updates.
|
*/

package feedback

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/fault"
	"github.com/dimmihq/dimmi/framework/hashing"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/models"
)

/*
ErrUpdatesLinkInvalid is a link to stop updates that names no contact
of the workspace, or whose hash does not match.
*/
var ErrUpdatesLinkInvalid = fault.New(fault.NotFound, "feedback_updates_link_invalid",
	"This link no longer works.")

/*
UpdatesLinkRequest is a link to stop updates as it came back.
*/
type UpdatesLinkRequest struct {
	Center  models.HelpCenter
	Contact ids.UUID
	Token   string
}

/*
UpdatesLink is where the contact stops feature request updates from the
help center's workspace, for the address the mail goes to.
*/
func (p *Posts) UpdatesLink(h models.HelpCenter, contact ids.UUID, email string) string {
	return p.Addresses.Root(h) + "/feedback/updates/" + contact.String() + "/" +
		p.updatesToken(h.WorkspaceID, contact, email)
}

/*
updatesToken is the keyed hash a link to stop updates carries.
*/
func (p *Posts) updatesToken(workspace, contact ids.UUID, email string) string {
	message := "feedback-updates|" + workspace.String() + "|" + contact.String() + "|" + strings.ToLower(email)
	return base64.RawURLEncoding.EncodeToString(hashing.HMAC(p.Key, []byte(message)))[:32]
}

/*
CheckUpdatesLink returns the address a link to stop updates is for,
when the link is still good.
*/
func (p *Posts) CheckUpdatesLink(ctx context.Context, in UpdatesLinkRequest) (string, error) {
	var email string
	err := p.DB.Transaction(tenancy.With(ctx, in.Center.WorkspaceID.String()),
		func(ctx context.Context, tx *database.Tx) error {
			var err error
			email, err = p.updatesAddress(ctx, models.New(tx), in)
			return err
		})
	return email, err
}

/*
StopUpdates suppresses feature request updates to the address a link
names, in the workspace. Stopping them again changes nothing.
*/
func (p *Posts) StopUpdates(ctx context.Context, in UpdatesLinkRequest, source string) (string, error) {
	var email string
	err := p.DB.Transaction(tenancy.With(ctx, in.Center.WorkspaceID.String()),
		func(ctx context.Context, tx *database.Tx) error {
			q := models.New(tx)
			var err error
			if email, err = p.updatesAddress(ctx, q, in); err != nil {
				return err
			}
			err = q.SuppressEmail(ctx, models.SuppressEmailParams{
				WorkspaceID: in.Center.WorkspaceID, Email: email,
				Reason: string(enums.EmailSuppressionReasonUnsubscribed),
				Scope:  string(enums.EmailSuppressionScopeFeedback), Source: source,
				Details: []byte(`{"contact_id":"` + in.Contact.String() + `"}`), Now: p.Clock.Now(),
			})
			if err != nil {
				return fmt.Errorf("stop feature request updates: %w", err)
			}
			return nil
		})
	return email, err
}

/*
updatesAddress finds the contact a link names and checks its hash
against the contact's address.
*/
func (p *Posts) updatesAddress(ctx context.Context, q *models.Queries, in UpdatesLinkRequest) (string, error) {
	c, err := q.FindContact(ctx, models.FindContactParams{WorkspaceID: in.Center.WorkspaceID, ID: in.Contact})
	if errors.Is(err, database.ErrNotFound) {
		return "", ErrUpdatesLinkInvalid
	}
	if err != nil {
		return "", fmt.Errorf("find contact: %w", err)
	}
	if c.Email == nil || len(p.Key) == 0 ||
		!hashing.Equal([]byte(p.updatesToken(c.WorkspaceID, c.ID, *c.Email)), []byte(in.Token)) {
		return "", ErrUpdatesLinkInvalid
	}
	return *c.Email, nil
}
