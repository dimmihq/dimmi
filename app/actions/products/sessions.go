package products

import (
	"context"
	"fmt"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/encryption"

	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/models"
)

/*
SealSession and OpenSession keep what a visit was signed in with.
*/
func SealSession(ctx context.Context, keys *encryption.Keys, row models.ProductConnection, in browser.Storage,
) (encryption.Sealed, error) {
	sealed, err := encryption.Seal(ctx, keys, slot(row, "session_encrypted"), in)
	if err != nil {
		return nil, fmt.Errorf("seal product session: %w", err)
	}

	return sealed, nil
}

/*
OpenSession opens what the last visit was signed in with, empty when it
kept nothing.
*/
func OpenSession(ctx context.Context, keys *encryption.Keys, row models.ProductConnection) (browser.Storage, error) {
	if len(row.SessionEncrypted) == 0 {
		return browser.Storage{}, nil
	}

	out, err := encryption.Open[browser.Storage](ctx, keys, row.SessionEncrypted, slot(row, "session_encrypted").AAD)
	if err != nil {
		return browser.Storage{}, fmt.Errorf("open product session: %w", err)
	}

	return out, nil
}

/*
SignedIn keeps what a visit signed in with, so the next one starts
there.
*/
func (c *Connections) SignedIn(ctx context.Context, row models.ProductConnection, in browser.Storage) error {
	sealed, err := SealSession(ctx, c.Keys, row, in)
	if err != nil {
		return err
	}

	now := c.Clock.Now()

	return c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		return models.New(tx).RecordProductSignIn(ctx, models.RecordProductSignInParams{
			WorkspaceID: row.WorkspaceID, ID: row.ID, SessionEncrypted: sealed, Now: now,
		})
	})
}

/*
SignInFailed notes why a visit could not sign in, for the settings page.
*/
func (c *Connections) SignInFailed(ctx context.Context, row models.ProductConnection, why string) error {
	return c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		return models.New(tx).RecordProductSignInFailure(ctx, models.RecordProductSignInFailureParams{
			WorkspaceID: row.WorkspaceID, ID: row.ID, LastError: &why, Now: c.Clock.Now(),
		})
	})
}
