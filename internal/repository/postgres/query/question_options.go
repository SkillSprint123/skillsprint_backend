package query

// SQL statements for questionOptions.
const (
	ListQuestionOptions = `
SELECT id, question_id, text, is_correct, position
FROM public.question_options
WHERE question_id = $1
ORDER BY position
`
)
