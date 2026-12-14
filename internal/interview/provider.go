package interview

import (
	"context"
	"errors"

	"skillsprint_back/internal/model"
)

var ErrUnavailable = errors.New("Interview provider unavailable")

type QuestionRequest struct {
	Goal           model.GoalSettings    `json:"goal"`
	Count          int                   `json:"count"`
	CompletedTasks []model.InterviewTask `json:"completed_tasks"`
}

type Evaluation struct {
	Feedback string
	Score    *int
	Review   *model.InterviewReview
}

type Provider interface {
	Questions(context.Context, QuestionRequest) ([]string, error)
	Evaluate(context.Context, string, string) (Evaluation, error)
}

type PracticeGenerator interface {
	GeneratePractice(context.Context, string, string, int) ([]model.GeneratedPracticeQuestion, error)
}
