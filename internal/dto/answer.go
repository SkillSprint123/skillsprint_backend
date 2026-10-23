package dto

type CheckAnswerRequest struct {
	OptionID  int64  `json:"option_id"`
	SessionID *int64 `json:"session_id,omitempty"`
}

type CheckAnswerResponse struct {
	IsCorrect bool `json:"is_correct"`
}

type AnswerStatsResponse struct {
	TotalAttempts   int `json:"total_attempts"`
	CorrectAttempts int `json:"correct_attempts"`
}
