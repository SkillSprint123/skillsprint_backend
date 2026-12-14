package query

// SQL statements for question.
const (
	GetQuestion = `
SELECT id, text, topic, difficulty
FROM public.questions
WHERE id = $1 AND practice_session_id IS NULL
`

	ListQuestions = `
SELECT id, text, topic, difficulty
FROM public.questions
WHERE practice_session_id IS NULL AND (topic = $1 OR $1 = '')
ORDER BY id
`

	CreateQuestion = `
INSERT INTO public.questions(text, topic, difficulty)
VALUES($1, $2, $3)
RETURNING id
`

	UpdateQuestion = `
UPDATE public.questions
    SET text = $1,
    topic = $2,
    difficulty = $3
WHERE id = $4 AND practice_session_id IS NULL
RETURNING id, text, topic, difficulty
`

	DeleteQuestion = `
DELETE FROM public.questions
WHERE id = $1 AND practice_session_id IS NULL
`
)
