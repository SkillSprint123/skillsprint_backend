ALTER TABLE users
    ADD COLUMN email TEXT UNIQUE,
    ADD COLUMN password_hash TEXT,
    ADD CONSTRAINT users_email_and_password CHECK ((email IS NULL) = (password_hash IS NULL));

CREATE TABLE account_sessions (
    token_hash TEXT PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL
);
