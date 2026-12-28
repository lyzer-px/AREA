-- +goose Up
CREATE TABLE passkeys (
    id            UUID        PRIMARY KEY,
    user_id       UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    credential_id BYTEA       NOT NULL UNIQUE,
    public_key    BYTEA       NOT NULL,
    sign_count    BIGINT      NOT NULL,
    name          VARCHAR(50) NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL,
    last_used_at  TIMESTAMPTZ,
    CHECK (sign_count >= 0)
);

-- +goose Down
DROP TABLE passkeys;
