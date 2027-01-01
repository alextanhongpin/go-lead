# api

## Overview

Go package `api`: the HTTP layer for the OpenAPI spec in `api/docs`. It decodes requests into the generated models in [`api/gen/apiclientmodel`](./gen/apiclientmodel/README.md), maps to usecase/domain requests, calls `AuthUsecase`, `UserUsecase`, `LeadUsecase` or `FormUsecase`, and formats JSON responses. It owns bearer-token authentication middleware, request logging middleware, healthcheck handling, cursor pagination encoding/decoding, and embeds the generated docs in `api/gen` so `cmd/app` can serve them at `/docs/`.

`api/docs/` holds the hand-written, multi-file OpenAPI source (`openapi.yaml`, `paths/`, `components/`). It contains no Go code. `make openapi` (`cmd/bundle`) bundles it into `api/gen`.

## Interface

- [`embed.go:Docs`] `var Docs embed.FS` holding `gen/index.html`, `gen/openapi.json` and `gen/openapi.yaml`.
- [`auth.go:AuthUsecase`] Interface the auth handlers depend on: `Signup(ctx, usecase.CreateUserRequest) (*usecase.SignupResult, error)` and `Login(ctx, usecase.LoginRequest) (*domain.Token, error)`. `*usecase.AuthUsecase` and `*usecasemock.AuthUsecase` satisfy it.
- [`auth.go:NewAuthHandler`] `func NewAuthHandler(auth AuthUsecase, logger *slog.Logger) *AuthHandler`. [`auth.go:AuthHandler.Register`] `Register(mux *http.ServeMux, limiter *RateLimiter)` mounts the public routes.
- [`me.go:UserUsecase`] Interface the `/me` handlers depend on: `FindUser(ctx, int64) (*domain.User, error)` and `DeleteUser(ctx, int64) error`. `*usecase.UserUsecase` and `*usecasemock.UserUsecase` satisfy it.
- [`me.go:NewMeHandler`] `func NewMeHandler(users UserUsecase, logger *slog.Logger) *MeHandler`. [`me.go:MeHandler.Register`] `Register(mux *http.ServeMux, requireAuth Middleware)` mounts the protected routes behind the given middleware.

  | Route | Handler | Auth |
  |---|---|---|
  | `POST /auth/signup` | `AuthHandler.Signup`: 201 `{"data": {"user": User, "token": Token}}` | Public |
  | `POST /auth/login` | `AuthHandler.Login`: 200 `{"data": Token}` | Public |
  | `GET /me` | `MeHandler.GetMe`: 200 `{"data": User}` | Bearer JWT |
  | `DELETE /me` | `MeHandler.DeleteMe`: 204 | Bearer JWT |

  `Token` is `{access_token, token_type: "Bearer", expires_in}` with `expires_in` in seconds.
- [`lead.go:LeadUsecase`, `form.go:FormUsecase`] Interfaces the lead and form handlers depend on. `*usecase.LeadUsecase`, `*usecase.FormUsecase` and their mocks satisfy them.
- [`lead.go:NewLeadHandler`, `form.go:NewFormHandler`] Return handlers whose `Register(mux, requireAuth)` (forms also take the `*RateLimiter`) mounts the routes below. Paths are relative to the `/api` prefix that `cmd/app` adds; the spec in `api/docs` has the request and response schemas.

  | Route | Response | Auth |
  |---|---|---|
  | `GET /leads` | 200 `{data: [Lead], next_cursor}`; query `q` (name, email, company, service), `status`, `source`, `form_id`, `due_by`, `sort` (`recent`, `score`, `due`), `limit`, `cursor` | Bearer JWT |
  | `POST /leads` | 201 `Lead`; 409 `lead/exists` if the caller already has the email | Bearer JWT |
  | `POST /leads/import` | 200 `{created, duplicates, invalid: [{row, code, message}]}` for 1-1000 leads; `row` counts from 0 | Bearer JWT |
  | `GET /leads/export` | 200 CSV; the same filters as the list | Bearer JWT |
  | `GET /leads/{id}` | 200 `Lead` with `signals`, the rules behind its score | Bearer JWT |
  | `PATCH /leads/{id}` | 200 `Lead`; a field left out stays, `follow_up_on: ""` clears the date | Bearer JWT |
  | `DELETE /leads/{id}` | 204 | Bearer JWT |
  | `GET /leads/{id}/events` | 200 `{data: [LeadEvent], next_cursor}`, newest first | Bearer JWT |
  | `POST /leads/{id}/events` | 201 `LeadEvent`; kind `note`, `call`, `email` or `meeting` | Bearer JWT |
  | `GET /stats` | 200 `LeadStats`; `tz` is the IANA timezone that decides what "today" is | Bearer JWT |
  | `GET /forms`, `POST /forms` | 200 `{data: [Form], next_cursor}`, 201 `Form` | Bearer JWT |
  | `PUT /forms/{id}`, `DELETE /forms/{id}` | 200 `Form`, 204 | Bearer JWT |
  | `GET /public/forms/{slug}` | 200 `PublicForm`; counts a view | Public |
  | `POST /public/forms/{slug}/submissions` | 204, whether the email was new or not; 400 `lead/invalid_service` if the form has services and none of them was chosen | Public |

