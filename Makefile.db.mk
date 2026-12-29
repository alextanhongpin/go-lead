# Database volume in docker.
DATABASE_PATH := /tmp/postgres

db := docker compose exec db
psql :=	$(db) psql -U $(DB_USER) $(DB_NAME)


seed:
	$(psql) --single-transaction --file $(DATABASE_PATH)/scripts/seed.sql


reset:
	-$(psql) --command "select pg_terminate_backend(pid) from pg_stat_activity where datname = '$(DB_NAME)'";
	$(db) dropdb $(DB_NAME) -U $(DB_USER)
	$(db) createdb $(DB_NAME) -U $(DB_USER)


	$(db) /bin/sh -c 'pg_dump -U $(DB_USER) -h $(DB_HOST) --format=tar $(DB_NAME) | gzip > $(DATABASE_PATH)/artifacts/$(DB_NAME).tar.gz'


restore: # Restore database.
	$(db) /bin/sh -c 'gzip -dc $(DATABASE_PATH)/artifacts/$(DB_NAME).tar.gz |  pg_restore -d $(DB_NAME) -U $(DB_USER)'
