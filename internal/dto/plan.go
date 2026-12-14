package dto

type UpdateTaskRequest struct {
	Completed *bool `json:"completed"`
}

type SavedReviewTopic struct {
	PlanTaskID int64 `json:"plan_task_id"`
}
