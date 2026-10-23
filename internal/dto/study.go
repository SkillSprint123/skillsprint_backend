package dto

type StartStudyRequest struct {
	Kind string `json:"kind"`
}

type StudyReportRequest struct {
	Sequence      int  `json:"sequence"`
	ActiveSeconds *int `json:"active_seconds"`
	Completed     bool `json:"completed"`
}
