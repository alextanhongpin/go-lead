package db

import (
	"embed"
	"io"
	"log/slog"
	"net/url"
	"time"

	"github.com/amacneil/dbmate/v2/pkg/dbmate"
	_ "github.com/amacneil/dbmate/v2/pkg/driver/postgres"
)

//go:embed scripts/schema.sql
var Schema string

//go:embed migrations/*.sql
var fs embed.FS

// Migrate waits up to 5 minutes for the database server, creates the database
// if needed and applies pending migrations while holding dbmate's migration
// lock, waiting up to 30 seconds for another instance to release it.
// dbmate's own output stays discarded; afterwards it logs one slog line with
// the applied and pending counts and the newest applied version. The DSN is
// never logged.
func Migrate(dsn string) error {
	conn, err := url.Parse(dsn)
	if err != nil {
		return err
	}

	db := dbmate.New(conn)
	db.FS = fs
	// Disable log output when running migration.
	db.Log = io.Discard
	db.MigrationsDir = []string{"./migrations/"}
	db.SchemaFile = "./schema.sql"
	db.Strict = true // Disallow out of order migration.
	// Serialise instances that start at the same time. The advisory lock is held
	// by the session, so the DSN must not go through a transaction-pooling proxy.
	db.UseMigrationLock = true
	db.MigrationLockTimeout = 30 * time.Second
	// Do not write a schema dump at runtime; db/scripts/schema.sql comes from make schema.
	db.AutoDumpSchema = false
	// Retry until the server accepts connections. dbmate's log is discarded, so
	// say so here: a wrong host or password also waits out the full timeout.
	db.WaitBefore = true
	db.WaitTimeout = 5 * time.Minute
	slog.Info("connecting to database for migrations", "wait_timeout", db.WaitTimeout.String())

	if err := db.CreateAndMigrate(); err != nil {
		return err
	}
	logMigrations(db)
	return nil
}

// logMigrations is best effort: a failure to list migrations is logged at
// debug level and never fails startup.
func logMigrations(db *dbmate.DB) {
	ms, err := db.FindMigrations()
	if err != nil {
		slog.Debug("could not list migrations", "error", err)
		return
	}
	var applied, pending int
	var latest string
	for _, m := range ms {
		if m.Applied {
			applied++
			latest = max(latest, m.Version)
		} else {
			pending++
		}
	}
	slog.Info("migrations", "applied", applied, "pending", pending, "latest_version", latest)
}
