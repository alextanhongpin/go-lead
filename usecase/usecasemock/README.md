# usecasemock

## Overview

Hand-written test doubles for the `usecase` package. `api` tests use `AuthUsecase`, `UserUsecase`, `LeadUsecase` and `FormUsecase` to drive the handlers without a database. `usecase` tests use `UserRepository`, `LeadRepository`, `FormRepository`, `CredentialsRepository` and `TokenIssuer` to exercise the business logic without storage.

## Interface

- [`user.go:ErrNotImplemented`] `errors.New("usecasemock: not implemented")`.
- [`user.go:UserUsecase`] Mocks `*usecase.UserUsecase` through fields `CreateUserFunc`, `FindUserFunc`, `DeleteUserFunc`, with matching methods. Satisfies `api.UserUsecase` and `usecase.UserCreator`.
- [`user.go:UserRepository`] Mocks `usecase.UserRepository` through fields `CreateUserFunc`, `FindUserFunc`, `DeleteUserFunc`, `FindCredentialsByEmailFunc`, with matching methods.
- [`lead.go:LeadUsecase`, `LeadRepository`; `form.go:FormUsecase`, `FormRepository`] Mocks with one `...Func` field per method. They satisfy `api.LeadUsecase`, `usecase.LeadRepository`, `api.FormUsecase` and `usecase.FormRepository`.
- [`auth.go:AuthUsecase`] Mocks `*usecase.AuthUsecase` through `SignupFunc` and `LoginFunc`. Satisfies `api.AuthUsecase`.
- [`auth.go:TokenIssuer`] Mocks `usecase.TokenIssuer` through `IssueFunc`. [`auth.go:CredentialsRepository`] Mocks `usecase.CredentialsRepository` through `FindCredentialsByEmailFunc`.

## Invariants

- [`user.go:UserUsecase.CreateUser`] Calling a method whose `...Func` field is nil returns `ErrNotImplemented` (and zero values), so a test cannot pass by accident. The same holds for every method on every mock in this package.
- Method signatures must stay in sync with the usecase types. Compile-time assertions in this package cover the ports (`usecase.UserCreator`, `usecase.UserRepository`, `usecase.CredentialsRepository` in `user.go`; `usecase.LeadRepository` in `lead.go`; `usecase.FormRepository` in `form.go`; `usecase.TokenIssuer`, `usecase.CredentialsRepository` in `auth.go`). Those in `api` tests cover the handler interfaces (`api.AuthUsecase` in `api/auth_test.go`, `api.UserUsecase` in `api/me_test.go`, `api.LeadUsecase` in `api/lead_test.go`, `api.FormUsecase` in `api/form_test.go`). They fail the build on a mismatch.

## Side Effects

- None

## Verification

- Run: `go test ./...`