- [`middleware.go:Middleware`] `type Middleware = func(http.Handler) http.Handler`.
- [`middleware.go:RequireAuth`] `func RequireAuth(secret []byte, issuer string) Middleware`. [`middleware.go:OptionalAuth`] Same signature; lets requests with no bearer token through anonymously (no route uses it now). Wrapped handlers read the caller with `api.UserID(ctx)`. Rejection is logged with a fixed reason; successful auth calls `api.SetUserID`.
- [`ratelimit.go:NewRateLimiter`] `func NewRateLimiter(proxyHops int) *RateLimiter`. `Limit(Limit) Middleware` counts per client; the limits of the public routes are at the top of the file.
- [`authctx.go:UserID`, `authctx.go:WithUserID`] Carries the authenticated user id through request context.
- [`health.go:HealthHandler`] `func HealthHandler(p Pinger, timeout time.Duration) http.Handler`; `Pinger` is `PingContext(ctx) error`, satisfied by `*sql.DB`. Responds with 200 `{"status":"ok"}` or 503 `{"status":"unavailable"}` based on a database ping. Mounted by `cmd/app` at `GET /healthz`.
- [`requestlog.go:RequestLogMiddleware`] `func RequestLogMiddleware(logger *slog.Logger) func(http.Handler) http.Handler`. Root middleware logging one structured line per request, managing `X-Request-Id` (`RequestIDHeader`).
- [`requestlog.go:RequestID`, `requestlog.go:SetUserID`] Read the request id, and record the authenticated user id for the log line; outside `RequestLogMiddleware` they return `""` and do nothing.
- [`pagination.go:PageRequest`, `pagination.go:NextPage`, `pagination.go:EncodeCursor`, `pagination.go:DecodeCursor`] Keyset cursor encoding/decoding and paging. Limits are `DefaultListLimit` (20) and `MaxListLimit` (100); bad input, including a limit of 0, returns `ErrInvalidLimit` or `ErrInvalidCursor`. Handlers pass `DefaultListLimit` when the client sends no limit.
- [`http.go:ErrInvalidJSON`, `http.go:ErrMissingField`, `http.go:ErrInvalidID`, `http.go:ErrInvalidQuery`] `cause` errors with `codes.BadRequest`.
- [`http.go:data`, `http.go:pathID`, `http.go:queryInt`] Shared response envelope and parameter helpers.
- Subdirectories: [`./gen/README.md`](./gen/README.md) (generated spec, docs, client and models).

## Invariants

- [`middleware.go:RequireAuth`] Requires valid HS256 JWT with exp, iss equal to the `issuer` argument, and positive int64 sub. Calls `api.WithUserID`. It does not check that the user still exists. `cmd/app` passes [`adapter.TokenIssuerName`](../adapter/README.md), whose value is `"go-lead"`.
- [`middleware.go:RequireAuth`] The 401 `WWW-Authenticate` header is `Bearer` when no token was sent and `Bearer error="invalid_token"` when the token was rejected (RFC 6750).
- [`middleware.go:OptionalAuth`] Lets anonymous callers through; invalid tokens are rejected with 401.
- [`me.go:MeHandler.fail`, `base.go:ownerHandler.owned`] If the token's user no longer exists (`domain.ErrUserNotFound`), returns 401 `auth/invalid_token`.
- [`base.go:decode`] Bodies are decoded with `request.WithRequired()`: an empty or malformed body is 400 `request/invalid_json`. Missing fields decode to zero values and are left to usecase validation, except that `PUT /forms/{id}` and `POST /forms` reject a missing flag with 400 `request/missing_field`.
- [`auth.go:AuthHandler.Login`] Missing email/password returns 401 `auth/invalid_credentials`.
- [`base.go:ownerHandler.owned`] Passes the caller's id to every lead and form handler. Ownership is enforced in SQL: another user's lead or form is **404, never 403** (`lead/not_found`, `form/not_found`).
- [`lead.go:safeCell`] Export puts `'` before a cell that a spreadsheet would run as a formula, because form answers come from strangers.
- [`form.go:FormHandler.submitForm`] A submission with the hidden `fax` field filled in gets the usual 204 and is dropped. Bodies are limited to 64 KB. Rate limited.
- [`ratelimit.go:RateLimiter`] A request over the limit gets 429 `request/too_many` with `Retry-After`, before its body is read. Refused requests do not extend the wait. Counts are in memory, per instance and for at most 100,000 clients per limit.
- [`ratelimit.go:RateLimiter.client`] `X-Forwarded-For` is trusted only for the last `proxyHops` entries; with 0 it is ignored, and the first request that has it logs a warning.
- [`form.go:FormHandler.viewForm`] A public form never exposes its owner, internal name or counters. A closed form is 404.
- [`pagination.go:PageRequest`, `pagination.go:NextPage`] Handlers handle cursor decoding and pagination logic here; usecases receive a plain `afterID` and a fetch size of `limit+1`, the extra row showing whether another page exists.
- [`requestlog.go:validRequestID`] An incoming `X-Request-Id` is reused only if it is 1-128 characters of `[A-Za-z0-9._-]`; otherwise a new one is generated.
- [`requestlog.go:RequestLogMiddleware`, `middleware.go:rejectReason`] Request and token-rejection logs never contain headers, query strings, bodies or tokens.

## Side Effects

- [`requestlog.go:RequestLogMiddleware`] Writes one log line per request (info, or error for 5xx) and sets the `X-Request-Id` response header.
- [`middleware.go:rejectBearer`] Logs a warning for each rejected bearer token through `slog.Default`, not an injected logger.
- [`auth.go`, `me.go`, `lead.go`, `form.go`] Handler errors are logged through the injected `*slog.Logger` (`handler.BaseHandler.Next`).
- [`health.go:HealthHandler`] Pings the database on every call. All other persistence is delegated to the injected usecases.

## Verification

- Run: `go test ./api/...`, or `go test ./...`
