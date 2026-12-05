package dto

import "encoding/json"

type StartInterviewRequest struct {
	Mode  string          `json:"mode"`
	Count json.RawMessage `json:"count"`
}

type InterviewAnswerRequest struct {
	QuestionID int64  `json:"question_id"`
	Answer     string `json:"answer"`
}
