#!/usr/bin/env bash
# Proves that the depguard layer rules in .golangci.yml fire. A wrong glob or an
# outdated module path makes a rule match nothing, and `make lint` stays green.
#
# Builds throwaway modules with one single-import file per case below, lints them
# with the real config, and compares the findings with the expected rules.
#
# Usage: scripts/check-depguard.sh   (needs golangci-lint v2 and go on PATH)
set -euo pipefail

cd "$(dirname "$0")/.."
lint="${GOLANGCI_LINT:-golangci-lint}"
module=$(go list -m)

# <directory> <src|test> <import> <rule that must reject it, or ok>
# A leading ./ in <import> stands for the module path.
cases='
domain              src  net/mail                                    ok
domain              src  github.com/alextanhongpin/errors/cause      ok
domain              src  github.com/alextanhongpin/errors/codes      ok
domain              src  database/sql                                core-stdlib
domain              src  net/http                                    core-stdlib
domain              src  github.com/google/uuid                      domain
domain              src  ./usecase                                   domain
domain              test ./domain                                    ok
domain              test ./usecase                                   domain-test
usecase             src  log/slog                                    ok
usecase             src  ./domain                                    ok
usecase             src  ./internal/clock                            ok
usecase             src  database/sql                                core-stdlib
usecase             src  net/http                                    core-stdlib
usecase             src  golang.org/x/crypto/bcrypt                  usecase
usecase             src  github.com/alextanhongpin/dbtx              usecase
usecase             src  github.com/alextanhongpin/errors/cause      usecase
usecase             src  ./adapter                                   usecase
usecase             src  ./api                                       usecase
usecase             src  ./api/gen/apiclientmodel                    usecase
usecase             src  ./db/storage                                usecase
usecase             src  ./usecase/usecasemock                       usecase
usecase             test ./usecase                                   ok
usecase             test ./usecase/usecasemock                       ok
usecase             test ./adapter                                   ok
usecase             test ./db/storage                                usecase-test
usecase             test ./api                                       usecase-test
usecase/usecasemock src  ./usecase                                   ok
usecase/usecasemock src  ./domain                                    ok
usecase/usecasemock src  ./db/storage                                usecasemock
db/storage          src  database/sql                                ok
db/storage          src  github.com/alextanhongpin/dbtx              ok
db/storage          src  ./domain                                    ok
db/storage          src  ./db/postgres                               ok
db/storage          src  net/http                                    storage
db/storage          src  github.com/alextanhongpin/errors/cause      storage
db/storage          src  github.com/alextanhongpin/dbtx/testing/dbtest storage
db/storage          src  ./db                                        storage
db/storage          src  ./usecase                                   storage
db/storage          src  ./adapter                                   storage
db/storage          src  ./api                                       storage
db/storage          test ./db                                        ok
db/storage          test ./usecase                                   ok
db/storage          test ./api                                       storage-test
db/storage          test ./cmd/app                                   storage-test
db                  src  github.com/amacneil/dbmate/v2/pkg/dbmate    ok
db                  src  ./domain                                    migrations
db                  src  ./db/storage                                migrations
adapter             src  net/http                                    ok
adapter             src  github.com/stripe/stripe-go                 ok
adapter             src  ./domain                                    ok
adapter/mail        src  ./adapter                                   ok
adapter             src  github.com/alextanhongpin/errors/cause      adapter
adapter             src  ./usecase                                   adapter
adapter/mail        src  ./usecase                                   adapter
adapter             src  ./db/storage                                adapter
adapter             src  ./api                                       adapter
api                 src  net/http                                    ok
api                 src  ./domain                                    ok
api                 src  ./usecase                                   ok
api                 src  ./api/gen/apiclientmodel                    ok
api                 src  database/sql                                api
api                 src  github.com/alextanhongpin/dbtx              api
api                 src  ./api/gen/apiclient                         api
api                 src  ./usecase/usecasemock                       api
api                 src  ./adapter                                   api
api                 src  ./db                                        api
api                 src  ./db/storage                                api
api                 test ./usecase/usecasemock                       ok
api                 test ./api/gen/apiclient                         ok
api                 test ./adapter                                   ok
api                 test ./db/storage                                api-test
api                 test ./cmd/app                                   api-test
web                 src  net/http                                    ok
web                 src  ./api                                       web
web                 src  ./usecase                                   web
cmd/app             src  ./web                                       ok
cmd/app             src  ./db/storage                                ok
cmd/app             src  ./adapter                                   ok
cmd/app             src  ./api                                       ok
cmd/app             src  ./usecase                                   ok
cmd/app             src  ./api/gen/apiclientmodel                    cmd
cmd/app             src  ./usecase/usecasemock                       cmd
cmd/worker          src  ./db/storage                                ok
cmd/worker          src  ./usecase/usecasemock                       cmd
cmd/bundle          src  github.com/pb33f/libopenapi                 ok
cmd/bundle          src  ./api                                       bundle
internal/clock      src  ./internal/other                            ok
internal/clock      src  ./domain                                    internal
'

