-- +goose Up
CREATE TABLE subscriptions (
    id                    UUID         PRIMARY KEY,
    user_id               UUID         NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    service_id            VARCHAR(32)  NOT NULL REFERENCES services (id) ON DELETE RESTRICT,
    external_account_id   VARCHAR(255) NOT NULL,
    external_account_name VARCHAR(255) NOT NULL,
    status                VARCHAR(10)  NOT NULL,
    access_token          BYTEA        NOT NULL,
    refresh_token         BYTEA,
    token_expires_at      TIMESTAMPTZ,
    scopes                TEXT         NOT NULL,
    watch_id              VARCHAR(255),
    watch_expires_at      TIMESTAMPTZ,
    created_at            TIMESTAMPTZ  NOT NULL,
    updated_at            TIMESTAMPTZ  NOT NULL,
    UNIQUE (user_id, service_id),
    CHECK (status IN ('active', 'revoked'))
);

-- +goose Down
DROP TABLE subscriptions;
