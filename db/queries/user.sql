-- name: CreateUser :one
INSERT INTO app.users (username, email, password)
VALUES ($1, $2, $3)
RETURNING *;

-- name: FindUser :one
SELECT * FROM app.users WHERE id = $1;

-- name: FindUserCredentialsByEmail :one
SELECT id, password FROM app.users WHERE lower(email) = lower(sqlc.arg(email));

-- name: DeleteUser :execrows
DELETE FROM app.users WHERE id = $1;
