# cmd

## Overview
`cmd` holds the module's executables. It has no Go files of its own. `app` is the HTTP server for the auth, account, lead and form APIs and the web frontend. `bundle` is the OpenAPI bundler and code generator that produces `api/gen`; package `api` embeds its `index.html`, `openapi.json` and `openapi.yaml`, and `app` serves them at `/docs/`.

## Subdirectories & Boundaries
- app: [./app/README.md](./app/README.md) - HTTP server. It is configured with `LOG_LEVEL`, `PORT`, `DATABASE_URL`, `JWT_SECRET`, `JWT_TTL` and `DB_MAX_OPEN_CONNS`, runs DB migrations at startup, and serves the API under `/api/`, the frontend at `/`, `GET /healthz` and `GET /docs/`. The `-healthcheck` flag gives container probes a way to check it.
- bundle: [./bundle/README.md](./bundle/README.md) - CLI (`-in`, `-out`, `-pkg`) that bundles `api/docs/openapi.yaml` and writes `openapi.yaml`, `openapi.json`, Go models, the Go client SDK and the Redoc `index.html` into `api/gen` (run by `make openapi`).
