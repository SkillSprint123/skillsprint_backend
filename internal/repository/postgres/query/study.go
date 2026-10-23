package query

// SQL statements for study.
const (
	CreateStudy = `
INSERT INTO study_sessions(user_id, kind)
VALUES($1, $2)
RETURNING id, kind, started_at, active_seconds, completed_at
`

	LockStudy = `
SELECT id, kind, started_at, active_seconds, completed_at
FROM study_sessions
WHERE id = $1 AND user_id = $2
FOR UPDATE
`

	LastStudySequence = `
SELECT COALESCE(MAX(sequence), 0)
FROM study_session_reports
WHERE session_id = $1
`

	GetStudyReport = `
SELECT active_seconds, completed
FROM study_session_reports
WHERE session_id = $1 AND sequence = $2
`

	LockStudyUser = `
SELECT id
FROM users
WHERE id = $1
FOR UPDATE
`

	StudyElapsedAllowed = `
SELECT
    $2 <= GREATEST(0, FLOOR(EXTRACT(EPOCH FROM (clock_timestamp() - last_reported_at)))) + 2
    AND active_seconds + $2 <= GREATEST(0, FLOOR(EXTRACT(EPOCH FROM (clock_timestamp() - started_at)))) + 2
FROM study_sessions
WHERE id = $1
`

	StudyOverlaps = `
SELECT EXISTS (
    SELECT 1
    FROM study_session_reports r
    JOIN study_sessions s ON s.id = r.session_id
    WHERE s.user_id = $1
      AND r.active_seconds > 0
      AND r.reported_at > clock_timestamp() - make_interval(secs => $2)
      AND r.session_id <> $3
)
`

	InsertStudyReport = `
INSERT INTO study_session_reports(session_id, sequence, active_seconds, completed)
VALUES($1, $2, $3, $4)
`

	UpdateStudy = `
UPDATE study_sessions
    SET active_seconds = active_seconds + $2,
    last_reported_at = clock_timestamp(),
    completed_at = CASE WHEN $3 THEN clock_timestamp() ELSE NULL END
WHERE id = $1
RETURNING active_seconds, completed_at
`
)
