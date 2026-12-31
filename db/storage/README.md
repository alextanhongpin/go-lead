# db/storage

Component package providing a PostgreSQL-backed storage layer using [`dbtx`](https://github.com/alextanhongpin/dbtx) for transaction-aware database access. It wraps the sqlc-generated [`db/postgres`](../postgres/README.md) query package and implements persistence for `domain.User` with `Postgres`, `domain.Lead` and `domain.LeadEvent` with `LeadRepository`, and `domain.Form` with `FormRepository`. It imports `domain` and does not import `usecase`; it satisfies the `usecase` ports `UserRepository`, `CredentialsRepository`, `LeadRepository` and `FormRepository` structurally. Wired in `cmd/app/main.go`.

## Interface

### Types

- [`postgres.go:Postgres`] Wraps `*dbtx.DB` for user persistence and transaction control.
- [`lead.go:LeadRepository`, `form.go:FormRepository`] Repositories on the same `*dbtx.DB`, constructed with `NewLeadRepository(pg.DB)` and `NewFormRepository(pg.DB)`.

`Postgres` embeds `*dbtx.DB`, so its methods (`RunInTx`, `RunInSubTx`, `DBTx`, ...) are promoted. `LeadRepository` has its own `RunInTx`.

### Functions

| Function | Signature | Description |
|---|---|---|
| `NewPostgres` | `func NewPostgres(db *sql.DB) *Postgres` | Wraps the pool with `dbtx.New` |
| `NewLeadRepository`, `NewFormRepository` | `func(db *dbtx.DB)` | Reuse an existing `*dbtx.DB` |
| `IsUniqueViolation`, `IsCheckViolation`, `IsForeignKeyViolation` | `func(err error) bool` | Report whether `err` is SQLSTATE `23505`, `23514` or `23503` (`errors.go`) |
| `ConstraintName` | `func ConstraintName(err error) string` | Name of the violated constraint, or `""` if `err` is not a `*pq.Error` (`errors.go`) |

### Methods

| Method | Signature | Description |
|---|---|---|
| `CreateUser` | `func (p *Postgres) CreateUser(ctx context.Context, username, email, passwordHash string) (*domain.User, error)` | Inserts a user. A unique violation (`23505`, from the case-insensitive indexes on username/email) returns `domain.ErrUserExists`. A check violation (`23514`) on `users_username_length_check` returns `domain.ErrInvalidUsername`, and on `users_email_not_empty_check` returns `domain.ErrInvalidEmail` |
| `FindUser` | `func (p *Postgres) FindUser(ctx context.Context, id int64) (*domain.User, error)` | Fetches a user by id; `sql.ErrNoRows` returns `domain.ErrUserNotFound` |
| `FindCredentialsByEmail` | `func (p *Postgres) FindCredentialsByEmail(ctx context.Context, email string) (int64, string, error)` | Returns the user's id and bcrypt hash, matching the email case-insensitively (`lower(email) = lower($1)`); `sql.ErrNoRows` returns `domain.ErrUserNotFound` |
| `DeleteUser` | `func (p *Postgres) DeleteUser(ctx context.Context, id int64) error` | Deletes a user; zero affected rows returns `domain.ErrUserNotFound` |
| `LeadRepository` methods | See `usecase.LeadRepository` | A missing row, or another owner's, is `domain.ErrLeadNotFound`; a second lead with the same email is `domain.ErrLeadExists` |
| `FormRepository` methods | See `usecase.FormRepository` | `ViewActiveForm` and `SubmitActiveForm` count and read in one statement; a closed or missing form is `domain.ErrFormNotFound` |

## Invariants

- [`lead.go`, `form.go`] Ownership is in the SQL predicates (`db/queries`), and this layer adds no separate owner check.
- [`lead.go:mapLeadError`] Maps by SQLSTATE and constraint name; check violations are a backstop for `domain` validation.
- [`lead.go:ListLeads`] `%`, `_` and `\` in the search text match themselves.
- [`user.go:mapUserError`] Postgres errors are mapped (via `errors.go` and `dbtx/postgres/violations`); unrecognised errors are returned unchanged.
- [`user.go:toUser`] Rows are mapped to `domain.User` without the password hash, so it can never reach a response.
- [`user.go:FindCredentialsByEmail`] Returns a password hash only as a separate `string` for credentials comparison; it is never placed on `domain.User`.
- [`postgres.go`, `lead.go`, `form.go`] Repositories share a transaction only when they wrap the same `*sql.DB`: `dbtx` keys the transaction in the context on the pool. `cmd/app` and the tests pass one `*dbtx.DB` (`NewLeadRepository(pg.DB)`), so `RunInTx` on either covers both.
- [`dbtx.DB:RunInTx`] A nested `RunInTx` joins the outer transaction. If it returns an error, the transaction is marked rollback-only: the outermost `RunInTx` rolls back, and if the outer function handled the error and returned nil, it returns `dbtx.ErrRollbackOnly`. Use `RunInSubTx` (a savepoint) to recover from an error and continue. Transaction options are passed per call, `RunInTx(ctx, fn, &sql.TxOptions{...})`; a nested call stricter than the outer transaction returns `dbtx.ErrIncompatibleTxOptions`.

## Side Effects

- [`user.go`] `CreateUser` and `DeleteUser` write to `app.users`; deleting a user cascades to their `app.forms` and `app.leads` rows. `FindUser` and `FindCredentialsByEmail` only read.
- [`lead.go`, `form.go`] Read and write `app.leads`, `app.lead_events` and `app.forms`.
- [`postgres.go`, `lead.go`, `form.go`] Queries run on the transaction carried by the context, if there is one, and otherwise directly on the pool.

## Verification

- Run: `go test ./db/storage/...` (needs Docker: `postgres_test.go:TestMain` starts a `postgres:18.7-alpine3.24` container and migrates it with `db.Migrate`)
