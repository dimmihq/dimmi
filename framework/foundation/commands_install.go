/*
|--------------------------------------------------------------------------
| Install Command
|--------------------------------------------------------------------------
|
| A hosting platform that starts the application from a template runs one
| command before the first start and gives nobody a terminal. Install is
| that command: it waits for the database and Valkey the platform is
| starting beside it, prepares the database when it is given the
| administrator's address, migrates, and lets the application finish with
| work of its own, such as its first account. Platforms run it again on
| every deploy, so each part does nothing when it is already done.
|
| Some platforms can only start the image and run no command before it.
| There, install.on_serve makes serve do the same work before it serves.
|
*/

package foundation

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/console"
	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/redis"
)

/*
installRetryEvery is how often install tries a service that is not up
yet.
*/
const installRetryEvery = 500 * time.Millisecond

/*
pgStartingUp is the code PostgreSQL refuses connections with while it
starts.
*/
const pgStartingUp = "57P03"

/*
InstallConfig configures the install command. DatabaseAdminURL connects
to PostgreSQL as a role that may create databases and roles; install
then creates the user and database that database.url names, with the
tables owned by a role the application cannot act as. Empty, both must
exist already. Wait bounds the wait for the database and Valkey to start.
OnServe installs each time serve starts, for a platform that can run no
command before it.
*/
type InstallConfig struct {
	DatabaseAdminURL string        `koanf:"database_admin_url"`
	Wait             time.Duration `default:"2m"               koanf:"wait"`
	OnServe          bool          `koanf:"on_serve"`
}

/*
InstallFunc is the application's own part of installing, run on the
booted application once its tables exist. It runs on every deploy.
*/
type InstallFunc func(ctx context.Context, a *Application, out *console.Output) error

func (k *kernel) installCommand() console.Command {
	return command{
		name:        "install",
		description: "Prepare the database, migrate and create the first account; safe to repeat",
		handle: func(ctx context.Context, _ *console.Input, out *console.Output) error {
			cfg, err := k.config(ctx)
			if err != nil {
				return err
			}

			if err := k.prepareInstall(ctx, cfg, out); err != nil {
				return err
			}

			if k.opts.Install == nil {
				return nil
			}

			app, err := k.application(ctx)
			if err != nil {
				return err
			}

			return k.opts.Install(ctx, app, out)
		},
	}
}

/*
prepareInstall does the part of installing that comes before the
application can boot: it waits for the services, then prepares and
migrates the database.
*/
func (k *kernel) prepareInstall(ctx context.Context, cfg *Config, out *console.Output) error {
	if err := waitForServices(ctx, cfg, out); err != nil {
		return err
	}

	return k.installDatabase(ctx, cfg, out)
}

/*
bootInstalled installs, then boots the application serve runs. Install
has migrated already, as the role that owns the tables, so the boot does
not.
*/
func (k *kernel) bootInstalled(ctx context.Context, cfg *Config, out *console.Output) (*Application, error) {
	if err := k.prepareInstall(ctx, cfg, out); err != nil {
		return nil, err
	}

	cfg.Migrations.Auto = false

	app, err := k.boot(ctx, cfg)
	if err != nil || k.opts.Install == nil {
		return app, err
	}

	return app, k.opts.Install(ctx, app, out)
}

/*
installDatabase prepares the database when it has the administrator's
address, then applies every pending migration.
*/
func (k *kernel) installDatabase(ctx context.Context, cfg *Config, out *console.Output) error {
	logger, err := k.logger(cfg)
	if err != nil {
		return err
	}

	runner, err := newMigrator(cfg, k.opts.Migrations, logger)
	if err != nil {
		return err
	}

	if cfg.Install.DatabaseAdminURL != "" {
		runner.URL, err = database.Provision{
			AdminURL: cfg.Install.DatabaseAdminURL, AppURL: cfg.Database.URL, Extensions: k.opts.Extensions,
		}.Run(ctx)
		if err != nil {
			return fmt.Errorf("prepare database: %w", err)
		}

		out.Info("The database is ready.")
	}

	results, err := runner.Up(ctx)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	out.Info("Applied %d migration(s).", len(results))

	return nil
}

/*
waitForServices returns once the database and Valkey answer, or with the
last problem when one does not within the configured wait.
*/
func waitForServices(ctx context.Context, cfg *Config, out *console.Output) error {
	address := cfg.Install.DatabaseAdminURL
	if address == "" {
		var err error
		if address, err = cfg.Database.SessionURL(); err != nil {
			return fmt.Errorf("install: %w", err)
		}
	}

	ctx, cancel := context.WithTimeout(ctx, cfg.Install.Wait)
	defer cancel()

	err := retry(ctx, out, "PostgreSQL", func() error {
		conn, err := pgx.Connect(ctx, address)
		if err != nil {
			return err
		}

		return conn.Close(ctx)
	})
	if err != nil {
		return fmt.Errorf("reach postgres: %w", err)
	}

	err = retry(ctx, out, "Valkey", func() error {
		client, err := redis.Open(ctx, cfg.Redis)
		if err != nil {
			return err
		}

		client.Close()

		return nil
	})
	if err != nil {
		return fmt.Errorf("reach valkey: %w", err)
	}

	return nil
}

/*
retry calls the function until it succeeds, the context ends or the
service answers with a refusal waiting will not change.
*/
func retry(ctx context.Context, out *console.Output, service string, fn func() error) error {
	ticker := clock.System().NewTicker(installRetryEvery)
	defer ticker.Stop()

	for waiting := false; ; waiting = true {
		err := fn()
		if err == nil || refused(err) {
			return err
		}

		if !waiting {
			out.Line("Waiting for %s to start.", service)
		}

		select {
		case <-ctx.Done():
			return err
		case <-ticker.Chan():
		}
	}
}

/*
refused reports whether the service is up and said no, such as to a
wrong password, or its address cannot be read.
*/
func refused(err error) bool {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		return pgErr.Code != pgStartingUp
	}

	_, unreadable := errors.AsType[*pgconn.ParseConfigError](err)

	return unreadable
}
