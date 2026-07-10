-- name: CreateSession :one
INSERT INTO sessions (token, user_id, created_at, expires_at)
VALUES ($1, $2, NOW(), $3)
RETURNING *;

-- name: GetSession :one
SELECT * FROM sessions
WHERE token = $1 AND expires_at > NOW();

-- name: DeleteSession :exec
DELETE FROM sessions
WHERE token = $1;
