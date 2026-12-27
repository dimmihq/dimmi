package user_test

import (
	"context"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/tests"
)

/*
ownerSettings are the first account a hosting platform asked for.
*/
func ownerSettings(email, password string) []string {
	return []string{
		"DIMMI_INSTALL__OWNER__EMAIL=" + email, "DIMMI_INSTALL__OWNER__PASSWORD=" + password,
		"DIMMI_INSTALL__OWNER__NAME=Ada Lovelace", "DIMMI_INSTALL__OWNER__WORKSPACE=Acme Labs",
	}
}

func TestInstallCommand(t *testing.T) {
	t.Parallel()

	t.Run("creates the first account from the settings, once", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t)
		emptyInstall(t, tc)

		env := append(ownerSettings("ada@example.com", "correct horse battery"),
			"DIMMI_DATABASE__DIRECT_URL="+tc.Database.URL)

		code, out := tc.CommandWith(env, "install")
		require.Equal(t, 0, code, out)
		assert.Contains(t, out, "Created ada@example.com, owner of Acme Labs.")
		tc.Table("users").AssertHas(testkit.Row{"email": "ada@example.com", "created_via": "setup"})
		signsIn(tc, "ada@example.com", "correct horse battery").AssertCreated()

		changed := append(ownerSettings("eve@example.com", "x"), "DIMMI_DATABASE__DIRECT_URL="+tc.Database.URL)
		code, out = tc.CommandWith(changed, "install")
		require.Equal(t, 0, code, out)
		assert.Contains(t, out, "has its first account already")
		tc.Table("users").AssertMissing(testkit.Row{"email": "eve@example.com"})
	})

	t.Run("creates no account without an email, and refuses one that could not sign in", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t)
		emptyInstall(t, tc)

		direct := "DIMMI_DATABASE__DIRECT_URL=" + tc.Database.URL

		code, out := tc.CommandWith([]string{direct}, "install")
		require.Equal(t, 0, code, out)
		assert.Contains(t, out, "No first account")

		code, out = tc.CommandWith(append(ownerSettings("ada@example.com", "short"), direct), "install")
		assert.Equal(t, 1, code)
		assert.Contains(t, out, "install.owner.password")

		code, out = tc.CommandWith(append(ownerSettings("ada", "correct horse battery"), direct), "install")
		assert.Equal(t, 1, code)
		assert.Contains(t, out, "install.owner.email")
	})

	t.Run("turns a bare server into an install whose app role cannot see every tenant", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t)

		adminURL := testkit.Env(t, "DATABASE_URL")
		name := testkit.UniqueName("t_")
		dropInstall(t, adminURL, name)

		appURL := addressOf(t, adminURL, name, url.UserPassword(name+"_app", "it's a password"))
		env := append(ownerSettings("ada@example.com", "correct horse battery"),
			"DIMMI_DATABASE__URL="+appURL, "DIMMI_DATABASE__DIRECT_URL=",
			"DIMMI_INSTALL__DATABASE_ADMIN_URL="+adminURL)

		code, out := tc.CommandWith(env, "install")
		require.Equal(t, 0, code, out)
		assert.Contains(t, out, "Created ada@example.com")

		conn, err := database.Open(t.Context(), database.Config{
			URL: appURL, MaxConns: 1, PoolMode: database.PoolModeSession,
		})
		require.NoError(t, err)

		defer conn.Close()

		var users, workspaces, owned int
		require.NoError(t, conn.QueryRow(t.Context(), "SELECT count(*) FROM users").Scan(&users))
		require.NoError(t, conn.QueryRow(t.Context(), "SELECT count(*) FROM workspace_members").Scan(&workspaces))
		require.NoError(t, conn.QueryRow(t.Context(),
			"SELECT count(*) FROM pg_tables WHERE schemaname = 'public' AND tableowner <> $1",
			name+"_owner").Scan(&owned))
		assert.Equal(t, 1, users)
		assert.Zero(t, workspaces, "row-level security hides every tenant's rows until one is named")
		assert.Zero(t, owned, "every table belongs to the owner role")

		code, out = tc.CommandWith(env, "install")
		require.Equal(t, 0, code, out)
		assert.Contains(t, out, "Applied 0 migration(s).")
	})
}

/*
dropInstall removes the database and roles an install made when the test
ends.
*/
func dropInstall(t *testing.T, adminURL, name string) {
	t.Helper()

	admin, err := database.Open(t.Context(), database.Config{
		URL: adminURL, MaxConns: 1, PoolMode: database.PoolModeSession,
	})
	require.NoError(t, err)

	testkit.Cleanup(t, func() {
		ctx := context.WithoutCancel(t.Context())
		for _, statement := range []string{
			"DROP DATABASE IF EXISTS " + name + " WITH (FORCE)", "DROP ROLE IF EXISTS " + name + "_app",
			"DROP ROLE IF EXISTS " + name + "_owner",
		} {
			_, _ = admin.Exec(ctx, statement)
		}

		admin.Close()
	})
}

/*
addressOf is the server's address with another database and user.
*/
func addressOf(t *testing.T, serverURL, name string, user *url.Userinfo) string {
	t.Helper()

	u, err := url.Parse(serverURL)
	require.NoError(t, err)

	u.Path = "/" + name
	u.User = user

	return u.String()
}
