package model

import "time"

type PlanTask struct {
	ID               int64      `json:"id"`
	Topic            string     `json:"topic"`
	Title            string     `json:"title"`
	Kind             string     `json:"kind"`
	EstimatedMinutes int        `json:"estimated_minutes"`
	ScheduledDate    string     `json:"scheduled_date"`
	Completed        bool       `json:"completed"`
	CompletedAt      *time.Time `json:"completed_at"`
	FromReview       bool       `json:"from_review,omitempty"`
}

type PlanTopic struct {
	Topic           string  `json:"topic"`
	TotalTasks      int     `json:"total_tasks"`
	CompletedTasks  int     `json:"completed_tasks"`
	ProgressPercent float64 `json:"progress_percent"`
}

type Plan struct {
	Goal            *Goal       `json:"goal"`
	Topics          []PlanTopic `json:"topics"`
	Tasks           []PlanTask  `json:"tasks"`
	Today           []PlanTask  `json:"today"`
	TotalTasks      int         `json:"total_tasks"`
	CompletedTasks  int         `json:"completed_tasks"`
	ProgressPercent float64     `json:"progress_percent"`
}
