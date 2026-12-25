/*
|--------------------------------------------------------------------------
| Help Center Folder Requests
|--------------------------------------------------------------------------
|
| The input of naming the folder of the team's own site a help center
| answers in.
|
*/

package requests

/*
StoreHelpCenterSubfolderRequest is the input of PATCH
/help-centers/{help_center}/subfolder.
*/
type StoreHelpCenterSubfolderRequest struct {
	HelpCenter string `path:"help_center"`
	Body       struct {
		URL string `json:"url" minLength:"4" maxLength:"400"`
	}
}
