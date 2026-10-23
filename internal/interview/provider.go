package interview

import (
	"context"
	"errors"

	"skillsprint_back/internal/model"
)

var ErrUnavailable = errors.New("Interview provider unavailable")

type Evaluation struct {
	Feedback string `json:"feedback"`
	Score    *int   `json:"score"`
}

type Provider interface {
	Questions(context.Context, model.GoalSettings) ([]string, error)
	Evaluate(context.Context, string, string) (Evaluation, error)
}
