package query

// SQL statements for practice.
const (
	SelectPracticeQuestions = `
SELECT q.id
FROM questions q
WHERE q.practice_session_id IS NULL AND ($1 = '' OR q.topic = $1) AND($2 = '' OR q.difficulty = $2) AND EXISTS(SELECT 1 FROM question_options o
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

	CreateGeneratedQuestion = `
INSERT INTO questions(text, topic, difficulty, practice_session_id, practice_explanation, practice_review_topic, practice_source_ids)
VALUES($1, $2, $3, $4, $5, NULLIF($6, ''), $7::TEXT[])
RETURNING id
`

	CreateGeneratedOption = `
INSERT INTO question_options(question_id, text, is_correct, position, practice_explanation)
VALUES($1, $2, $3, $4, $5)
`

	GetPractice = `
SELECT id, status, started_at, completed_at
FROM practice_sessions
WHERE id = $1 AND user_id = $2
`

	ListPracticeQuestions = `
SELECT q.id, q.text, q.topic, q.difficulty, sq.position, a.option_id, a.is_correct,
    q.practice_explanation, COALESCE(q.practice_review_topic, q.topic), array_to_json(q.practice_source_ids),
    array_to_json(a.option_ids)
FROM practice_session_questions sq JOIN questions q ON q.id = sq.question_id
LEFT JOIN answer_attempts a ON a.session_id = sq.session_id AND a.question_id = sq.question_id
WHERE sq.session_id = $1
ORDER BY sq.position
`

	ListPracticeOptions = `
SELECT id, question_id, text, position, is_correct, COALESCE(practice_explanation, '')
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
SELECT o.is_correct
FROM question_options o JOIN questions q ON q.id = o.question_id
WHERE o.question_id = $1 AND o.id = $2 AND q.practice_session_id IS NULL
`

	GetGeneratedAnswer = `
SELECT q.practice_explanation, q.text, q.topic, COALESCE(q.practice_review_topic, q.topic),
    array_to_json(q.practice_source_ids), array_to_json(a.option_ids)
FROM questions q
LEFT JOIN answer_attempts a ON a.question_id = q.id AND a.session_id = q.practice_session_id
WHERE q.practice_session_id = $1 AND q.id = $2
`

	GetMissedPracticeTopic = `
SELECT COALESCE(q.practice_review_topic, q.topic)
FROM questions q
JOIN practice_sessions s ON s.id = q.practice_session_id
JOIN answer_attempts a ON a.session_id = s.id AND a.question_id = q.id AND a.user_id = s.user_id
WHERE s.id = $1 AND s.user_id = $2 AND q.id = $3 AND a.option_ids IS NOT NULL AND NOT a.is_correct
`

	InsertAnswerAttempt = `
INSERT INTO answer_attempts(user_id, question_id, option_id, is_correct, session_id)
VALUES($1, $2, $3, $4, $5)
`

	InsertPracticeSelection = `
INSERT INTO answer_attempts(user_id, question_id, option_ids, is_correct, session_id)
VALUES($1, $2, $3::BIGINT[], $4, $5)
`

	CompletePractice = `
UPDATE practice_sessions
    SET status = 'completed',
    completed_at = NOW()
WHERE id = $1 AND NOT EXISTS(SELECT 1 FROM practice_session_questions sq WHERE sq.session_id = $1 AND NOT
    EXISTS(SELECT 1 FROM answer_attempts a WHERE a.session_id = $1 AND a.question_id = sq.question_id))
`
)
