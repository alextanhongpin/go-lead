# domain

## Overview

Package `domain` contains core domain entities, business rules, invariants, and domain cause errors. It has no dependencies on web frameworks, databases, or outer layers (`usecase`, `db/storage`, `api`, `adapter`). Its only third-party import is `github.com/alextanhongpin/errors` (`cause`, `codes`), used in `errors.go`.

## Interface

### Types

- [`user.go:User`] Core entity for user accounts: `ID`, `Username`, `Email`, `CreatedAt`, `UpdatedAt`.
- [`lead.go:Lead`] A lead: contact details, `Source`, `Campaign`, `Message`, `Status`, `Value`, `Score`, `FollowUpOn`, `LastContactedAt`. `FormID` is the form it came through, if any.
- [`lead.go:LeadStatus`, `LeadSource`, `LeadEventKind`, `LeadSort`] String enums with `Valid`. The stages in order: new, contacted, qualified, proposal, won, lost.
- [`lead.go:LeadEvent`] An entry on a lead's timeline. [`lead.go:LeadFilter`, `LeadCursor`] What to list, and where to go on. [`lead.go:LeadStats`] The dashboard numbers.
- [`form.go:Form`] A capture form: its public copy, the fields it asks for, and its counters.
- [`score.go:ScoreSignal`] One scoring rule: label, points, and whether the lead meets it.
- [`token.go:Token`] Domain representation of an issued auth token: `AccessToken`, `TokenType`, `ExpiresIn` (seconds, as set by `adapter.JWTIssuer`).

The types carry no serialization tags (`json`, `db`, ...): `api` maps them to `apiclientmodel` for the wire format, and `db/storage` maps them from `db/postgres` rows.

### Validation

- [`user.go:MaxUsernameLength`, `MinPasswordLength`, `MaxPasswordLength`] Constants: `32`, `8`, `72`.
- [`user.go:ValidateUsername`] `func ValidateUsername(username string) (string, error)`. Returns the trimmed username.
- [`user.go:ValidateEmail`] `func ValidateEmail(email string) (string, error)`. Returns the lowercased email.
- [`user.go:ValidatePassword`] `func ValidatePassword(password string) error`.
- [`lead.go:Lead.Normalize`, `form.go:Form.Normalize`] Trim, check and complete in place. [`form.go:Form.Accept`] Turns a visitor's answers into a lead.
- [`score.go:ScoreSignals`, `ScoreLead`] The rules, and their sum for a lead.
- [`lead.go:CleanText`] Drops NUL bytes and invalid UTF-8, which PostgreSQL rejects.

### Errors

Defined in [`errors.go`](./errors.go):
- User errors: `ErrUserNotFound` (404), `ErrUserExists` (409), `ErrInvalidUsername` (400), `ErrInvalidEmail` (400), `ErrInvalidPassword` (400).
- Lead and form errors: `ErrLeadNotFound`, `ErrFormNotFound` (404), `ErrLeadExists` (409), and one 400 error per rule (`ErrInvalidLeadName`, ...).
- Auth errors: `ErrInvalidCredentials` (401), `ErrInvalidToken` (401).

## Invariants

- [`user.go:ValidateUsername`] Trimmed username is non-empty and at most 32 runes, else `ErrInvalidUsername`.
- [`user.go:ValidateEmail`] Input must be exactly one bare address (no display name or surrounding spaces), else `ErrInvalidEmail`.
- [`user.go:ValidatePassword`] Length is between 8 and 72 bytes (bcrypt input limit), else `ErrInvalidPassword`.
- [`lead.go:Lead.Normalize`] A lead needs a name or an email; a missing name is taken from the email. It also computes the score, so call it before every write.
- [`score.go:ScoreSignals`] The points of all rules add up to 100, and every point can be explained to the user.
- [`lead.go:Lead.FillBlanks`] Never replaces a value that is already there.
- [`lead.go:LeadSort.Key`] Must match the sort expression in `db/queries/lead.sql`, or pages repeat or skip leads.
- [`form.go:Form.Accept`] If the form has services, the answer must be one of them, else `ErrInvalidLeadService`.
- [`form.go:Form.Normalize`] Drops blank and repeated services (ignoring case); at most 20, each at most 100 characters.
- [`form.go:Form.Accept`] Ignores answers to questions that the form does not ask.
- Text limits count runes, not bytes, to match `char_length` in the database; only the password limit counts bytes.
- [`errors.go:ErrLeadNotFound`, `ErrFormNotFound`] Returned both for a missing row and for another user's, so a response never reveals that it exists. Never 403.
- [`errors.go:ErrInvalidCredentials`] Returned for every login failure, so a caller cannot tell an unknown email from a wrong password.
- [`errors.go:ErrInvalidToken`] For a token that is well-formed and signed but no longer usable, for example because its user was deleted.

## Side Effects

- None.

## Verification

- Run: `go test ./domain`
