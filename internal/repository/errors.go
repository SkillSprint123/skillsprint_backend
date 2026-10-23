package repository

import "errors"

var (
	ErrNotFound         = errors.New("Resource not found")
	ErrConflict         = errors.New("Resource conflicts with current state")
	ErrInvalid          = errors.New("Invalid request")
	ErrQuestionNotFound = errors.New("question not found")
)
