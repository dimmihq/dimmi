/*
|--------------------------------------------------------------------------
| Help Center Folder Resources
|--------------------------------------------------------------------------
|
| How the folder of the team's site a help center answers in reads over
| the API: the address readers use, the address the team's site forwards
| it to, and where its check stands.
|
*/

package resources

import (
	"time"

	"github.com/dimmihq/dimmi/app/actions/helpcenters"
	"github.com/dimmihq/dimmi/app/models"
)

/*
HelpCenterSubfolder is the folder of the team's site a help center
answers in.
*/
type HelpCenterSubfolder struct {
	Object        string     `json:"object"`
	HelpCenterID  string     `json:"help_center_id"`
	URL           string     `json:"url"`
	Hostname      string     `json:"hostname"`
	Path          string     `json:"path"`
	ForwardTo     string     `json:"forward_to"`
	Status        string     `json:"status"`
	FailureReason *string    `json:"failure_reason"`
	LastCheckedAt *time.Time `json:"last_checked_at"`
	NextCheckAt   *time.Time `json:"next_check_at"`
	VerifiedAt    *time.Time `json:"verified_at"`
	CreatedAt     time.Time  `json:"created_at"`
}

/*
NewHelpCenterSubfolder shapes a help center's folder.
*/
func NewHelpCenterSubfolder(f helpcenters.Subfolder) HelpCenterSubfolder {
	return HelpCenterSubfolder{
		Object:       "help_center_subfolder",
		HelpCenterID: models.PublicID(models.PrefixHelpCenter, f.HelpCenterID), URL: f.URL, Hostname: f.Hostname,
		Path: f.Path, ForwardTo: f.ForwardTo, Status: f.Status, FailureReason: f.FailureReason,
		LastCheckedAt: f.LastCheckedAt, NextCheckAt: f.NextCheckAt, VerifiedAt: f.VerifiedAt, CreatedAt: f.CreatedAt,
	}
}
