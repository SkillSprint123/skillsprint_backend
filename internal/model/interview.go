package model

import "time"

type InterviewTask struct {
	Topic string `json:"topic"`
	Title string `json:"title"`
}

type InterviewQuestion struct {
	ID         int64      `json:"id"`
	Position   int        `json:"position"`
	Text       string     `json:"text"`
	Answer     *string    `json:"answer"`
	Feedback   *string    `json:"feedback"`
	Score      *int       `json:"score"`
	AnsweredAt *time.Time `json:"answered_at"`
}

type InterviewSession struct {
	ID                int64               `json:"id"`
	Role              string              `json:"role"`
	CurrentLevel      string              `json:"current_level"`
	TargetLevel       string              `json:"target_level"`
	Mode              string              `json:"mode"`
	Status            string              `json:"status"`
	StartedAt         time.Time           `json:"started_at"`
	CompletedAt       *time.Time          `json:"completed_at"`
	TotalQuestions    int                 `json:"total_questions"`
	AnsweredQuestions int                 `json:"answered_questions"`
	CurrentPosition   int                 `json:"current_position"`
	AverageScore      *float64            `json:"average_score"`
	Questions         []InterviewQuestion `json:"questions"`
}
