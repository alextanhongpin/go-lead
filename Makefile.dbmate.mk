# dbmate environment variables.
DATABASE_URL := postgres://$(DB_USER):$(DB_PASS)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable
DBMATE_MIGRATIONS_DIR := ./db/migrations
DBMATE_MIGRATIONS_TABLE := schema_migrations
DBMATE_SCHEMA_FILE := ./db/scripts/schema.sql
DBMATE_VERSION := 2.37.0

dbmate := docker run --rm -it \
					--network=host \
					-v "$(PWD)/db/:/db" \
					-e DBMATE_MIGRATIONS_TABLE=$(DBMATE_MIGRATIONS_TABLE) \
					-e DBMATE_MIGRATIONS_DIR=$(DBMATE_MIGRATIONS_DIR) \
					-e DBMATE_SCHEMA_FILE=$(DBMATE_SCHEMA_FILE) \
					-e DATABASE_URL=$(DATABASE_URL) \
					ghcr.io/amacneil/dbmate:$(DBMATE_VERSION)


sql: ## Creates a new migration
	@$(dbmate) new $(name)


migrate: ## Run the migration
	@$(dbmate) migrate


rollback: ## Undo the last migration
	@$(dbmate) rollback

schema:
	@$(dbmate) dump
