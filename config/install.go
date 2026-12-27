/*
|--------------------------------------------------------------------------
| Install Settings
|--------------------------------------------------------------------------
|
| Hosting platforms that start dimmi from a template ask for a few values
| and give nobody a terminal, so the person who will own the install is
| read from here. Only an install without any account looks at them:
| changing them later neither adds an account nor resets a password.
|
*/

package config

/*
InstallConfig describes who the install command creates on an empty
install.
*/
type InstallConfig struct {
	Owner InstallOwnerConfig `koanf:"owner"`
}

/*
InstallOwnerConfig is the first account: the email and password it signs
in with, the person's name, and the workspace it owns. Without an email
no account is created.
*/
type InstallOwnerConfig struct {
	Email     string `koanf:"email"`
	Password  string `koanf:"password"               secret:"true"`
	Name      string `default:"Owner"                koanf:"name"`
	Workspace string `default:"My workspace"         koanf:"workspace"`
}
