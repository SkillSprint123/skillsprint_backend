package query

// SQL statements for users and API tokens.
const (
	UserByToken = `
SELECT u.id, u.name, u.headline, u.timezone, u.is_admin, COALESCE(u.email, '')
FROM users u JOIN api_tokens t ON t.user_id = u.id
WHERE t.token_hash = $1
`

	UserByID = `
SELECT id, name, headline, timezone, is_admin, COALESCE(email, '')
FROM users
WHERE id = $1
`

	LockProvisionToken = `
SELECT pg_advisory_xact_lock(hashtextextended($1, 0))
`

	UserIDByToken = `
SELECT user_id
FROM api_tokens
WHERE token_hash = $1
`

	CreateUser = `
INSERT INTO users(name, is_admin)
VALUES($1, $2)
RETURNING id
`

	InsertToken = `
INSERT INTO api_tokens(token_hash, user_id)
VALUES($1, $2)
`
)
