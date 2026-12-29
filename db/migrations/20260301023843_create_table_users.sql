-- migrate:up
CREATE TABLE app.users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username TEXT NOT NULL,
    password TEXT NOT NULL,
    email TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (username),
    UNIQUE (email)
);
CREATE TRIGGER update_user_timestamp
	BEFORE UPDATE ON app.users
	FOR EACH ROW
	EXECUTE FUNCTION moddatetime('updated_at');


-- migrate:down
DROP TABLE app.users;
