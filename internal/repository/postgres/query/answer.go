package query

// SQL statements for answer.
const (
	CountAnswerAttempts = `
SELECT COUNT(*) AS total_attempts, COUNT(*) FILTER(WHERE is_correct) AS correct_attempts
FROM public.answer_attempts
WHERE user_id = $1
`
)
