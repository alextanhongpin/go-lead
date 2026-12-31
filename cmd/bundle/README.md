# bundle

## Overview
`cmd/bundle` is a code-generation CLI (`package main`). It bundles the multi-file OpenAPI spec (by default `api/docs/openapi.yaml`) into one self-contained document, then uses `github.com/pb33f/libopenapi` to generate Go models, a Go client SDK and a static Redoc HTML page. `make openapi` runs it to produce `api/gen`.

## Interface
- `[main.go:main]`: entry point. Usage: `go run ./cmd/bundle -in api/docs/openapi.yaml -out api/gen -pkg apiclient` (see the `openapi` target in the root `Makefile`).
- Flags (`[main.go:main]`):
  | Flag | Default | Meaning |
  | --- | --- | --- |
  | `-in` | `api/docs/openapi.yaml` | root OpenAPI file |
  | `-out` | `api/gen` | output directory |
  | `-pkg` | `apiclient` | package name for generated Go code |
- `[main.go:run]`: `run(in, out, pkg string) error`, the bundle-and-generate pipeline.
- `[main.go:docsTmpl]`: `html/template` for the Redoc page. It loads `redoc@2.5.0` from cdn.jsdelivr.net and inlines the spec.
- Files written under `-out` (`[main.go:run]`):
  - `openapi.yaml`: the bundled spec
  - `openapi.json`: the bundled spec rendered as JSON
  - `<pkg>model/models.gen.go`: Go structs for the component schemas
  - `<pkg>/...`: client SDK files from `gosdk.Generate`
  - `index.html`: the Redoc docs page

## Invariants
- `BasePath` is `filepath.Dir(in)` and `AllowFileReferences` is true, so relative `$ref`s resolve against the root file's directory (`[main.go:run]`).
- Bundling is composed (`bundler.BundleBytesComposed`) with `StrictValidation: true`. External files are lifted into `#/components/*` so the generators get named types (`[main.go:run]`).
- Both generators share `golang.WithFormatMapping("date-time", "time.Time", "time")` (`[main.go:run]`).
- The models package name is always `pkg + "model"`; the client package is `pkg` (`[main.go:run]`).
- Any error is fatal through `log.Fatal`. Generator diagnostics are only logged and do not fail the run (`[main.go:main]`, `[main.go:run]`).
- The tool does not delete stale files in `-out`. `make openapi` first deletes every file under `api/gen` except the `README.md` files.
- The spec must define `components`: `v3.Model.Components.Schemas` is read without a nil check (`[main.go:run]`).

## Side Effects
- Reads the root spec and the files it references from disk (`[main.go:run]`).
- Creates directories (`0o755`) and writes or overwrites files (`0o644`) under `-out` (`[main.go:run]`).
- Logs each written path and every generator diagnostic through `log.Printf`.
- At generation time it makes no network calls. The generated `index.html` fetches Redoc from cdn.jsdelivr.net when a browser opens it (`[main.go:docsTmpl]`).

## Verification
- Run: `make openapi` (this directory has no tests; `make check-generated` regenerates and fails if the committed `api/gen` or `db/postgres` has drifted; whole repo: `go test ./...`)