# The throwaway module cannot notice a layer that was moved or renamed.
for dir in domain usecase usecase/usecasemock db db/storage adapter api web cmd/app cmd/bundle; do
  if ! compgen -G "$dir/*.go" >/dev/null; then
    echo "check-depguard: $dir has no Go files; update .golangci.yml and this script" >&2
    exit 1
  fi
done

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# One module per source directory. In a shared one the cases would import each
# other in a cycle, and golangci-lint skips depguard when a package is broken.
n=0
while read -r dir kind import want; do
  [ -z "$dir" ] && continue
  n=$((n + 1))
  mod="$tmp/mods/${dir//\//_}"
  if [ ! -d "$mod" ]; then
    mkdir -p "$mod"
    cp .golangci.yml "$mod/"
    printf 'module %s\n\n%s\n' "$module" "$(grep '^go ' go.mod)" >"$mod/go.mod"
  fi
  case "$import" in
  ./*) # an empty package to import
    mkdir -p "$mod/$import"
    echo "package $(basename "$import")" >"$mod/$import/stub.go"
    ;;
  esac
  file="$dir/case$n.go"
  pkg=$(basename "$dir")
  if [ "$kind" = test ]; then
    file="$dir/case${n}_test.go"
    pkg="${pkg}_test"
  fi
  mkdir -p "$mod/$dir"
  printf 'package %s\n\nimport _ "%s"\n' "$pkg" "${import/#.\//$module/}" >"$mod/$file"
  echo "$file $import $want" >>"$tmp/want"
done <<<"$cases"

# Exit code 1 only means that there are findings. Anything else is a failure, and
# so is a typecheck finding: golangci-lint then skips depguard, for example when
# it was built with an older Go than the one on PATH.
for mod in "$tmp"/mods/*; do
  code=0
  (cd "$mod" && GOFLAGS=-mod=mod GOPROXY=off GOWORK=off "$lint" run --enable-only depguard \
    --max-same-issues 0 --max-issues-per-linter 0 \
    --output.text.path stdout --output.text.print-issued-lines=false --output.text.colors=false \
    ./...) >"$tmp/out" 2>"$tmp/err" || code=$?
  if [ "$code" -gt 1 ] || grep -q '(typecheck)$' "$tmp/out"; then
    echo "check-depguard: golangci-lint could not analyse the test module:" >&2
    cat "$tmp/out" "$tmp/err" >&2
    exit 1
  fi
  sed -nE "s/^([^:]+):[0-9]+:[0-9]+: import '[^']+' is not allowed from list '([^']+)'.*/\1 \2/p" "$tmp/out" >>"$tmp/got"
done

status=0
while read -r file import want; do
  got=$(awk -v f="$file" '$1 == f { print $2 }' "$tmp/got")
  if [ "${got:-ok}" != "$want" ]; then
    echo "ERROR: $(dirname "$file") importing $import ($(basename "$file")): want $want, got ${got:-ok}" >&2
    status=1
  fi
done <"$tmp/want"

# Every rule in the config needs at least one case that it rejects.
for rule in $(sed -nE '/^      rules:/,/^  [a-z]/s/^        ([a-z][a-z-]*):$/\1/p' .golangci.yml); do
  if ! awk -v r="$rule" '$3 == r { found = 1 } END { exit !found }' "$tmp/want"; then
    echo "ERROR: rule $rule has no case that it rejects; add one to this script" >&2
    status=1
  fi
done

if [ "$status" -ne 0 ]; then
  echo "check-depguard: failed. After a module rename, replace the old path in .golangci.yml (now: $module)." >&2
  exit 1
fi
echo "check-depguard: ok ($n cases)"
