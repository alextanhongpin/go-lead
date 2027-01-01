# app

## Overview
`cmd/app` is the HTTP server binary (`package main`). It reads its configuration from environment variables, runs database migrations, opens a pooled PostgreSQL connection, wires the storage, adapter, usecase and API layers together, and serves the auth, account (`/me`) lead and form APIs, the web frontend, a health endpoint and the embedded OpenAPI docs. The `-healthcheck` flag turns the binary into a probe for container healthchecks, which matters because the distroless image has no curl or wget.

## Interface
- `[main.go:main]`: entry point. Built and run by `make run` (`go build -o ./tmp/main ./cmd/app`).
- `[main.go:flag healthcheck]`: `-healthcheck` sends `GET http://127.0.0.1:$PORT/healthz` and exits 0 on HTTP 200, otherwise 1. It does not start the server or open a database connection itself (the `/healthz` handler it calls pings the database).
- Environment variables:
  | Variable | Required | Default | Source |
  | --- | --- | --- | --- |
  | `LOG_LEVEL` | no | `info` | `[main.go:parseLogLevel]`; `debug`, `info`, `warn` or `error` (case-insensitive) |
  | `PORT` | no | `8080` | `[main.go:main]` (`cmp.Or`) |
  | `DATABASE_URL` | yes | (none) | `[main.go:main]` |
  | `JWT_SECRET` | yes, at least 32 bytes | (none) | `[main.go:main]` -> `adapter.NewJWTIssuer` |
  | `JWT_TTL` | no | `15m` (`adapter.DefaultTokenTTL`) | `[main.go:envDuration]`; a `time.ParseDuration` value in (0, 24h] |
  | `TRUSTED_PROXY_HOPS` | no | `0` | `[main.go:envProxyHops]` -> `api.NewRateLimiter`; 0 to 10 |
  | `DB_MAX_OPEN_CONNS` | no | `25` (`[main.go:defaultMaxOpenConns]`) | `[main.go:envInt]` |
- HTTP routes (`[main.go:newHandler]`). The API is mounted under `/api/`, so its paths cannot collide with the frontend's:
  - `POST /auth/signup` and `POST /auth/login` from `api.NewAuthHandler(authUC, logger).Register(mux, limiter)`.
  - `GET /me` and `DELETE /me` from `api.NewMeHandler(users, logger).Register(mux, api.RequireAuth(secret, adapter.TokenIssuerName))`. Both handlers are defined in the `api` package, not here.
  - `/leads`, `/stats`, `/forms` and `/public/forms` from `api.NewLeadHandler` and `api.NewFormHandler`. Their repositories share the Postgres adapter's `*dbtx.DB`, so a submission and its lead are one transaction.
  - Outside the prefix, `GET /` -> `web.Handler()`, the embedded frontend.
  - `GET /healthz` -> `api.HealthHandler(conn, 2*time.Second)` (`[main.go:newHandler]`).
  - `GET /docs/` -> static file server over `fs.Sub(api.Docs, "gen")`, with `/docs/` stripped (`[main.go:newHandler]`). `api.Docs` embeds only `index.html`, `openapi.json` and `openapi.yaml`.
- The API and the site mux are each wrapped in `api.RequestLogMiddleware(logger)` (inside `StripPrefix`, so the log has the matched pattern), so every route (including `/healthz` and `/docs/`) gets `X-Request-Id` and a request log line.
- Internal helpers: `[main.go:newHandler]` (wires storage, usecases, routes and the request log on a database pool; `main` and the end-to-end test share it), `[main.go:parseLogLevel]` (maps `LOG_LEVEL` to a `slog.Level`), `[main.go:fatal]` (logs with `slog` at error level, then `os.Exit(1)`), `[main.go:envInt]` (parses a positive int env var with a fallback), `[main.go:envDuration]` (parses a duration env var with a fallback), `[main.go:probe]` (healthcheck client with a 3s timeout).
- Dependencies wired here: `db.Migrate`, `storage.NewPostgres`, `adapter.NewPasswordHasher`, `adapter.NewJWTIssuer`, `usecase.NewUserUsecase`, `usecase.NewAuthUsecase`, `usecase.NewLeadUsecase`, `usecase.NewFormUsecase`, `storage.NewLeadRepository`, `storage.NewFormRepository`, `adapter.SlugGenerator`, `web.Handler`, `api.NewAuthHandler`, `api.NewMeHandler`, `api.NewLeadHandler`, `api.NewFormHandler`, `api.RequireAuth`, `api.RequestLogMiddleware`, `api.HealthHandler`, `server.ListenAndServe` (`github.com/alextanhongpin/core/http/server`), driver `github.com/lib/pq`.

## Invariants
- `LOG_LEVEL` is parsed first; an unknown value is fatal (logged at error with the default info level). The logger is a JSON handler on stderr and is also installed as `slog.Default()`, which `usecase` and `api` log through.
- The process exits with status 1 if `DATABASE_URL` or `JWT_SECRET` is empty, if `JWT_SECRET` is shorter than 32 bytes, or if `JWT_TTL` is not a valid duration greater than 0 and at most 24h (`[main.go:main]`).
- One `adapter.PasswordHasher` (bcrypt default cost, 4 concurrent operations) is shared by signup, login and `CreateUser`, so the cap covers all public bcrypt work (`[main.go:main]`).
- `DB_MAX_OPEN_CONNS` must parse as an integer greater than 0. A non-integer, zero or negative value is fatal (`[main.go:envInt]` returns `strconv.ErrRange` for `n <= 0`).
- Startup order is fixed: env validation, then `db.Migrate(dsn)`, then `sql.Open`, then a 5s `PingContext`, then route registration, then listen. Any failure along the way is fatal (`[main.go:main]`).
- `TRUSTED_PROXY_HOPS` must be an integer from 0 to 10; anything else is fatal.
- Pool settings: `SetMaxOpenConns` and `SetMaxIdleConns` both equal `DB_MAX_OPEN_CONNS`, `ConnMaxLifetime` is 30m and `ConnMaxIdleTime` is 5m (`[main.go:main]`).
- The `-healthcheck` path exits before reading `DATABASE_URL` or `JWT_SECRET`, but after `LOG_LEVEL` is parsed, so an invalid `LOG_LEVEL` also fails the probe (`[main.go:main]`).
- `/docs/` assets come from the embedded `api.Docs` FS (subdirectory `gen`). They are produced by `make openapi` (`../bundle/README.md`) and must exist when the binary is built.

## Side Effects
- Creates the database if it is missing and applies pending migrations against `DATABASE_URL` on every startup (`[main.go:main]` -> `db.Migrate`).
- Opens and pings a PostgreSQL connection pool (`[main.go:main]`).
- Listens on TCP `:$PORT` until SIGINT or SIGTERM, then shuts down gracefully (`[main.go:main]` -> `server.ListenAndServe`, which also sets 5s read and write timeouts).
- Writes JSON logs to stderr through `slog.Default()`; `[main.go:fatal]` calls `os.Exit(1)`.
- In `-healthcheck` mode, makes an outbound HTTP request to `127.0.0.1:$PORT/healthz` (`[main.go:probe]`).

## Verification
- Run: `go test ./cmd/app/...` (whole repo: `go test ./...` or `make test`). `[e2e_test.go:TestEndToEnd]` needs Docker: it sends signup, login, `/me`, form and lead requests through `newHandler` to a real PostgreSQL.
