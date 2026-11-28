package query

const (
	RegisterAccount = `
INSERT INTO users(name, email, password_hash)
VALUES($1, $2, $3)
RETURNING id, name, headline, timezone, is_admin, email
`

	AccountByEmail = `
SELECT id, name, headline, timezone, is_admin, email, password_hash
FROM users
WHERE email = $1
`

	BindAccountEmail = `
UPDATE users
SET email = $2, password_hash = $3
WHERE id = (SELECT user_id FROM api_tokens WHERE token_hash = $1)
    AND email IS NULL
RETURNING id
`

	InsertAccountSession = `
INSERT INTO account_sessions(token_hash, user_id, expires_at)
VALUES($1, $2, NOW() + $3::bigint * INTERVAL '1 second')
`

	UserBySession = `
SELECT u.id, u.name, u.headline, u.timezone, u.is_admin, u.email
FROM users u JOIN account_sessions s ON s.user_id = u.id
WHERE s.token_hash = $1 AND s.expires_at > NOW()
`

	DeleteAccountSession = `
DELETE FROM account_sessions WHERE token_hash = $1
`
)
