# Load local configuration if present; targets that don't need it (test, lint,
# generate, ...) still work without a .env file. See env.sample.
-include .env
export

GOTEST ?= go test
GOLANGCI_LINT ?= golangci-lint

# Paths produced by `make generate`; checked for drift by `make check-generated`.
GENERATED_PATHS := db/postgres api/gen web/src/api/schema.gen.ts

.PHONY: web web-dev web-types web-test run open up down ctags test test-v test-race vet lint lint-rules install sqlc openapi generate check-generated db

web/node_modules: web/package.json web/package-lock.json
	npm --prefix web ci
	touch $@


web: web/node_modules # Build the frontend into web/dist, which the binary embeds.
	npm --prefix web run build


web-dev: web/node_modules # Frontend with hot reload on :5173; needs `make run` on :8080.
	npm --prefix web run dev


web-test: web/node_modules
	npm --prefix web test


web-types: web/node_modules # TypeScript types of the API, from api/gen/openapi.json.
	npm --prefix web run types


run: web # Build and run the HTTP server.
	go build -o ./tmp/main ./cmd/app
	./tmp/main


open:
	open http://localhost:8080


up: # Start the database.
	docker compose up -d


down: # Stop the database.
	docker compose down


ctags:
	ctags -R .


# Override the runner if you like, e.g. `make test GOTEST=gotest`.
test:
	$(GOTEST) ./...


test-v:
	$(GOTEST) -v ./...


test-race:
	$(GOTEST) -race ./...


vet:
	go vet ./...


lint: # Requires golangci-lint v2 on PATH (https://golangci-lint.run).
	$(GOLANGCI_LINT) run ./...


lint-rules: # Prove that the depguard layer rules in .golangci.yml reject illegal imports.
	GOLANGCI_LINT="$(GOLANGCI_LINT)" scripts/check-depguard.sh


# sqlc is pinned in tools/go.mod via the `tool` directive; this only downloads
# modules. To upgrade sqlc:
#   go get -modfile=tools/go.mod -tool github.com/sqlc-dev/sqlc/cmd/sqlc@vX.Y.Z
install:
	go mod download
	go mod download -modfile=tools/go.mod


sqlc: # Generate db/postgres from db/queries and db/migrations.
	go tool -modfile=tools/go.mod sqlc -f db/sqlc.yaml generate


# Bundle api/docs into api/gen and generate Go models, client and HTML docs.
openapi:
	find api/gen -type f ! -name README.md -delete 2>/dev/null || true
	go run ./cmd/bundle -in api/docs/openapi.yaml -out api/gen -pkg apiclient


generate: sqlc openapi
	$(MAKE) web-types


# Regenerate and fail if the committed generated code is out of date.
check-generated: generate
	@git diff --exit-code -- $(GENERATED_PATHS) || \
		{ echo 'Generated code is out of date: run `make generate` and commit the result.'; exit 1; }
	@untracked="$$(git ls-files --others --exclude-standard -- $(GENERATED_PATHS))"; \
	if [ -n "$$untracked" ]; then \
		echo 'Untracked generated files: run `make generate` and commit the result.'; \
		echo "$$untracked"; \
		exit 1; \
	fi


db: # Open a psql shell.
	docker compose exec db psql -U $(DB_USER) $(DB_NAME)


include Makefile.*.mk
