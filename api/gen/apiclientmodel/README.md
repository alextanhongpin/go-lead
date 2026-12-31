# apiclientmodel

## Overview

Generated Go models for the OpenAPI component schemas, written by `cmd/bundle` (package name `pkg + "model"`). They are the HTTP wire types: only [`api`](../../README.md) imports them, decoding requests into them and mapping `domain` and `usecase` types to them for responses. `usecase` and `db/storage` do not use them. Regenerate with `make openapi`.

## Interface

- [`models.gen.go:User`] `ID int64`, `Username`, `Email string`, `CreatedAt`, `UpdatedAt time.Time` (JSON `id`, `username`, `email`, `created_at`, `updated_at`).
- [`models.gen.go:CreateUserRequest`] `Username`, `Email`, `Password string`.
- [`models.gen.go:LoginRequest`] `Email`, `Password string`.
- [`models.gen.go:Token`] `AccessToken`, `TokenType string`, `ExpiresIn int64` (seconds).
- [`models.gen.go:SignupResult`] `User User`, `Token Token`.
- [`models.gen.go`] Leads: `Lead`, `LeadList`, `CreateLeadRequest`, `UpdateLeadRequest`, `ImportLeadsRequest`, `ImportResult`, `InvalidRow`, `ScoreSignal`, `LeadEvent`, `LeadEventList`, `CreateLeadEventRequest`, `LeadStats`.
- [`models.gen.go`] Forms: `Form`, `FormList`, `SaveFormRequest`, `PublicForm`, `SubmitFormRequest`.
- [`models.gen.go:Error`] `Code`, `Message string`; optional `Body`, `Query`, `Path map[string]any`.

## Invariants

- [`models.gen.go:User`] Has no password field, so a password hash cannot be serialised in a response.
- [`models.gen.go:CreateUserRequest`] `Password` is write-only per the spec; the field comments document trimming and the 72-byte limit, which [`usecase`](../../../usecase/README.md) enforces through `domain` validators.
- [`models.gen.go`] Generated, although the file has no `DO NOT EDIT` header: change `api/docs/components/schemas/*.yaml` and run `make openapi`; never hand-edit.

## Side Effects

- None

## Verification

- Run: `go test ./...` and `make check-generated`
