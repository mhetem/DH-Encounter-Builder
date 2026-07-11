-- name: ShowAllCustomAdversaries :many
SELECT * FROM custom_adversaries
WHERE (tier = $1 OR $1 = 0) AND (type = $2 OR $2 = 'All') AND user_id = $3
ORDER BY 
CASE $4::TEXT
WHEN 'name' THEN name
WHEN 'tier' THEN tier::TEXT
WHEN 'type' THEN type
ELSE name
END ASC;


-- name: GetCustomBySlug :one

SELECT * FROM custom_adversaries
WHERE slug = $1  AND user_id = $2;

-- name: GetCustomByIDs :many

SELECT * FROM custom_adversaries
WHERE id = ANY($1::INT[]) AND user_id = $2;


-- name: DeleteByName :exec

DELETE FROM custom_adversaries
WHERE name = $1 AND user_id = $2;

-- name: CreateCustomAdversary :one
INSERT INTO custom_adversaries (
  user_id, slug, name, tier, type, description, motives, experiences,
  difficulty, threshold_minor, threshold_major, hp, stress,
  standard_attack, features
)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
RETURNING *;

-- name: UpdateCustomAdversary :one
UPDATE custom_adversaries SET
  name = $3,
  tier = $4,
  type = $5,
  description = $6,
  motives = $7,
  experiences = $8,
  difficulty = $9,
  threshold_minor = $10,
  threshold_major = $11,
  hp = $12,
  stress = $13,
  standard_attack = $14,
  features = $15,
  updated_at = NOW()
WHERE id = $1 AND user_id = $2
RETURNING *;