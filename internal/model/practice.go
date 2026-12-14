package model

import "time"

type PracticeQuestion struct {
	Question
	Position         int               `json:"position"`
	Options          []QuestionOptions `json:"options"`
	Answered         bool              `json:"answered"`
	SelectedOptionID *int64            `json:"selected_option_id"`
	IsCorrect        *bool             `json:"is_correct"`
	Multiple         bool              `json:"multiple,omitempty"`
	Review           *PracticeReview   `json:"review,omitempty"`
}

type PracticeReview struct {
	IsCorrect   bool                   `json:"is_correct"`
	Explanation string                 `json:"explanation"`
	Options     []PracticeOptionReview `json:"options"`
	Topic       string                 `json:"topic"`
	Sources     []DocumentationSource  `json:"sources"`
	PlanTaskID  *int64                 `json:"plan_task_id,omitempty"`
}

type PracticeOptionReview struct {
	OptionID    int64  `json:"option_id"`
	Selected    bool   `json:"selected"`
	IsCorrect   bool   `json:"is_correct"`
	Explanation string `json:"explanation"`
}

type GeneratedPracticeQuestion struct {
	Text        string                    `json:"text"`
	Explanation string                    `json:"explanation"`
	ReviewTopic string                    `json:"review_topic"`
	SourceIDs   []string                  `json:"source_ids"`
	Options     []GeneratedPracticeOption `json:"options"`
}

type GeneratedPracticeOption struct {
	Text        string `json:"text"`
	Correct     *bool  `json:"is_correct"`
	Explanation string `json:"explanation"`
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
