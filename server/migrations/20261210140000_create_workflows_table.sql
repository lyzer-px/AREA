-- +goose Up
CREATE TABLE workflows (
    id         UUID         PRIMARY KEY,
    user_id    UUID         NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name       VARCHAR(100) NOT NULL,
    definition JSONB        NOT NULL,
    status     VARCHAR(10)  NOT NULL,
    enabled    BOOLEAN      NOT NULL,
    missing    JSONB        NOT NULL,
    errors     JSONB        NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL,
    updated_at TIMESTAMPTZ  NOT NULL,
    CHECK (status IN ('complete', 'draft', 'invalid')),
    CHECK (NOT enabled OR status = 'complete')
);

-- +goose Down
DROP TABLE workflows;
