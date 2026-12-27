/*
|--------------------------------------------------------------------------
| Provisioning
|--------------------------------------------------------------------------
|
| PostgreSQL skips row-level security for superusers and for the role
| that owns a table, so an application connected as either would see
| every tenant's rows. Servers handed out by hosting platforms come with
| one superuser and nothing else. Provisioning turns such a server into
| a safe one: a database whose tables belong to a role nobody signs in
| as, and an application role that may only read and write them.
|
| Every step looks before it changes anything, so provisioning runs again
| on every deploy without harm, and picks up a changed password.
|
*/

package database

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/jackc/pgx/v5"
)

/*
ErrProvision is wrapped by every reason a server cannot be provisioned
as asked.
*/
var ErrProvision = errors.New("database: cannot provision")

/*
provisionLock keeps two servers of one deploy from provisioning at the
same moment.
*/
const provisionLock = "database:provision"

/*
ownerRoleSuffix follows the database's name in the name of the role that
owns it.
*/
const ownerRoleSuffix = "_owner"

/*
Provision describes the database an application needs.

AdminURL connects to the server as a role that may create databases,
roles and extensions. AppURL is the address the application will connect
with; its user, password and database are the ones created. Extensions
are the ones only a superuser may install, so migrations find them.
*/
type Provision struct {
	AdminURL   string
	AppURL     string
	Extensions []string
}

/*
provisionPlan is what the two addresses ask for, by name.
*/
type provisionPlan struct {
	database, owner, app, password, admin string
}

/*
Run creates what is missing: the application's role, the role that owns
the database, the database, its extensions and the application's
privileges. It returns the address migrations use, which connects as the
administrator and acts as the owner.

Errors: [ErrProvision] when the addresses cannot give a safe setup, or a
wrapped database error.
*/
func (p Provision) Run(ctx context.Context) (string, error) {
	plan, err := p.plan()
	if err != nil {
		return "", err
	}

	if err := p.on(ctx, p.AdminURL, plan.createDatabase); err != nil {
		return "", err
	}

	databaseURL, err := withDatabase(p.AdminURL, plan.database, "")
	if err != nil {
		return "", err
	}

	err = p.on(ctx, databaseURL, func(ctx context.Context, conn *pgx.Conn) error {
		return plan.secureDatabase(ctx, conn, p.Extensions)
	})
	if err != nil {
		return "", err
	}

	return withDatabase(p.AdminURL, plan.database, plan.owner)
}

/*
plan reads the names out of the addresses and refuses an application
that would connect as the administrator, which row-level security does
not hold back.
*/
func (p Provision) plan() (provisionPlan, error) {
	admin, err := pgx.ParseConfig(p.AdminURL)
	if err != nil {
		return provisionPlan{}, fmt.Errorf("%w: administrator's url: %w", ErrProvision, err)
	}

	app, err := pgx.ParseConfig(p.AppURL)
	if err != nil {
		return provisionPlan{}, fmt.Errorf("%w: application's url: %w", ErrProvision, err)
	}

	if app.Database == "" || app.Password == "" {
		return provisionPlan{}, fmt.Errorf("%w: the application's url needs a password and a database", ErrProvision)
	}

	if app.User == admin.User {
		return provisionPlan{}, fmt.Errorf("%w: the application must not connect as the administrator %q",
			ErrProvision, admin.User)
	}

	plan := provisionPlan{
		database: app.Database, owner: app.Database + ownerRoleSuffix,
		app: app.User, password: app.Password, admin: admin.User,
	}
	if plan.app == plan.owner || plan.admin == plan.owner {
		return provisionPlan{}, fmt.Errorf("%w: %q owns the tables, so nothing may connect as it",
			ErrProvision, plan.owner)
	}

	return plan, nil
}

/*
on runs the function on a connection of its own, holding the lock that
lets one server provision at a time.
*/
func (p Provision) on(ctx context.Context, address string, fn func(ctx context.Context, conn *pgx.Conn) error) error {
	conn, err := pgx.Connect(ctx, address)
	if err != nil {
		return fmt.Errorf("connect as the administrator: %w", err)
	}

	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()

	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock(hashtext($1))", provisionLock); err != nil {
		return fmt.Errorf("lock provisioning: %w", err)
	}

	return fn(ctx, conn)
}

