package query

// SQL statements for progress.
const (
	ActivityEvents = `
WITH events AS(SELECT answered_at AS at, 1 AS attempts, CASE WHEN is_correct THEN 1 ELSE 0 END AS correct, 0
    AS seconds FROM answer_attempts WHERE user_id = $1 UNION ALL SELECT r.reported_at, 0, 0,
    r.active_seconds FROM study_session_reports r JOIN study_sessions s ON s.id = r.session_id WHERE
    s.user_id = $1 AND r.active_seconds > 0 UNION ALL SELECT completed_at, 0, 0, 0 FROM plan_tasks WHERE
    user_id = $1 AND completed_at IS NOT NULL UNION ALL SELECT q.answered_at, 0, 0, 0 FROM
    interview_questions q JOIN interview_sessions s ON s.id = q.session_id WHERE s.user_id = $1 AND
    q.answered_at IS NOT NULL)
`

	ProgressSummary = `
SELECT COUNT(*), COUNT(*) FILTER(WHERE is_correct), COUNT(DISTINCT question_id)
FROM answer_attempts
WHERE user_id = $1
`

	StudySeconds = `
SELECT COALESCE(SUM(active_seconds), 0)
FROM study_sessions
WHERE user_id = $1
`

	DailyActivity = `
SELECT to_char((at AT TIME ZONE $2)::date, 'YYYY-MM-DD'), SUM(attempts), SUM(correct), SUM(seconds)
FROM events
WHERE(at AT TIME ZONE $2)::date BETWEEN $3::date AND $4::date
GROUP BY 1
ORDER BY 1
`

	ActiveDates = `
SELECT DISTINCT to_char((at AT TIME ZONE $2)::date, 'YYYY-MM-DD')
FROM events
`

	TopicProgress = `
SELECT topic, COUNT(a.id), COUNT(a.id) FILTER(WHERE a.is_correct)
FROM(SELECT topic FROM plan_tasks WHERE user_id = $1 UNION SELECT q.topic FROM questions q JOIN
    answer_attempts a ON a.question_id = q.id WHERE a.user_id = $1) topics
LEFT JOIN questions q USING(topic)
LEFT JOIN answer_attempts a ON a.question_id = q.id AND a.user_id = $1
GROUP BY topic
ORDER BY topic
`

	LastPracticeID = `
SELECT id
FROM practice_sessions
WHERE user_id = $1
ORDER BY started_at DESC, id DESC LIMIT 1
`
)
