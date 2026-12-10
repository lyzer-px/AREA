-- +goose Up
-- service_id and operation are copies, not foreign keys (RG26). Published values are never stored (RG27).
CREATE TABLE run_steps (
    id          UUID        PRIMARY KEY,
    run_id      UUID        NOT NULL REFERENCES runs (id) ON DELETE CASCADE,
    position    SMALLINT    NOT NULL,
    node_id     VARCHAR(64) NOT NULL,
    node_type   VARCHAR(10) NOT NULL,
    service_id  VARCHAR(32),
    operation   VARCHAR(64),
    outcome     VARCHAR(10) NOT NULL,
    branch      VARCHAR(4),
    error       TEXT,
    started_at  TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    UNIQUE (run_id, position),
    CHECK (node_type IN ('trigger', 'reaction', 'condition')),
    CHECK (outcome IN ('succeeded', 'failed', 'not_run')),
    CHECK (branch IN ('then', 'else'))
);

-- +goose Down
DROP TABLE run_steps;
