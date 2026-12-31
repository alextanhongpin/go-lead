# Database volume in docker.
DATABASE_PATH := /tmp/postgres

db := docker compose exec db
psql :=	$(db) psql -U $(DB_USER) $(DB_NAME)

.PHONY: seed reset dump restore

seed: # Seed the database.
	$(psql) --single-transaction --file $(DATABASE_PATH)/scripts/seed.sql


reset: # Drop and recreate the database.
	-$(psql) --command "select pg_terminate_backend(pid) from pg_stat_activity where datname = '$(DB_NAME)'";
	$(db) dropdb $(DB_NAME) -U $(DB_USER)
	$(db) createdb $(DB_NAME) -U $(DB_USER)


dump: # Dump the database to db/artifacts/$(DB_NAME).tar.gz.
	$(db) /bin/sh -c 'pg_dump -U $(DB_USER) -h $(DB_HOST) --format=tar $(DB_NAME) | gzip > $(DATABASE_PATH)/artifacts/$(DB_NAME).tar.gz'


restore: # Restore the database from db/artifacts/$(DB_NAME).tar.gz.
	$(db) /bin/sh -c 'gzip -dc $(DATABASE_PATH)/artifacts/$(DB_NAME).tar.gz | pg_restore -d $(DB_NAME) -U $(DB_USER)'
