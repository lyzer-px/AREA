-- +goose Up
CREATE TABLE users (
    id            UUID         PRIMARY KEY,
    username      VARCHAR(30)  NOT NULL,
    email         VARCHAR(254) NOT NULL,
    password_hash VARCHAR(255),
    role          VARCHAR(10)  NOT NULL,
    state         VARCHAR(10)  NOT NULL,
    confirmed_at  TIMESTAMPTZ,
    language      VARCHAR(2)   NOT NULL DEFAULT 'en',
    created_at    TIMESTAMPTZ  NOT NULL,
    updated_at    TIMESTAMPTZ  NOT NULL,
    CHECK (role IN ('user', 'admin')),
    CHECK (state IN ('active', 'disabled', 'banned')),
    CHECK (language IN ('en', 'fr')),
    CHECK (char_length(username) BETWEEN 3 AND 30),
    CHECK (username ~ '^[A-Za-z0-9_.-]+$')
);

CREATE UNIQUE INDEX users_username_key ON users (lower(username));
CREATE UNIQUE INDEX users_email_key ON users (lower(email));

-- +goose Down
DROP TABLE users;
