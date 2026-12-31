#!/usr/bin/env bash
# Fails if a migration added relative to the base branch has a version that
# sorts before the newest migration already on the base branch. db.Strict is on,
# so a database that applied the newer migration would refuse to start.
#
# Usage: scripts/check-migration-order.sh [base-ref]   (default: origin/master)
# Fix: rename the new file with a fresh timestamp (the leading digits).
set -euo pipefail

base="${1:-origin/master}"
dir="db/migrations"

if ! git rev-parse --verify --quiet "$base" >/dev/null; then
  echo "check-migration-order: base ref $base not found (fetch it, or use fetch-depth: 0 in CI)" >&2
  exit 2
fi

version() { basename "$1" | sed -E 's/^([0-9]+)_.*/\1/'; }

newest=$(git ls-tree --name-only "$base" "$dir/" | grep '\.sql$' | while read -r f; do version "$f"; done | sort | tail -n1)
if [ -z "$newest" ]; then
  echo "check-migration-order: no migrations on $base; nothing to check"
  exit 0
fi

status=0
while read -r f; do
  [ -z "$f" ] && continue
  v=$(version "$f")
  if [[ "$v" < "$newest" ]]; then
    echo "ERROR: $f (version $v) sorts before the newest migration on $base ($newest)." >&2
    echo "       Rename it with a newer timestamp so it applies after $newest." >&2
    status=1
  fi
done < <(git diff --name-only --diff-filter=A "$base"...HEAD -- "$dir/*.sql")

[ "$status" -eq 0 ] && echo "check-migration-order: ok (newest on $base: $newest)"
exit "$status"
