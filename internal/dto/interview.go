package dto

type StartInterviewRequest struct {
	Mode string `json:"mode"`
}

type InterviewAnswerRequest struct {
	QuestionID int64  `json:"question_id"`
	Answer     string `json:"answer"`
}
