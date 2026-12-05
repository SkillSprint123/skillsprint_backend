package query

// SQL statements for interview.
const (
	GetInterviewPreparation = `
SELECT g.role, g.current_level, g.target_level, to_char(g.interview_date, 'YYYY-MM-DD'),
    g.daily_minutes, p.topic, p.title
FROM goals g
LEFT JOIN plan_tasks p ON $2 AND p.user_id = g.user_id AND p.completed
    AND p.task_key LIKE g.role || '/%'
WHERE g.user_id = $1
ORDER BY p.scheduled_date, p.id
`

	CreateInterview = `
INSERT INTO interview_sessions(user_id, role, current_level, target_level, mode)
VALUES($1, $2, $3, $4, $5)
RETURNING id
`

	InsertInterviewQuestion = `
INSERT INTO interview_questions(session_id, position, text)
VALUES($1, $2, $3)
`

	GetInterview = `
SELECT id, role, current_level, target_level, mode, status, started_at, completed_at
FROM interview_sessions
WHERE id = $1 AND user_id = $2
`

	GetLatestInterview = `
SELECT id, role, current_level, target_level, mode, status, started_at, completed_at
FROM interview_sessions
WHERE user_id = $1
ORDER BY started_at DESC, id DESC
LIMIT 1
`

	ListInterviewQuestions = `
SELECT id, position, text, answer, feedback, score, answered_at
FROM interview_questions
WHERE session_id = $1
ORDER BY position
`

	LockInterview = `
SELECT status, mode
FROM interview_sessions
WHERE id = $1 AND user_id = $2
FOR UPDATE
`

	GetInterviewAnswer = `
SELECT text, answer
FROM interview_questions
WHERE id = $1 AND session_id = $2
`

	NextInterviewQuestion = `
SELECT id
FROM interview_questions
WHERE session_id = $1 AND answer IS NULL
ORDER BY position LIMIT 1
`

	SaveInterviewAnswer = `
UPDATE interview_questions
    SET answer = $2,
    feedback = $3,
    score = $4,
    answered_at = NOW()
WHERE id = $1
`

	CompleteInterview = `
UPDATE interview_sessions
    SET status = 'completed',
    completed_at = NOW()
WHERE id = $1 AND NOT EXISTS(SELECT 1 FROM interview_questions WHERE session_id = $1 AND answer IS NULL)
`
)
