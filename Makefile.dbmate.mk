# dbmate environment variables.
DATABASE_URL := postgres://$(DB_USER):$(DB_PASS)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable
DBMATE_MIGRATIONS_DIR := ./db/migrations
DBMATE_MIGRATIONS_TABLE := schema_migrations
DBMATE_SCHEMA_FILE := ./db/scripts/schema.sql
# Wait for other dbmate runs, including the app's startup migration, instead of
# racing them. Applies to `make migrate` only; dbmate rollback takes no lock.
DBMATE_MIGRATION_LOCK := true
DBMATE_MIGRATION_LOCK_TIMEOUT := 30s
DBMATE_VERSION := 2.37.0

# Only allocate a TTY when stdin is a terminal, so the targets also work in CI
# and other non-interactive shells (`docker run -t` fails without one).
DOCKER_TTY := $(shell [ -t 0 ] && echo -t)

# The working directory is set to / so the relative ./db/... paths above
# resolve to the mounted /db directory.
dbmate := docker run --rm -i $(DOCKER_TTY) \
					--network=host \
					-w / \
					-v "$(CURDIR)/db/:/db" \
					-e DBMATE_MIGRATIONS_TABLE='$(DBMATE_MIGRATIONS_TABLE)' \
					-e DBMATE_MIGRATIONS_DIR='$(DBMATE_MIGRATIONS_DIR)' \
					-e DBMATE_SCHEMA_FILE='$(DBMATE_SCHEMA_FILE)' \
					-e DBMATE_MIGRATION_LOCK='$(DBMATE_MIGRATION_LOCK)' \
					-e DBMATE_MIGRATION_LOCK_TIMEOUT='$(DBMATE_MIGRATION_LOCK_TIMEOUT)' \
					-e DATABASE_URL='$(DATABASE_URL)' \
					ghcr.io/amacneil/dbmate:$(DBMATE_VERSION)

.PHONY: sql migrate rollback schema

sql: ## Creates a new migration: make sql name=create_users
	@test -n "$(name)" || { echo 'usage: make sql name=<migration_name>'; exit 1; }
	@$(dbmate) new $(name)


migrate: ## Run the migration
	@$(dbmate) migrate


rollback: ## Undo the last migration
	@$(dbmate) rollback


schema: ## Dump the schema to db/scripts/schema.sql
	@$(dbmate) dump
