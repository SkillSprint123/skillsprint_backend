package model

import "time"

type StudySession struct {
	ID            int64      `json:"id"`
	Kind          string     `json:"kind"`
	StartedAt     time.Time  `json:"started_at"`
	ActiveSeconds int        `json:"active_seconds"`
	LastSequence  int        `json:"last_sequence"`
	CompletedAt   *time.Time `json:"completed_at"`
}
