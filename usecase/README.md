# usecase

## Overview

Go package `usecase`: application business logic and orchestration between HTTP handlers (`api`), domain entities (`domain`), and persistence (`db/storage`). It defines usecase request/result types, orchestrates domain invariants and validations, and declares port interfaces for persistence, password hashing, and token issuance. Non-test code does not import `apiclientmodel`, `db/storage`, or `adapter`; depguard enforces it (`.golangci.yml`).

## Interface

- [`user.go:CreateUserRequest`] `{ Username string, Email string, Password string }`.
- [`auth.go:LoginRequest`] `{ Email string, Password string }`.
- [`auth.go:SignupResult`] `{ User domain.User, Token domain.Token }`.
- [`lead.go:CreateLeadRequest`, `UpdateLeadRequest`] The fields of a lead; in an update a nil pointer leaves the field alone, and a pointer to a nil `FollowUpOn` clears it.
- [`lead.go:ImportResult`] `{ Created, Duplicates int, Invalid []InvalidRow }`; `InvalidRow.Row` counts from 0.
- [`form.go:SaveFormRequest`, `SubmitFormRequest`] A form's content, and a visitor's answers.
- [`user.go:UserRepository`] Persistence port: `CreateUser(ctx, username, email, passwordHash string) (*domain.User, error)`, `FindUser(ctx, id int64) (*domain.User, error)`, `DeleteUser(ctx, id int64) error`, and the embedded `CredentialsRepository`. Implementations must return `domain.ErrUserNotFound` for missing rows and `domain.ErrUserExists` for unique violations.
- [`auth.go:CredentialsRepository`] `FindCredentialsByEmail(ctx, email string) (id int64, hash string, err error)`. The only port that exposes a password hash. Matches the email case-insensitively and returns `domain.ErrUserNotFound` when there is no match.
- [`user.go:PasswordHasher`] Hasher port: `Hash(ctx, password string) ([]byte, error)`.
- [`auth.go:UserCreator`] Port `Signup` creates users through: `CreateUser(ctx, req CreateUserRequest) (*domain.User, error)`. `*UserUsecase` satisfies it.
- [`auth.go:AuthPasswordHasher`] Auth hasher port: embeds `PasswordHasher` plus `Compare(ctx, hash, password) (bool, error)` and `CompareDummy(ctx, password) error`.
- [`auth.go:TokenIssuer`] Token issuer port: `Issue(userID int64) (*domain.Token, error)`.
- [`user.go:NewUserUsecase`] `func NewUserUsecase(repo UserRepository, hasher PasswordHasher) *UserUsecase`. Methods: `CreateUser`, `FindUser`, `DeleteUser`.
- [`auth.go:NewAuthUsecase`] `func NewAuthUsecase(users UserCreator, creds CredentialsRepository, hasher AuthPasswordHasher, issuer TokenIssuer) *AuthUsecase`. Methods: `Signup`, `Login`.
- [`lead.go:LeadRepository`] Persistence port for leads and their timeline, with a `Transactor` (`RunInTx`). `LockLead` and `LockLeadByEmail` lock the row until the transaction ends.
- [`form.go:FormRepository`, `SlugGenerator`] Persistence port for forms, and the source of their public identifiers.
- [`lead.go:NewLeadUsecase`] Methods: `Create`, `Import`, `Get`, `List`, `Update`, `Delete`, `LogEvent`, `ListEvents`, `Stats`. `Now` can be replaced in tests.
- [`form.go:NewFormUsecase`] Methods: `Create`, `List`, `Update`, `Delete` for the owner, and `View`, `Submit` for visitors.
- Subdirectories: [`./usecasemock/README.md`](./usecasemock/README.md) (test mocks).

## Invariants

- [`user.go:CreateUser`] Validates username, email, and password via `domain` validators. Password must be 8–72 bytes; hashed through `PasswordHasher` before reaching repository. The repository receives the trimmed username and lowercased email the validators return.
- [`auth.go:Signup`] Validates as `CreateUser` does, then issues a token for the new user. The two steps are not atomic: if `Issue` fails, the error is returned and the created user is not removed.
- [`auth.go:Login`] Every credential failure returns `domain.ErrInvalidCredentials`. When no user matches, password is confirmed against a dummy hash to prevent timing attacks.
- [`user.go:FindUser`, `user.go:DeleteUser`] `id <= 0` returns `domain.ErrUserNotFound` without calling the repository.
- [`lead.go`, `form.go`] The owner's id is always an explicit argument, and ownership is enforced by the repository's queries. An id of 0 or less is not found without a query. Content is validated first.
- [`lead.go:Update`, `LogEvent`] Read, change and write run in one transaction on a locked row, so concurrent edits do not undo each other. A change of stage adds a `status` event.
- [`lead.go:LogEvent`] A call, email or meeting stamps `LastContactedAt` and moves a `new` lead to `contacted`. A note does neither.
- [`lead.go:Import`] At most 1000 rows. Invalid rows are reported and duplicates skipped; neither stops the others. Every imported lead starts as `new`.
- [`form.go:Submit`] If the owner already has the email, the submission is added to that lead's timeline and fills only its blank fields (a second service request keeps the first `Service` and shows the new one on the timeline), so a stranger cannot overwrite a lead. The caller is not told which case it was. An insert that loses a race for the same email is retried once.
- [`form.go:Update`] Keeps the slug, so published links go on working. Deleting a form keeps its leads.
- [`lead.go:Stats`] Returns every stage (zeros included) and the last 30 days in the given timezone.
- The password hash is never part of `domain.User`, `domain.Token`, or `SignupResult`.

## Side Effects

- Persistence, hashing, and token issuance are delegated to the injected repository, hasher, and token issuer interfaces.
- [`auth.go:Login`] Logs the outcome through the default `slog` logger: warn `login failed` with `reason` `unknown_user` or `wrong_password` (the latter with `user_id`), info `login succeeded` with `user_id`. The email, password, and token are never logged. Hasher, repository, and issuer errors are returned without a log line of their own; `login succeeded` is logged before the token is issued.

## Verification

- Run: `go test ./usecase/...`, or `go test ./...`
