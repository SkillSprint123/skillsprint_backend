package query

// SQL statements for plan.
const (
	ListPlanTasks = `
SELECT id, topic, title, kind, estimated_minutes, to_char(scheduled_date, 'YYYY-MM-DD'), completed,
    completed_at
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
    completed_at
`
)
