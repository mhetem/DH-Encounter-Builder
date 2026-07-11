-- +goose Up
CREATE TABLE custom_adversaries (
    id              SERIAL PRIMARY KEY,
    slug            TEXT UNIQUE NOT NULL,
    name            TEXT NOT NULL,
    tier            INT NOT NULL,
    type            TEXT NOT NULL,
    description     TEXT NOT NULL,
    motives         TEXT NOT NULL,
    experiences     TEXT NOT NULL,
    difficulty      TEXT NOT NULL,
    threshold_minor TEXT NOT NULL,
    threshold_major TEXT NOT NULL,
    hp              TEXT NOT NULL,
    stress          TEXT NOT NULL,
    standard_attack JSONB,
    features        JSONB,
    user_id          INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at      TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_custom_adversaries_tier_type ON custom_adversaries (tier, type);

-- +goose Down
DROP TABLE custom_adversaries;