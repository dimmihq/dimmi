package database_test

import (
	"context"
	"net/url"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/testkit"
)

/*
provisionURL is the server's address for a user and database, and drops
what provisioning made for it when the test ends.
*/
func provisionURL(t *testing.T, name, password string) string {
	t.Helper()

	serverURL := testkit.Env(t, "DATABASE_URL")
	admin, err := pgx.Connect(t.Context(), serverURL)
	require.NoError(t, err)

	testkit.Cleanup(t, func() {
		ctx := context.WithoutCancel(t.Context())
		_, _ = admin.Exec(ctx, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
		_, _ = admin.Exec(ctx, "DROP ROLE IF EXISTS "+name+"_app")
		_, _ = admin.Exec(ctx, "DROP ROLE IF EXISTS "+name+"_owner")
		_ = admin.Close(ctx)
	})

	u, err := url.Parse(serverURL)
	require.NoError(t, err)

	u.User = url.UserPassword(name+"_app", password)
	u.Path = "/" + name

	return u.String()
}

func execOn(t *testing.T, address, statement string) error {
	t.Helper()

	conn, err := pgx.Connect(t.Context(), address)
	if err != nil {
		return err
	}

	defer func() { _ = conn.Close(context.WithoutCancel(t.Context())) }()

	_, err = conn.Exec(t.Context(), statement)

	return err
}

func TestProvision(t *testing.T) {
	t.Parallel()

	t.Run("lets the owner create tables and the application only use them", func(t *testing.T) {
		t.Parallel()

		name := testkit.UniqueName("t_")
		appURL := provisionURL(t, name, "p'w%I")
		provision := database.Provision{
			AdminURL: testkit.Env(t, "DATABASE_URL"), AppURL: appURL, Extensions: []string{"vector"},
		}

		ownerURL, err := provision.Run(t.Context())
		require.NoError(t, err)
		require.NoError(t, execOn(t, ownerURL, "CREATE EXTENSION citext; CREATE TABLE notes (id int, v vector(2))"))

		require.NoError(t, execOn(t, appURL, "INSERT INTO notes (id) VALUES (1)"))
		require.Error(t, execOn(t, appURL, "CREATE TABLE other (id int)"))
		require.Error(t, execOn(t, appURL, "DROP TABLE notes"))
		require.Error(t, execOn(t, appURL, "SET ROLE "+name+"_owner"))
	})

	t.Run("runs again without harm and takes a new password", func(t *testing.T) {
		t.Parallel()

		name := testkit.UniqueName("t_")
		provision := database.Provision{
			AdminURL: testkit.Env(t, "DATABASE_URL"), AppURL: provisionURL(t, name, "first"),
		}

		_, err := provision.Run(t.Context())
		require.NoError(t, err)

		provision.AppURL = provisionURL(t, name, "second")
		_, err = provision.Run(t.Context())
		require.NoError(t, err)
		require.NoError(t, execOn(t, provision.AppURL, "SELECT 1"))
	})

	t.Run("refuses an application role that row-level security would not hold back", func(t *testing.T) {
		t.Parallel()

		adminURL := testkit.Env(t, "DATABASE_URL")
		name := testkit.UniqueName("t_")
		appURL := provisionURL(t, name, "pw")
		require.NoError(t, execOn(t, adminURL, "CREATE ROLE "+name+"_app LOGIN BYPASSRLS"))

		for _, address := range []string{adminURL, appURL, "postgres://app@localhost/db", "://"} {
			_, err := database.Provision{AdminURL: adminURL, AppURL: address}.Run(t.Context())
			assert.ErrorIs(t, err, database.ErrProvision, address)
		}
	})
}
