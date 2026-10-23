package model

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
