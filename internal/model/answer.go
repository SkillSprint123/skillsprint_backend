package model

import "time"

type CheckAnswerRequest struct {
	OptionID  int64  `json:"option_id"`
	SessionID *int64 `json:"session_id,omitempty"`
}
type CheckAnswerResponse struct {
	IsCorrect bool `json:"is_correct"`
}
type AnswerAttempt struct {
	ID         int64     `json:"id"`
	QuestionID int64     `json:"question_id"`
	OptionID   int64     `json:"option_id"`
	IsCorrect  bool      `json:"is_correct"`
	AnsweredAt time.Time `json:"answered_at"`
}
