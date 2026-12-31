-- migrate:up
ALTER TABLE app.users
    DROP CONSTRAINT users_username_key,
    DROP CONSTRAINT users_email_key;
CREATE UNIQUE INDEX users_lower_username_key ON app.users (lower(username));
CREATE UNIQUE INDEX users_lower_email_key ON app.users (lower(email));


-- migrate:down
DROP INDEX app.users_lower_email_key;
DROP INDEX app.users_lower_username_key;
ALTER TABLE app.users
    ADD CONSTRAINT users_username_key UNIQUE (username),
    ADD CONSTRAINT users_email_key UNIQUE (email);
