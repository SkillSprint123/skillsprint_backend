package database

const (
	lockDemoSeed = `
SELECT pg_advisory_xact_lock(736534121)
`

	findDemoQuestion = `
SELECT id
FROM questions
WHERE practice_session_id IS NULL AND topic = $1 AND text = $2
ORDER BY id LIMIT 1
`

	insertDemoQuestion = `
INSERT INTO questions(text, topic, difficulty)
VALUES($1, $2, '1')
RETURNING id
`

	insertDemoOption = `
INSERT INTO question_options(question_id, text, is_correct, position)
VALUES($1, $2, $3, $4)
ON CONFLICT(question_id, position) DO NOTHING
`

	lockMigrations = `
SELECT pg_advisory_xact_lock(736534120)
`

	createMigrationVersions = `
CREATE TABLE IF NOT EXISTS schema_migrations(version TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL
    DEFAULT NOW())
`

	isMigrationApplied = `
SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)
`

	recordMigration = `
INSERT INTO schema_migrations(version)
VALUES($1)
`
)
