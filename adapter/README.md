# adapter

## Overview

Package `adapter` provides concrete infrastructure adapters that satisfy application usecase ports: password hashing and token issuance. It depends on `domain` (for `domain.Token`) and third-party libraries (`golang.org/x/crypto/bcrypt`, `golang-jwt/jwt/v5`, `alextanhongpin/core/http/auth`), but never on `usecase`, `db/storage`, or `api`. `cmd/app/main.go` constructs both adapters.

## Interface

- [`hasher.go:PasswordHasher`] Bcrypt password hasher and verifier with a concurrency limit (semaphore). Satisfies `usecase.PasswordHasher` and `usecase.AuthPasswordHasher`.
- [`hasher.go:NewPasswordHasher`] `func NewPasswordHasher(cost, maxConcurrent int) (*PasswordHasher, error)`. Raises `maxConcurrent` to at least 1; returns bcrypt's error if `cost` is above bcrypt's maximum.
- [`hasher.go:Hash`] `func (h *PasswordHasher) Hash(ctx context.Context, password string) ([]byte, error)`.
- [`hasher.go:Compare`] `func (h *PasswordHasher) Compare(ctx context.Context, hash, password string) (bool, error)`.
- [`hasher.go:CompareDummy`] `func (h *PasswordHasher) CompareDummy(ctx context.Context, password string) error`. Does the work of `Compare` when no user matched, so login takes as long whether or not the account exists.
- [`hasher.go:DefaultHashConcurrency`] Default maximum concurrent bcrypt operations (`4`).
- [`jwt.go:JWTIssuer`] HS256 JWT bearer token issuer. Satisfies `usecase.TokenIssuer`. The exported `Now` field is the clock, which tests replace.
- [`jwt.go:NewJWTIssuer`] `func NewJWTIssuer(secret []byte, ttl time.Duration) (*JWTIssuer, error)`.
- [`jwt.go:Issue`] `func (i *JWTIssuer) Issue(userID int64) (*domain.Token, error)`.
- [`slug.go:SlugGenerator`] `NewSlug() string`: 26 random base32 characters (at least 128 bits), the public id of a form.
- [`jwt.go:TokenIssuerName`, `TokenType`, `MinSecretLength`, `DefaultTokenTTL`, `MaxTokenTTL`] Constants: `"go-lead"`, `"Bearer"`, `32`, `15m`, `24h`.

## Invariants

- [`hasher.go:Hash`, `Compare`, `CompareDummy`] Acquire a concurrency slot before computing bcrypt, so public signup and login bursts cannot starve the process of CPU. A caller waiting for a slot gives up with the context's error when its context is done.
- [`hasher.go:Compare`] A mismatch or a malformed hash is `(false, nil)`; the error is only ever the context's.
- [`hasher.go:Hash`] Returns bcrypt's `ErrPasswordTooLong` for a password over 72 bytes; `domain.ValidatePassword` enforces the same limit earlier.
- [`hasher.go:NewPasswordHasher`] The dummy hash uses the same cost as real hashes.
- [`jwt.go:NewJWTIssuer`] Rejects a secret shorter than `MinSecretLength` bytes and a TTL outside (0, `MaxTokenTTL`].
- [`jwt.go:Issue`] Rejects `userID <= 0`. Always sets `sub` (decimal user id), `iss`, `iat`, `nbf`, and `exp`; `ExpiresIn` is the TTL in seconds.
- [`jwt.go:TokenIssuerName`] `cmd/app/main.go` passes the same constant to `api.RequireAuth`, which rejects other issuers. Changing it invalidates tokens already issued.

## Side Effects

- [`hasher.go:NewPasswordHasher`] Spends one bcrypt hash at construction to compute the dummy hash.
- [`hasher.go:Hash`, `Compare`, `CompareDummy`] CPU-bound; may block while waiting for a slot.
- [`jwt.go:Issue`] Reads the clock through `Now`. No network, disk, or database access.

## Verification

- Run: `go test ./adapter/...`, or `go test ./...`
