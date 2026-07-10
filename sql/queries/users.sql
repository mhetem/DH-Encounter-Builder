-- name: CreateUser :one
INSERT INTO users (username, created_at, hashed_password)
VALUES ($1, NOW(), $2)
RETURNING *;

-- name: GetUserByUsername :one
SELECT * FROM users
WHERE username = $1;

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1;
