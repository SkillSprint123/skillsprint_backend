package model

import "time"

type AnswerAttempt struct {
	ID         int64     `json:"id"`
	QuestionID int64     `json:"question_id"`
	OptionID   int64     `json:"option_id"`
	IsCorrect  bool      `json:"is_correct"`
	AnsweredAt time.Time `json:"answered_at"`
}
