-- migrate:up
ALTER TABLE app.users
    ADD CONSTRAINT users_username_length_check CHECK (char_length(username) BETWEEN 1 AND 32),
    ADD CONSTRAINT users_email_not_empty_check CHECK (btrim(email) <> '');


-- migrate:down
ALTER TABLE app.users
    DROP CONSTRAINT users_email_not_empty_check,
    DROP CONSTRAINT users_username_length_check;
