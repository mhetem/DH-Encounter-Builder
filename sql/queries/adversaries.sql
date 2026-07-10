-- name: ShowAllAdversaries :many
SELECT * FROM adversaries
WHERE (tier = $1 OR $1 = 0) AND (type = $2 OR $2 = 'All')
ORDER BY 
CASE $3::TEXT
WHEN 'name' THEN name
WHEN 'tier' THEN tier::TEXT
WHEN 'type' THEN type
ELSE name
END ASC;

-- name: UpsertAdversary :exec
INSERT INTO adversaries (
  slug, name, tier, type, description, motives, experiences,
  difficulty, threshold_minor, threshold_major, hp, stress,
  standard_attack, features
)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
ON CONFLICT (slug) DO UPDATE SET
  name = EXCLUDED.name,
  tier = EXCLUDED.tier,
  type = EXCLUDED.type,
  description = EXCLUDED.description,
  motives = EXCLUDED.motives,
  experiences = EXCLUDED.experiences,
  difficulty = EXCLUDED.difficulty,
  threshold_minor = EXCLUDED.threshold_minor,
  threshold_major = EXCLUDED.threshold_major,
  hp = EXCLUDED.hp,
  stress = EXCLUDED.stress,
  standard_attack = EXCLUDED.standard_attack,
  features = EXCLUDED.features;

-- name: GetBySlug :one

SELECT * FROM adversaries
WHERE slug = $1;

-- name: GetByIDs :many

SELECT * FROM adversaries
WHERE id = ANY($1::INT[]);