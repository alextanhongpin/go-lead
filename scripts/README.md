# scripts

## Overview

Repository maintenance scripts, both run by `.github/workflows/ci.yml`.

`check-depguard.sh` proves that the depguard layer rules in [`.golangci.yml`](../.golangci.yml) reject illegal imports. A wrong glob or an outdated module path makes a rule match nothing while `make lint` stays green. CI runs it in the `lint` job.

`check-migration-order.sh` guards the order of [`db/migrations`](../db/migrations/README.md): dbmate runs with `db.Strict` on, so a database that already applied a newer migration would refuse to start if an older-versioned one were merged later. CI runs it in the `migration-order` job.

## Interface

- [`check-migration-order.sh`] `scripts/check-migration-order.sh [base-ref]`. `base-ref` defaults to `origin/master`.
- [`check-migration-order.sh`] Exit codes: `0` order is fine; `1` at least one added migration sorts before the newest on `base-ref`; `2` `base-ref` not found.
- To fix a migration order failure, rename the new file with a fresh timestamp (the leading digits).
- [`check-depguard.sh`] `scripts/check-depguard.sh`, or `make lint-rules`. No arguments; `GOLANGCI_LINT` overrides the binary. Exits `0` if every case gives the expected result, `1` otherwise.
- [`check-depguard.sh:cases`] One line per case: directory, `src` or `test`, import, and the rule that must reject it (or `ok`). Add a case when you add or change a rule.

## Invariants

- [`check-depguard.sh`] Every rule in `.golangci.yml` must have a case that it rejects, and every layer directory must hold Go files; otherwise it fails.
- [`check-depguard.sh`] It checks the rules, not this repository's code; `make lint` does that. It sees direct imports by file name only, so it cannot tell package `storage` from `storage_test`.
- [`check-depguard.sh`] Fails if golangci-lint reports a typecheck error, because depguard does not run on a package that does not load.
- [`check-migration-order.sh:dir`] Run it from the repository root: `db/migrations` is resolved relative to the working directory.
- [`check-migration-order.sh:version`] A version is the leading digits of the filename before the first `_`. Versions are compared as strings, so they must all have the same width (`YYYYMMDDHHMMSS`).
- Only committed files are checked: the script compares `base-ref...HEAD` and looks at files git reports as added (`--diff-filter=A`). Uncommitted migrations are not checked.
- The history must contain `base-ref` and its merge base with `HEAD`; in CI, check out with `fetch-depth: 0`.
- `base-ref` must hold at least one `.sql` migration. The script has a "nothing to check" branch for an empty base, but under `set -euo pipefail` the unmatched `grep` exits `1` first, with no message.

## Side Effects

- None on the repository. The result goes to stdout and errors to stderr.
- [`check-migration-order.sh`] Only reads git objects. It does not fetch.
- [`check-depguard.sh`] Writes temporary modules under `mktemp -d` and removes them on exit. It uses no network.

## Verification

- Run: `scripts/check-migration-order.sh origin/master` and `make lint-rules`