/*
createDatabase creates the two roles and the database.
*/
func (p provisionPlan) createDatabase(ctx context.Context, conn *pgx.Conn) error {
	err := createMissing(ctx, conn, missing{
		check: "SELECT EXISTS (SELECT FROM pg_roles WHERE rolname = $1)", name: p.owner,
		create: "CREATE ROLE %I NOLOGIN",
	})
	if err != nil {
		return err
	}

	err = createMissing(ctx, conn, missing{
		check: "SELECT EXISTS (SELECT FROM pg_roles WHERE rolname = $1)", name: p.app,
		create: "CREATE ROLE %I LOGIN",
	})
	if err != nil {
		return err
	}

	if err := p.checkAppRole(ctx, conn); err != nil {
		return err
	}

	if err := execf(ctx, conn, "ALTER ROLE %I LOGIN PASSWORD %L", p.app, p.password); err != nil {
		return err
	}

	if err := execf(ctx, conn, "GRANT %I TO %I", p.owner, p.admin); err != nil {
		return err
	}

	return createMissing(ctx, conn, missing{
		check: "SELECT EXISTS (SELECT FROM pg_database WHERE datname = $1)", name: p.database,
		create: "CREATE DATABASE %I",
	})
}

/*
checkAppRole refuses a role that row-level security does not hold back:
one that bypasses it, or that may act as the tables' owner.
*/
func (p provisionPlan) checkAppRole(ctx context.Context, conn *pgx.Conn) error {
	var unsafe bool

	err := conn.QueryRow(ctx, `SELECT rolsuper OR rolbypassrls OR pg_has_role(rolname, $2, 'MEMBER')
		FROM pg_roles WHERE rolname = $1`, p.app, p.owner).Scan(&unsafe)
	if err != nil {
		return fmt.Errorf("read role %s: %w", p.app, err)
	}

	if unsafe {
		return fmt.Errorf("%w: role %q bypasses row-level security, so it cannot be the application's",
			ErrProvision, p.app)
	}

	return nil
}

/*
secureDatabase installs the extensions, hands the database to its owner
and leaves the application the use of the tables, now and for every
table a later migration creates.
*/
func (p provisionPlan) secureDatabase(ctx context.Context, conn *pgx.Conn, extensions []string) error {
	for _, extension := range extensions {
		if err := execf(ctx, conn, "CREATE EXTENSION IF NOT EXISTS %I", extension); err != nil {
			return err
		}
	}

	if err := execf(ctx, conn, "ALTER SCHEMA public OWNER TO %I", p.owner); err != nil {
		return err
	}

	if err := execf(ctx, conn, "ALTER DATABASE %I OWNER TO %I", p.database, p.owner); err != nil {
		return err
	}

	if err := execf(ctx, conn, "SET ROLE %I", p.owner); err != nil {
		return err
	}

	for _, statement := range []struct {
		format string
		names  []string
	}{
		{"REVOKE ALL ON DATABASE %I FROM PUBLIC", []string{p.database}},
		{"REVOKE CREATE ON SCHEMA public FROM PUBLIC", nil},
		{"GRANT CONNECT, TEMPORARY ON DATABASE %I TO %I", []string{p.database, p.app}},
		{"GRANT USAGE ON SCHEMA public TO %I", []string{p.app}},
		{"ALTER DEFAULT PRIVILEGES IN SCHEMA public " +
			"GRANT SELECT, INSERT, UPDATE, DELETE, MAINTAIN ON TABLES TO %I", []string{p.app}},
		{"ALTER DEFAULT PRIVILEGES IN SCHEMA public " +
			"GRANT USAGE, SELECT, UPDATE ON SEQUENCES TO %I", []string{p.app}},
		{"ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT EXECUTE ON FUNCTIONS TO %I", []string{p.app}},
	} {
		if err := execf(ctx, conn, statement.format, statement.names...); err != nil {
			return err
		}
	}

	return nil
}

/*
missing is something to create unless the check, given its name, finds
it.
*/
type missing struct {
	check, name, create string
}

func createMissing(ctx context.Context, conn *pgx.Conn, m missing) error {
	var exists bool
	if err := conn.QueryRow(ctx, m.check, m.name).Scan(&exists); err != nil {
		return fmt.Errorf("look for %s: %w", m.name, err)
	}

	if exists {
		return nil
	}

	return execf(ctx, conn, m.create, m.name)
}

/*
execf runs a statement that takes names or passwords, which PostgreSQL
accepts no parameters for. The server quotes them itself: %I a name, %L
a value.
*/
func execf(ctx context.Context, conn *pgx.Conn, format string, values ...string) error {
	statement := format

	if len(values) > 0 {
		err := conn.QueryRow(ctx, "SELECT format($1, VARIADIC $2::text[])", format, values).Scan(&statement)
		if err != nil {
			return fmt.Errorf("quote %q: %w", format, err)
		}
	}

	if _, err := conn.Exec(ctx, statement); err != nil {
		return fmt.Errorf("run %q: %w", format, err)
	}

	return nil
}

/*
withDatabase returns the address with another database, acting as the
role when one is named.
*/
func withDatabase(address, database, role string) (string, error) {
	u, err := url.Parse(address)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("%w: the administrator's url must be a postgres:// address", ErrProvision)
	}

	u.Path = "/" + database

	if role != "" {
		query := u.Query()
		query.Set("role", role)
		u.RawQuery = query.Encode()
	}

	return u.String(), nil
}
