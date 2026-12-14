package query

// SQL statements for goal.
const (
	GetGoal = `
SELECT role, current_level, target_level, to_char(interview_date, 'YYYY-MM-DD'), daily_minutes, updated_at
FROM goals
WHERE user_id = $1
`

	LockUser = `
SELECT id
FROM users
WHERE id = $1
FOR UPDATE
`

	UpsertGoal = `
INSERT INTO goals(user_id, role, current_level, target_level, interview_date, daily_minutes)
VALUES($1, $2, $3, $4, $5, $6)
ON CONFLICT(user_id)
    DO UPDATE SET role = EXCLUDED.role,
    current_level = EXCLUDED.current_level,
    target_level = EXCLUDED.target_level,
    interview_date = EXCLUDED.interview_date,
    daily_minutes = EXCLUDED.daily_minutes,
    updated_at = NOW()
`

	DeleteOtherRoleTasks = `
DELETE FROM plan_tasks
WHERE user_id = $1 AND task_key NOT LIKE $2 AND NOT (` + isReviewTask + `)
`

	InsertPlanTask = `
INSERT INTO plan_tasks(user_id, task_key, topic, title, kind, estimated_minutes, scheduled_date)
VALUES($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT(user_id, task_key) DO NOTHING
`
)
