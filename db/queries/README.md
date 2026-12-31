# db/queries — SQL Query Definitions

## Overview

Raw SQL query files read by [sqlc](https://sqlc.dev) (`../sqlc.yaml`: `queries: "queries"`) to generate the type-safe Go package in [`../postgres/`](../postgres/README.md). Table definitions come from [`../migrations/`](../migrations/README.md).

## Interface

| File | Query Name | Mode | Returns |
|---|---|---|---|
| `user.sql` | `CreateUser` | `:one` | the inserted `app.users` row (`RETURNING *`) |
| `user.sql` | `FindUser` | `:one` | the `app.users` row with the given `id` |
| `user.sql` | `FindUserCredentialsByEmail` | `:one` | `id` and `password` (the bcrypt hash) of the user whose `lower(email)` equals `lower(email)` of the argument |
| `user.sql` | `DeleteUser` | `:execrows` | number of rows deleted |
| `lead.sql` | `CreateLead`, `GetLead`, `UpdateLead`, `DeleteLead` | `:one`, `:execrows` | the row, or the number deleted |
| `lead.sql` | `ImportLeads` | `:many` | ids of the leads that were added; duplicates are skipped |
| `lead.sql` | `LockLead`, `LockLeadByEmail` | `:one` | the row, locked with `FOR UPDATE` |
| `lead.sql` | `ListLeads` | `:many` | a filtered page, descending on (sort key, `id`) |
| `lead.sql` | `CreateLeadEvent`, `CreateLeadEvents`, `ListLeadEvents` | `:one`, `:exec`, `:many` | timeline entries |
| `lead.sql` | `LeadStatusStats`, `LeadSourceStats`, `LeadDailyStats`, `LeadQueueStats` | `:many`, `:one` | dashboard numbers |
| `form.sql` | `CreateForm`, `ListForms`, `UpdateForm`, `DeleteForm` | `:one`, `:many`, `:execrows` | the owner's forms |
| `form.sql` | `ViewActiveForm`, `SubmitActiveForm` | `:one` | an open form by slug, after adding one to its counter |

### Query Signatures (sqlc annotations)

```sql
-- name: CreateUser :one
INSERT INTO app.users (username, email, password)
VALUES ($1, $2, $3)
RETURNING *;

-- name: FindUser :one
SELECT * FROM app.users WHERE id = $1;

-- name: FindUserCredentialsByEmail :one
SELECT id, password FROM app.users WHERE lower(email) = lower(sqlc.arg(email));

-- name: DeleteUser :execrows
DELETE FROM app.users WHERE id = $1;
```

See the files for the lead and form queries.

## Invariants

- [`user.sql`] Every query carries a sqlc name annotation (`-- name: <Name> :<mode>`); sqlc needs it to generate a method.
- [`user.sql:FindUser`] `FindUser` and `DeleteUser` look up `app.users` by the primary key `id` (`bigint`).
- [`user.sql:FindUserCredentialsByEmail`] The `lower(email)` comparison matches the `users_lower_email_key` unique index, so it uses the index and returns at most one row. It selects only `id` and `password`, never the whole row; it is the only query used to read a password hash. `CreateUser` and `FindUser` also return the `password` column (`*`), which `../storage/user.go:toUser` drops.
- [`lead.sql`, `form.sql`] Ownership lives only in the `WHERE` predicates (`id AND owner_id`). There is no separate read-then-check, so there is no race, and a caller cannot tell a missing row from someone else's. Zero rows is the only signal; the storage layer turns it into a not-found error.
- [`lead.sql:ListLeads`] Keyset (not offset) pagination. The sort expression must match `domain.LeadSort.Key`.
- [`form.sql:ViewActiveForm`, `SubmitActiveForm`] The only queries without an owner: the slug is the permission.
- [`user.sql`] `SELECT *` / `RETURNING *` are expanded by sqlc into explicit column lists at generation time, so a schema change needs regeneration.
- [`../sqlc.yaml`] The `sqlc/db-prepare` rule is configured; it is a `sqlc vet` rule and needs a live database with the migrations applied. `sqlc.yaml` has no `database` setting, and no Make target or CI job runs `sqlc vet`.

## Side Effects

- None at runtime; these are static SQL text files.
- [`../sqlc.yaml`] `go tool -modfile=tools/go.mod sqlc -f db/sqlc.yaml generate` reads these files and overwrites the generated Go source in `../postgres/`.

## Verification

- Run: `go tool -modfile=tools/go.mod sqlc -f db/sqlc.yaml generate` (sqlc is a `tool` dependency in `tools/go.mod`), then `go test ./...`
