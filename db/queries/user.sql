-- name: Sum :one
SELECT 1+1 as sum;

-- name: FindUser :one
SELECT * FROM app.users WHERE id = $1;
