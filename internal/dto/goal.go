package dto

import "skillsprint_back/internal/model"

type SaveGoalRequest struct {
	Role          string `json:"role"`
	CurrentLevel  string `json:"current_level"`
	TargetLevel   string `json:"target_level"`
	InterviewDate string `json:"interview_date"`
	DailyMinutes  int    `json:"daily_minutes"`
}

func (r SaveGoalRequest) Settings() model.GoalSettings {
	return model.GoalSettings{
		Role:          r.Role,
		CurrentLevel:  r.CurrentLevel,
		TargetLevel:   r.TargetLevel,
		InterviewDate: r.InterviewDate,
		DailyMinutes:  r.DailyMinutes}
}
