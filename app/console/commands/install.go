/*
|--------------------------------------------------------------------------
| Install
|--------------------------------------------------------------------------
|
| The product's own part of dimmi install: the first account and its
| workspace, from the install.owner settings. Naming the owner before the
| server is reachable means nobody who finds the address first can claim
| it. The command runs on every deploy, so once anyone has an account the
| settings are left unread.
|
*/

package commands

import (
	"context"
	"errors"
	"fmt"

	"github.com/dimmihq/dimmi/framework/console"
	"github.com/dimmihq/dimmi/framework/foundation"
	"github.com/dimmihq/dimmi/framework/mail"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/actions/users"
	"github.com/dimmihq/dimmi/app/auth"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
ErrOwnerEmail means install.owner.email is not an email address.
*/
var ErrOwnerEmail = errors.New("install.owner.email is not an email address")

/*
Install returns the product's part of the install command.
*/
func Install(a *app.App) foundation.InstallFunc {
	return func(ctx context.Context, _ *foundation.Application, out *console.Output) error {
		count, err := models.New(a.DB).CountLiveUsers(ctx)
		if err != nil {
			return fmt.Errorf("count users: %w", err)
		}

		if count > 0 {
			out.Info("This server has its first account already.")

			return nil
		}

		if a.Config.Install.Owner.Email == "" {
			out.Warn("No first account: set DIMMI_INSTALL__OWNER__EMAIL and _PASSWORD, or run user:create.")

			return nil
		}

		return createOwner(ctx, a, out)
	}
}

/*
createOwner creates the account the settings describe, unless another
way of creating the first one won meanwhile.
*/
func createOwner(ctx context.Context, a *app.App, out *console.Output) error {
	owner := a.Config.Install.Owner

	if address, err := mail.ParseAddress(owner.Email); err != nil || address.Email != owner.Email {
		return fmt.Errorf("%w: %q", ErrOwnerEmail, owner.Email)
	}

	if len([]rune(owner.Password)) < a.Config.Auth.Passwords.MinLength {
		return fmt.Errorf("install.owner.password: %w", exceptions.ErrPasswordTooShort)
	}

	hash, err := a.Hash.Make(ctx, owner.Password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	first, err := a.Actions.CreateFirstUser.Handle(ctx, users.CreateFirstUserInput{
		Name: owner.Name, Email: owner.Email, PasswordHash: &hash, WorkspaceName: owner.Workspace,
		Via: auth.MethodSetup,
	})
	if errors.Is(err, exceptions.ErrSetupCompleted) {
		return nil
	}

	if err != nil {
		return err
	}

	out.Info("Created %s, owner of %s.", first.User.Email, first.Workspace.Workspace.Name)

	return nil
}
