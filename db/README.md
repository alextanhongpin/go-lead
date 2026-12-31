# db — Database Package

## Overview

Go package `db` (`postgres.go`) that runs database migrations for the `go-lead` application. It wraps [dbmate](https://github.com/amacneil/dbmate) and embeds the migration files and the schema snapshot with `//go:embed`. The directory also holds the sqlc configuration (`sqlc.yaml`) that generates [`./postgres/`](./postgres/README.md) from [`./queries/`](./queries/README.md) and [`./migrations/`](./migrations/README.md). Callers: `cmd/app/main.go` (`db.Migrate(dsn)` at startup) and [`storage/postgres_test.go`](./storage/README.md) (`Hook: db.Migrate`).

## Interface

### Exported Symbols (`postgres.go`)

| Symbol | Signature | Description |
|---|---|---|
| `Schema` | `var Schema string` | Content of `scripts/schema.sql`, embedded with `//go:embed scripts/schema.sql`. No Go code in this repository reads it |
| `Migrate` | `func Migrate(dsn string) error` | Parses the DSN with `url.Parse`, configures dbmate, and runs `CreateAndMigrate`, then logs one `migrations` slog line (applied, pending, latest_version) |

### `Migrate` Configuration

| Setting | Value |
|---|---|
| `db.FS` | Embedded `migrations/*.sql` (unexported `fs embed.FS`) |
| `db.MigrationsDir` | `[]string{"./migrations/"}` |
| `db.SchemaFile` | `"./schema.sql"` |
| `db.Strict` | `true`: disallows out-of-order migrations |
| `db.UseMigrationLock` | `true`: holds a PostgreSQL advisory lock while migrating |
| `db.MigrationLockTimeout` | `30 * time.Second` |
| `db.AutoDumpSchema` | `false`: no schema dump is written at runtime |
| `db.WaitBefore` | `true` |
| `db.WaitTimeout` | `5 * time.Minute` |
| `db.Log` | `io.Discard`: dbmate output is suppressed; `Migrate` itself logs the summary through `slog.Default()` |

### sqlc Configuration (`sqlc.yaml`)

- `schema: "migrations"`, `queries: "queries"`, `engine: "postgresql"`, output package `postgres` in `postgres/`.
- Options: `emit_interface`, `emit_empty_slices`, `emit_result_struct_pointers`, `emit_pointers_for_null_types`, `emit_all_enum_values`, `emit_enum_valid_method`. `emit_pointers_for_null_types` has no effect here: sqlc applies it only for pgx, and no `sql_package` is set, so nullable parameters are `sql.Null*` (e.g. `CreateLeadParams.FollowUpOn`).
- Type overrides: `vector` to `pgvector.Vector` (nullable), `jsonb` to `jsontext.Value` (not null) or `sql.Null[jsontext.Value]` (nullable).
- Rules: `sqlc/db-prepare`.

### Subdirectories

| Package | Contract | Description |
|---|---|---|
| `migrations/` | [README](./migrations/README.md) | Ordered dbmate SQL migrations; the source of truth for the `app` schema |
| `postgres/` | [README](./postgres/README.md) | sqlc-generated Go query package (`Querier`, `Queries`, `AppUser`, `AppLead`, `AppLeadEvent`, `AppForm`) |
| `queries/` | [README](./queries/README.md) | SQL query definitions read by sqlc |
| `storage/` | [README](./storage/README.md) | Hand-written PostgreSQL repositories implementing the `usecase` ports over `postgres/`; maps constraint errors to `domain` errors |
| `scripts/` | [README](./scripts/README.md) | Provisioning script, `schema.sql` snapshot, seed data |

`artifacts/` has no source code and no contract; it holds `pg_dump` archives written by `make dump` and read by `make restore` (`Makefile.db.mk`).

## Invariants

- [`postgres.go:Migrate`] Uses `CreateAndMigrate`, so it creates the target database if it does not exist, then applies pending migrations.
- [`postgres.go:Migrate`] `db.Strict = true`: a pending migration whose version sorts before an already-applied one makes migration fail.
- [`postgres.go:fs`] Migrations are embedded at compile time; the binary needs no filesystem access to `db/migrations` at runtime, but new migrations require a rebuild.
- [`postgres.go:Migrate`] `db.Log = io.Discard`: progress output is suppressed; callers must check the returned `error`.
- [`postgres.go:Migrate`] Pings the server once a second for up to 5 minutes before migrating, then returns an error. Every connection failure is retried, including a wrong host or password, so a misconfigured DSN also takes 5 minutes to fail; one info line is logged before the wait starts.
- [`postgres.go:Migrate`] Holds dbmate's migration lock (a session-level advisory lock) while applying migrations, so instances that start at the same time run one after another. An instance that waits more than 30 seconds for the lock gets an error. `make migrate` uses the same lock and timeout. The lock needs a direct connection or a session-pooling proxy (not PgBouncer in transaction mode), and it does not cover creating the database.
- [`sqlc.yaml`] `postgres/` must be regenerated whenever `migrations/` or `queries/` change.

## Side Effects

- [`postgres.go:Migrate`] Logs `migrations` at info (best effort: if listing fails it logs at debug and still succeeds); the DSN is never logged.
- [`postgres.go:Migrate`] Opens a network connection to the PostgreSQL server named by `dsn`.
- [`postgres.go:Migrate`] Creates the target database if absent.
- [`postgres.go:Migrate`] Applies pending migrations (schema DDL) and records their versions in `public.schema_migrations`.
- [`postgres.go:Migrate`] `db.SchemaFile = "./schema.sql"` is relative to the process working directory. `Migrate` sets `AutoDumpSchema = false`, so the app never writes a schema dump at runtime. The committed snapshot `scripts/schema.sql` is produced separately by `make schema`.

## Verification

- Run: `go test ./...` (the `db` and `db/storage` tests need Docker; `schema_test.go` checks that `scripts/schema.sql` matches the migrations)
- Regenerate sqlc code: `go tool -modfile=tools/go.mod sqlc -f db/sqlc.yaml generate`
