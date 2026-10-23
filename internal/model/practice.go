package model

import "time"

type PracticeQuestion struct {
	Question
	Position         int               `json:"position"`
	Options          []QuestionOptions `json:"options"`
	Answered         bool              `json:"answered"`
	SelectedOptionID *int64            `json:"selected_option_id"`
	IsCorrect        *bool             `json:"is_correct"`
}

type PracticeSession struct {
	ID                int64              `json:"id"`
	Status            string             `json:"status"`
	StartedAt         time.Time          `json:"started_at"`
	CompletedAt       *time.Time         `json:"completed_at"`
	TotalQuestions    int                `json:"total_questions"`
	AnsweredQuestions int                `json:"answered_questions"`
	CorrectAnswers    int                `json:"correct_answers"`
	CurrentPosition   int                `json:"current_position"`
	Questions         []PracticeQuestion `json:"questions"`
}
