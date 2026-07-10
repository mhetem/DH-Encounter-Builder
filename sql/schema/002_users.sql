-- +goose Up
CREATE TABLE users(
    id SERIAL PRIMARY KEY,
    username TEXT UNIQUE NOT NULL,
    created_at TIMESTAMP NOT NULL,
    hashed_password TEXT NOT NULL
);

-- +goose Down
DROP TABLE users;