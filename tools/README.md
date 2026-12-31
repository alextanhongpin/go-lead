# tools

Separate Go module that pins the code-generation tools with `tool` directives. It has no Go code of its own.

- `sqlc`: run it from the repository root with `make sqlc`, or `go tool -modfile=tools/go.mod sqlc`.

## Invariants

- Tool dependencies stay out of the root `go.mod`, so they and the application cannot change each other's versions. In a shared module, `dbtx` raises `github.com/ncruces/go-sqlite3` above the version sqlc expects, and sqlc then prints an "unnecessarily importing" notice on every run.
- Not part of the server binary, and not matched by `./...` from the root.

## Upgrade

```sh
go get -modfile=tools/go.mod -tool github.com/sqlc-dev/sqlc/cmd/sqlc@vX.Y.Z
make generate
```
