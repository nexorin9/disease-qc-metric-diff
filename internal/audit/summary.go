package audit

import "time"

// Summary 是 run 摘要。
type Summary struct {
	RunID         string    `json:"run_id"`
	StartedAt     time.Time `json:"started_at"`
	FinishedAt    time.Time `json:"finished_at"`
	Periods       []string  `json:"periods"`
	Depts         []string  `json:"depts"`
	Samples       int       `json:"samples"`
	Pairs         int       `json:"pairs"`
	Discrepancies int       `json:"discrepancies"`
	Writebacks    int       `json:"writebacks"`
	Notifications int       `json:"notifications"`
	ModelCalls    int       `json:"model_calls"`
	Errors        int       `json:"errors"`
	DurationMS    int64     `json:"duration_ms"`
}

// Finish 收口摘要计时。
func (s *Summary) Finish() {
	s.FinishedAt = time.Now()
	s.DurationMS = s.FinishedAt.Sub(s.StartedAt).Milliseconds()
}
