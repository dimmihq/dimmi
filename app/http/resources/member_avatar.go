/*
|--------------------------------------------------------------------------
| Teammates' Pictures
|--------------------------------------------------------------------------
|
| Where a teammate's picture is: the one they uploaded, or else the
| Gravatar of their address, which the dashboard shows too, so a reply
| or an assignee carries the same face as the teammate's own menu. The
| address itself stays out of the response; only its hash is in the
| Gravatar link, and a missing Gravatar answers 404 so the initial shows.
|
*/

package resources

import (
	"encoding/hex"
	"strings"

	"github.com/dimmihq/dimmi/framework/hashing"

	"github.com/dimmihq/dimmi/app/models"
)

/*
gravatarSize is the side in pixels the Gravatar is asked for, enough for
the largest avatar a teammate is shown at.
*/
const gravatarSize = "72"

/*
memberAvatar returns the address of a teammate's picture, or nil for a
deleted account or one without an address.
*/
func memberAvatar(u models.User) *string {
	if uploaded := u.AvatarURL(); uploaded != nil {
		return uploaded
	}

	email := strings.ToLower(strings.TrimSpace(u.Email))
	if u.IsDeleted() || email == "" {
		return nil
	}

	url := "https://gravatar.com/avatar/" + hex.EncodeToString(hashing.SHA256([]byte(email))) + "?d=404&s=" + gravatarSize

	return &url
}
