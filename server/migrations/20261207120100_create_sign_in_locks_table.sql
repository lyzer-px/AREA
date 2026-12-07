-- +goose Up
CREATE TABLE sign_in_locks (
    identifier        VARCHAR(30) PRIMARY KEY,
    failed_count      SMALLINT    NOT NULL,
    window_started_at TIMESTAMPTZ NOT NULL,
    locked_until      TIMESTAMPTZ,
    CHECK (identifier = lower(identifier)),
    CHECK (failed_count >= 0)
);

-- +goose Down
DROP TABLE sign_in_locks;
