-- +goose Up
CREATE TABLE services (
    id              VARCHAR(32) PRIMARY KEY,
    enabled         BOOLEAN     NOT NULL DEFAULT true,
    disabled_reason TEXT,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (enabled = (disabled_reason IS NULL)) -- a reason exactly while disabled
);

-- +goose Down
DROP TABLE services;
