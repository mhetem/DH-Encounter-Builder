-- name: ShowAllEncounters :many
SELECT * FROM encounters
WHERE user_id = $1
ORDER BY updated_at DESC;

-- name: CreateEncounter :one

INSERT INTO encounters (encounter_name, adversaries, user_id, party_id)
VALUES ($1,$2,$3,$4) 
RETURNING *;

-- name: DeleteEncounter :exec

DELETE FROM encounters
WHERE id = $1 AND user_id = $2;

-- name: UpdateEncounter :one
UPDATE encounters 
SET encounter_name=$3, 
adversaries=$4, 
party_id=$5, 
updated_at=NOW()
WHERE id = $1 AND user_id = $2 
RETURNING *;

-- name: GetEncounter :one
SELECT * FROM encounters
WHERE id = $1 AND user_id = $2;

