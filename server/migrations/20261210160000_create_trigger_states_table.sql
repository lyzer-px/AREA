-- +goose Up
-- What a workflow's trigger remembers between two events. For a time block, cursor holds the anchor its due
-- times are counted from, and next_check_at the next due time.
CREATE TABLE trigger_states (
    workflow_id      UUID         PRIMARY KEY REFERENCES workflows (id) ON DELETE CASCADE,
    cursor           TEXT,
    next_check_at    TIMESTAMPTZ,
    external_hook_id VARCHAR(255),
    updated_at       TIMESTAMPTZ  NOT NULL
);
CREATE INDEX trigger_states_next_check_at_idx ON trigger_states (next_check_at);

-- +goose Down
DROP TABLE trigger_states;
