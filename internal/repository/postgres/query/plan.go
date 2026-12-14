package query

// SQL statements for plan.
const (
	ReviewTaskPrefix = "interview-review/"
	isReviewTask     = "task_key LIKE '" + ReviewTaskPrefix + "%'"

	ListPlanTasks = `
SELECT id, topic, title, kind, estimated_minutes, to_char(scheduled_date, 'YYYY-MM-DD'), completed,
    completed_at, ` + isReviewTask + `
FROM plan_tasks
WHERE user_id = $1
ORDER BY scheduled_date, id
`

	SetTaskCompleted = `
UPDATE plan_tasks
    SET completed = $3,
    completed_at = CASE WHEN $3 THEN COALESCE(completed_at, NOW()) ELSE NULL END
WHERE id = $1 AND user_id = $2
RETURNING id, topic, title, kind, estimated_minutes, to_char(scheduled_date, 'YYYY-MM-DD'), completed,
    completed_at, ` + isReviewTask + `
`

	GetReviewTaskID = `
SELECT id FROM plan_tasks WHERE user_id = $1 AND task_key = $2
`

	SaveReviewTask = `
INSERT INTO plan_tasks(user_id, task_key, topic, title, kind, estimated_minutes, scheduled_date)
VALUES($1, $2, $3, 'Разобрать тему «' || $3::TEXT || '»', 'theory', 15, $4)
ON CONFLICT(user_id, task_key) DO UPDATE SET task_key = EXCLUDED.task_key
RETURNING id
`
)
