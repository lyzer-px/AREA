-- +goose Up
-- The secondary indexes of the account tables (MLD, Indexes).
CREATE INDEX sessions_expires_at_idx ON sessions (expires_at);
CREATE INDEX account_tokens_expires_at_idx ON account_tokens (expires_at);
CREATE INDEX passkey_challenges_expires_at_idx ON passkey_challenges (expires_at);
CREATE INDEX passkeys_user_id_idx ON passkeys (user_id);
CREATE INDEX sign_in_locks_window_started_at_idx ON sign_in_locks (window_started_at);

-- +goose Down
DROP INDEX sign_in_locks_window_started_at_idx;
DROP INDEX passkeys_user_id_idx;
DROP INDEX passkey_challenges_expires_at_idx;
DROP INDEX account_tokens_expires_at_idx;
DROP INDEX sessions_expires_at_idx;
