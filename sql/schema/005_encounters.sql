-- +goose Up
CREATE TABLE encounters (
    id SERIAL PRIMARY KEY,
    encounter_name TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    adversaries JSONB NOT NULL DEFAULT '[]',
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_encounters_user ON encounters (user_id);


-- +goose Down
DROP TABLE encounters;