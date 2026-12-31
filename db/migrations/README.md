# db/migrations — Database Migration Scripts

## Overview

Ordered SQL migration files managed by [dbmate](https://github.com/amacneil/dbmate). Each file holds a `-- migrate:up` block and a matching `-- migrate:down` block. The files are embedded into the Go binary by `../postgres.go` (`//go:embed migrations/*.sql`), applied at runtime by `db.Migrate`, applied from the CLI by `make migrate` / `make rollback` (`Makefile.dbmate.mk`, `DBMATE_MIGRATIONS_DIR := ./db/migrations`), and parsed by sqlc as its schema source (`../sqlc.yaml`: `schema: "migrations"`).

## Interface

| File | Description |
|---|---|
| `20260301023749_create_extensions.sql` | Installs the `moddatetime` PostgreSQL extension |
| `20260301023812_create_schema_app.sql` | Creates the `app` schema |
| `20260301023843_create_table_users.sql` | Creates `app.users` (`id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY`, `username`, `password`, `email`, `created_at`, `updated_at`) and the `update_user_timestamp` trigger |
| `20260301023931_create_table_todos.sql` | Creates `app.todos` and the `update_todos_timestamp` trigger |
| `20261118040000_drop_table_todos.sql` | Drops `app.todos` (down block recreates it with its trigger) |
| `20261123000001_alter_users_timestamptz.sql` | Converts `app.users.created_at`/`updated_at` from `timestamp` to `timestamptz` (existing values read as UTC) |
| `20261123000002_users_case_insensitive_unique.sql` | Replaces the `users_username_key`/`users_email_key` unique constraints with unique indexes on `lower(username)`/`lower(email)` |
| `20261123000003_users_check_constraints.sql` | Adds `users_username_length_check` (1–32 characters) and `users_email_not_empty_check` |
| `20261231060000_create_table_forms.sql` | Creates `app.forms`. **The down block drops it with its data.** |
| `20261231060001_create_table_leads.sql` | Creates `app.leads`. **The down block drops it with its data.** |
| `20261231060002_create_table_lead_events.sql` | Creates `app.lead_events`, the timeline. **The down block drops it with its data.** |
| `20261231070000_add_services.sql` | Adds `app.forms.services` (at most 20) and `app.leads.service` (at most 100 characters). **The down block drops both columns with their data.** |

### Current Schema Objects (after all migrations)

| Object | Type | Schema | Key Constraints |
|---|---|---|---|
| `moddatetime` | Extension | `public` (per `../scripts/schema.sql`) | — |
| `app` | Schema | — | — |
| `app.users` | Table | `app` | `PK id`; `CHECK char_length(username) BETWEEN 1 AND 32`; `CHECK btrim(email) <> ''` |
| `users_lower_username_key` | Unique index | `app.users` | `lower(username)` |
| `users_lower_email_key` | Unique index | `app.users` | `lower(email)` |
| `update_user_timestamp` | Trigger | `app.users` | `BEFORE UPDATE`, calls `moddatetime('updated_at')` |
| `app.forms` | Table | `app` | `PK id`; owner FK (`ON DELETE CASCADE`); `forms_slug_key`; length checks |
| `app.leads` | Table | `app` | `PK id`; owner FK (`ON DELETE CASCADE`); form FK (`ON DELETE SET NULL`); checks on length, source, status, value and score |
| `leads_owner_id_lower_email_key` | Partial unique index | `app.leads` | `(owner_id, lower(email)) WHERE email <> ''` |
| `leads_owner_id_id_idx`, `leads_owner_id_status_score_id_idx`, `leads_owner_id_follow_up_on_idx`, `leads_form_id_idx` | Indexes | `app.leads` | Serve the lists, the board, the follow-up queue and the form FK |
| `app.lead_events` | Table | `app` | `PK id`; lead FK (`ON DELETE CASCADE`); checks on kind and body length; index `(lead_id, id)` |
| `update_form_timestamp`, `update_lead_timestamp` | Triggers | | `BEFORE UPDATE`, call `moddatetime('updated_at')`. The form trigger ignores the view and submission counters |

`app.todos` no longer exists; it was dropped by `20261118040000_drop_table_todos.sql`.

## Invariants

- [`../postgres.go:Migrate`] `db.Strict = true` disallows out-of-order migrations, so a new migration's version prefix must sort after every applied one. Applied migrations are never edited; schema changes go in a new file. CI checks the order against `origin/master` with `scripts/check-migration-order.sh`. `make migrate` does not pass dbmate's `--strict` option, so the CLI does not enforce the order.
- [`../postgres.go:Migrate`, `Makefile.dbmate.mk`] The app and `make migrate` both take dbmate's migration lock and wait up to 30 seconds for it, so concurrent runs do not race. `make rollback` takes no lock: do not run it while another migration is running.
- [`20261123000002_users_case_insensitive_unique.sql`] `app.users.username` and `app.users.email` are unique case-insensitively (`John` conflicts with `john`). The database stores the case it is given; the application keeps it for usernames but lowercases emails first (`domain/user.go`).
- [`20261123000003_users_check_constraints.sql`] `app.users.username` is 1–32 characters (`char_length`, i.e. characters, not bytes), matching `domain/user.go:MaxUsernameLength = 32`, which counts with `utf8.RuneCountInString`.
- [`20261123000003_users_check_constraints.sql`] `app.users.email` must not be empty or whitespace-only (`btrim(email) <> ''`).
- [`20261123000001_alter_users_timestamptz.sql`] `app.users.created_at` and `updated_at` are `timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP`.
- [`20260301023843_create_table_users.sql:update_user_timestamp`] `updated_at` is set by the trigger on every `UPDATE`; it depends on the `moddatetime` extension from the first migration.
- [`20261231060001_create_table_leads.sql`] A user has at most one lead per email address, ignoring case. Leads without an email are not deduplicated.
- [`20261231060001_create_table_leads.sql`] Deleting a user deletes their forms, leads and timelines. Deleting a form keeps its leads.
- [`20261231060001_create_table_leads.sql`] `score` is stored so that lists can sort on it; `domain.ScoreLead` computes it. After a change of the rules, stored scores stay as they are until each lead is next written.
- [`../sqlc.yaml`] Changing these files changes the generated Go models; re-run sqlc so `../postgres/` stays in sync.

## Side Effects

- [`20260301023749_create_extensions.sql`] Installs the `moddatetime` extension (needs superuser, because `moddatetime` is not a trusted extension).
- [`20260301023843_create_table_users.sql`] Registers the `update_user_timestamp` trigger on `app.users`.
- [`20261118040000_drop_table_todos.sql`] Drops `app.todos` and all its data.
- [`20261123000001_alter_users_timestamptz.sql`] Rewrites `app.users` timestamp columns in place (`ALTER COLUMN ... TYPE`).
- [`20261123000002_users_case_insensitive_unique.sql`] Building the unique indexes fails if existing rows differ only in case.
- The down blocks of the forms, leads and lead_events migrations delete data. Take a backup before `make rollback` on a database with real data.
- Each file's `-- migrate:down` block runs on `dbmate rollback` (`make rollback`).

## Verification

- Run: `go test ./...` (the `db/storage` tests apply these migrations through `db.Migrate`; they need Docker)
