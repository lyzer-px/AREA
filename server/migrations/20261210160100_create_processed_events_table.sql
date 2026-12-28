-- +goose Up
-- An event starts a given workflow at most once (RG25).
CREATE TABLE processed_events (
    workflow_id  UUID         NOT NULL REFERENCES workflows (id) ON DELETE CASCADE,
    event_id     VARCHAR(255) NOT NULL,
    processed_at TIMESTAMPTZ  NOT NULL,
    PRIMARY KEY (workflow_id, event_id)
);
CREATE INDEX processed_events_processed_at_idx ON processed_events (processed_at);

-- +goose Down
DROP TABLE processed_events;
