-- +goose Up
CREATE TABLE adversaries (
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
    features        JSONB
);

CREATE INDEX idx_adversaries_tier_type ON adversaries (tier, type);

-- +goose Down
DROP TABLE adversaries;