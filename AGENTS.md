# AGENTS.md

go-lead ("Leadline") is a lead generation tool in Go, PostgreSQL and React: capture forms, scored leads, a pipeline, follow-ups and CSV import. It is based on go-postgres-template. Layers are `api` -> `usecase` -> `domain` <- `db/storage` -> `db/postgres`, with `adapter` providing infrastructure implementations, OpenAPI-first handlers (`api/docs`), and sqlc-generated queries (`db/queries`, `db/migrations`). The frontend is in `web` and is embedded in the binary.

## Make targets

- `make generate` (`make sqlc` + `make openapi` + `make web-types`): regenerate `db/postgres`, `api/gen` and `web/src/api/schema.gen.ts`
- `make check-generated`: regenerate and fail if generated code drifted
- `make test`, `make vet`, `make lint`: tests (the `cmd/app`, `db` and `db/storage` tests need Docker), go vet, golangci-lint
- `make lint-rules`: prove that the depguard layer rules in `.golangci.yml` reject illegal imports; run it after changing them
- `make up` / `make down`: start or stop the local database; `make run`: build the frontend and the server, and run it
- `make web`, `make web-dev`, `make web-test`: build the frontend (with type check), run it with hot reload, test it
- `make sql name=<name>`, `make schema`: new migration, dump `db/scripts/schema.sql` (Docker)

## Adding a table or API endpoint

Work from the database outwards and use leads as the worked example: migration, `db/queries`, `make sqlc`, `domain`, `usecase` (port and mock), `db/storage`, `api/docs`, `make openapi`, `api`, wiring in `cmd/app`, `make web-types`, then `web`. Add tests at each layer and run `make schema`.

## Layering

`make lint` rejects imports that break the layering (depguard rules in `.golangci.yml`). Fix the import; do not loosen a rule or add `//nolint` to get past it.

Business rules go in `domain`, orchestration and ports in `usecase`, SQL in `db/storage`, HTTP in `api`, other infrastructure in `adapter`.

## Conventions

- Every package has a `README.md` contract (behaviour, invariants, side effects). Update it in the same change as the code, and the root `README.md` routes table when routes change.
- `api/gen`, `db/postgres` and `web/src/api/schema.gen.ts` are generated and never hand-edited. Change `api/docs`, `db/migrations` or `db/queries` and run `make generate`.
- Ownership is enforced in SQL predicates; a row the caller may not see or change is 404, never 403.
- Never log tokens, passwords or Authorization headers.
- New migrations must sort after the newest one (`scripts/check-migration-order.sh`).
