-- name: CreateParty :one
INSERT INTO parties (user_id, name, size, tier) 
VALUES ($1,$2,$3,$4) 
RETURNING *;

-- name: ListParties :many
SELECT * FROM parties 
WHERE user_id = $1 
ORDER BY name ASC;

-- name: GetParty :one
SELECT * FROM parties 
WHERE id = $1 AND user_id = $2;

-- name: UpdateParty :one
UPDATE parties SET name=$3, size=$4, tier=$5, updated_at=NOW()
WHERE id = $1 AND user_id = $2 RETURNING *;

-- name: DeleteParty :exec
DELETE FROM parties WHERE id = $1 AND user_id = $2;
