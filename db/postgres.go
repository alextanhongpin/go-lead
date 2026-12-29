package db

import (
	"embed"
	"io"
	"net/url"
	"time"

	"github.com/amacneil/dbmate/v2/pkg/dbmate"
	_ "github.com/amacneil/dbmate/v2/pkg/driver/postgres"
)

//go:embed scripts/schema.sql
var Schema string

//go:embed migrations/*.sql
var fs embed.FS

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
	db.WaitTimeout = 5 * time.Minute

	return db.CreateAndMigrate()
}
