package dto

import "skillsprint_back/internal/model"

type QuestionRequest struct {
	// ID is accepted for compatibility, but the server always uses the URL/generated ID.
	ID         int64  `json:"id,omitempty"`
	Text       string `json:"text"`
	Topic      string `json:"topic"`
	Difficulty string `json:"difficulty"`
}

func (r QuestionRequest) Question() model.Question {
	return model.Question{
		Text:       r.Text,
		Topic:      r.Topic,
		Difficulty: r.Difficulty,
	}
}
