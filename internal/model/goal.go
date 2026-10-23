package model

import "time"

type GoalSettings struct {
	Role          string `json:"role"`
	CurrentLevel  string `json:"current_level"`
	TargetLevel   string `json:"target_level"`
	InterviewDate string `json:"interview_date"`
	DailyMinutes  int    `json:"daily_minutes"`
}

type Goal struct {
	GoalSettings
	UpdatedAt          time.Time `json:"updated_at"`
	DaysUntilInterview int       `json:"days_until_interview"`
}
