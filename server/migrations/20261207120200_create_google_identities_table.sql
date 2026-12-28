-- +goose Up
CREATE TABLE google_identities (
    id        UUID         PRIMARY KEY,
    user_id   UUID         NOT NULL UNIQUE REFERENCES users (id) ON DELETE CASCADE,
    subject   VARCHAR(255) NOT NULL UNIQUE,
    email     VARCHAR(254) NOT NULL,
    linked_at TIMESTAMPTZ  NOT NULL
);

-- +goose Down
DROP TABLE google_identities;
