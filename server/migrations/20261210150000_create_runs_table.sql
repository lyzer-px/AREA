-- +goose Up
-- A run record is a snapshot: workflow_id is a copy, not a foreign key (RG26).
CREATE TABLE runs (
    id            UUID         PRIMARY KEY,
    user_id       UUID         NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    workflow_id   UUID         NOT NULL,
    workflow_name VARCHAR(100) NOT NULL,
    triggered_by  VARCHAR(255) NOT NULL,
    event_id      VARCHAR(255),
    outcome       VARCHAR(10)  NOT NULL,
    stop_reason   VARCHAR(30),
    started_at    TIMESTAMPTZ  NOT NULL,
    finished_at   TIMESTAMPTZ,
    CHECK (outcome IN ('running', 'succeeded', 'partial', 'failed', 'stopped')),
    CHECK ((outcome = 'running') = (finished_at IS NULL))
);
CREATE INDEX runs_workflow_id_started_at_idx ON runs (workflow_id, started_at);
CREATE INDEX runs_finished_at_idx ON runs (finished_at);

-- +goose Down
DROP TABLE runs;
