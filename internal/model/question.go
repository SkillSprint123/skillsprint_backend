package model

type Question struct {
	ID         int64  `json:"id"`
	Text       string `json:"text"`
	Topic      string `json:"topic"`
	Difficulty string `json:"difficulty"`
}

type QuestionOptions struct {
	ID         int64  `json:"id"`
	QuestionID int64  `json:"question_id"`
	Text       string `json:"text"`
	IsCorrect  bool   `json:"-"`
	Position   int64  `json:"position"`
}
