package model

import "time"

type User struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Headline string `json:"headline"`
	Timezone string `json:"timezone"`
	IsAdmin  bool   `json:"is_admin"`
}
type GoalInput struct {
	Role          string `json:"role"`
	CurrentLevel  string `json:"current_level"`
	TargetLevel   string `json:"target_level"`
	InterviewDate string `json:"interview_date"`
	DailyMinutes  int    `json:"daily_minutes"`
}
type Goal struct {
	GoalInput
	UpdatedAt          time.Time `json:"updated_at"`
	DaysUntilInterview int       `json:"days_until_interview"`
}
type PlanTask struct {
	ID               int64      `json:"id"`
	Topic            string     `json:"topic"`
	Title            string     `json:"title"`
	Kind             string     `json:"kind"`
	EstimatedMinutes int        `json:"estimated_minutes"`
	ScheduledDate    string     `json:"scheduled_date"`
	Completed        bool       `json:"completed"`
	CompletedAt      *time.Time `json:"completed_at"`
}
type PlanTopic struct {
	Topic           string  `json:"topic"`
	TotalTasks      int     `json:"total_tasks"`
	CompletedTasks  int     `json:"completed_tasks"`
	ProgressPercent float64 `json:"progress_percent"`
}
type Plan struct {
	Goal            *Goal       `json:"goal"`
	Topics          []PlanTopic `json:"topics"`
	Tasks           []PlanTask  `json:"tasks"`
	Today           []PlanTask  `json:"today"`
	TotalTasks      int         `json:"total_tasks"`
	CompletedTasks  int         `json:"completed_tasks"`
	ProgressPercent float64     `json:"progress_percent"`
}
type PracticeQuestion struct {
	Question
	Position         int               `json:"position"`
	Options          []QuestionOptions `json:"options"`
	Answered         bool              `json:"answered"`
	SelectedOptionID *int64            `json:"selected_option_id"`
	IsCorrect        *bool             `json:"is_correct"`
}
type PracticeSession struct {
	ID                int64              `json:"id"`
	Status            string             `json:"status"`
	StartedAt         time.Time          `json:"started_at"`
	CompletedAt       *time.Time         `json:"completed_at"`
	TotalQuestions    int                `json:"total_questions"`
	AnsweredQuestions int                `json:"answered_questions"`
	CorrectAnswers    int                `json:"correct_answers"`
	CurrentPosition   int                `json:"current_position"`
	Questions         []PracticeQuestion `json:"questions"`
}
type InterviewQuestion struct {
	ID         int64      `json:"id"`
	Position   int        `json:"position"`
	Text       string     `json:"text"`
	Answer     *string    `json:"answer"`
	Feedback   *string    `json:"feedback"`
	Score      *int       `json:"score"`
	AnsweredAt *time.Time `json:"answered_at"`
}
type InterviewSession struct {
	ID                int64               `json:"id"`
	Role              string              `json:"role"`
	CurrentLevel      string              `json:"current_level"`
	TargetLevel       string              `json:"target_level"`
	Mode              string              `json:"mode"`
	Status            string              `json:"status"`
	StartedAt         time.Time           `json:"started_at"`
	CompletedAt       *time.Time          `json:"completed_at"`
	TotalQuestions    int                 `json:"total_questions"`
	AnsweredQuestions int                 `json:"answered_questions"`
	CurrentPosition   int                 `json:"current_position"`
	AverageScore      *float64            `json:"average_score"`
	Questions         []InterviewQuestion `json:"questions"`
}
type StudySession struct {
	ID            int64      `json:"id"`
	Kind          string     `json:"kind"`
	StartedAt     time.Time  `json:"started_at"`
	ActiveSeconds int        `json:"active_seconds"`
	LastSequence  int        `json:"last_sequence"`
	CompletedAt   *time.Time `json:"completed_at"`
}
type ProgressSummary struct {
	TotalAttempts      int     `json:"total_attempts"`
	CorrectAttempts    int     `json:"correct_attempts"`
	QuestionsCompleted int     `json:"questions_completed"`
	AccuracyPercent    float64 `json:"accuracy_percent"`
	StudySeconds       int     `json:"study_seconds"`
	StreakDays         int     `json:"streak_days"`
}
type DailyActivity struct {
	Date            string `json:"date"`
	Attempts        int    `json:"attempts"`
	CorrectAttempts int    `json:"correct_attempts"`
	StudySeconds    int    `json:"study_seconds"`
	Active          bool   `json:"active"`
}
type TopicProgress struct {
	Topic           string  `json:"topic"`
	Attempts        int     `json:"attempts"`
	CorrectAttempts int     `json:"correct_attempts"`
	AccuracyPercent float64 `json:"accuracy_percent"`
}
type Progress struct {
	From         string           `json:"from"`
	To           string           `json:"to"`
	Timezone     string           `json:"timezone"`
	Summary      ProgressSummary  `json:"summary"`
	Days         []DailyActivity  `json:"days"`
	Topics       []TopicProgress  `json:"topics"`
	NextFocus    *PlanTask        `json:"next_focus"`
	LastPractice *PracticeSession `json:"last_practice"`
}
type Overview struct {
	User     User     `json:"user"`
	Plan     Plan     `json:"plan"`
	Progress Progress `json:"progress"`
}
