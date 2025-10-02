-- name: CreateUser :one
INSERT INTO sqlcusers (name, email)
VALUES ($1, $2)
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM sqlcusers
WHERE id = $1;

-- name: ListUsers :many
SELECT * FROM sqlcusers;
