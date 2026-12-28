-- +goose Up
CREATE TABLE passkey_challenges (
    id         UUID        PRIMARY KEY,
    user_id    UUID        REFERENCES users (id) ON DELETE CASCADE,
    purpose    VARCHAR(10) NOT NULL,
    challenge  BYTEA       NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    CHECK (purpose IN ('register', 'sign_in')),
    -- A registration belongs to a signed-in user; a sign-in does not know the user yet.
    CHECK ((purpose = 'register') = (user_id IS NOT NULL))
);

-- +goose Down
DROP TABLE passkey_challenges;
