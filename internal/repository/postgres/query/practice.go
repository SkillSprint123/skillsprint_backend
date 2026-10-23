package query

// SQL statements for practice.
const (
	SelectPracticeQuestions = `
SELECT q.id
FROM questions q
WHERE($1 = '' OR q.topic = $1) AND($2 = '' OR q.difficulty = $2) AND EXISTS(SELECT 1 FROM question_options o
    WHERE o.question_id = q.id)
ORDER BY(SELECT COUNT(*) FROM answer_attempts a WHERE a.user_id = $3 AND a.question_id = q.id), q.id LIMIT
    $4
`

	CreatePractice = `
INSERT INTO practice_sessions(user_id)
VALUES($1)
RETURNING id
`

	InsertPracticeQuestion = `
INSERT INTO practice_session_questions(session_id, question_id, position)
VALUES($1, $2, $3)
`

	GetPractice = `
SELECT id, status, started_at, completed_at
FROM practice_sessions
WHERE id = $1 AND user_id = $2
`

	ListPracticeQuestions = `
SELECT q.id, q.text, q.topic, q.difficulty, sq.position, a.option_id, a.is_correct
FROM practice_session_questions sq JOIN questions q ON q.id = sq.question_id
LEFT JOIN answer_attempts a ON a.session_id = sq.session_id AND a.question_id = sq.question_id
WHERE sq.session_id = $1
ORDER BY sq.position
`

	ListPracticeOptions = `
SELECT id, question_id, text, position
FROM question_options
WHERE question_id = $1
ORDER BY position
`

	LockPractice = `
SELECT status
FROM practice_sessions
WHERE id = $1 AND user_id = $2
FOR UPDATE
`

	GetPracticeAnswer = `
SELECT option_id, is_correct
FROM answer_attempts
WHERE session_id = $1 AND question_id = $2
`

	NextPracticeQuestion = `
SELECT sq.question_id
FROM practice_session_questions sq
WHERE sq.session_id = $1 AND NOT EXISTS(SELECT 1 FROM answer_attempts a WHERE a.session_id = sq.session_id
    AND a.question_id = sq.question_id)
ORDER BY sq.position LIMIT 1
`

	CheckOption = `
SELECT is_correct
FROM question_options
WHERE question_id = $1 AND id = $2
`

	InsertAnswerAttempt = `
INSERT INTO answer_attempts(user_id, question_id, option_id, is_correct, session_id)
VALUES($1, $2, $3, $4, $5)
`

	CompletePractice = `
UPDATE practice_sessions
    SET status = 'completed',
    completed_at = NOW()
WHERE id = $1 AND NOT EXISTS(SELECT 1 FROM practice_session_questions sq WHERE sq.session_id = $1 AND NOT
    EXISTS(SELECT 1 FROM answer_attempts a WHERE a.session_id = $1 AND a.question_id = sq.question_id))
`
)
