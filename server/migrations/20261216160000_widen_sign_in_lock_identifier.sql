-- +goose Up
-- A lock is keyed by the username of the account, or by the login typed when no account has it: an email fits too (UC-A3).
ALTER TABLE sign_in_locks ALTER COLUMN identifier TYPE VARCHAR(254);

-- +goose Down
-- Fails while a lock holds an email longer than 30 characters.
ALTER TABLE sign_in_locks ALTER COLUMN identifier TYPE VARCHAR(30);
