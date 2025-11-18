package models

import "time"

// CheckRuns represents CI check runs for a PR
type CheckRuns struct {
	TotalCount int         `json:"total_count"`
	CheckRuns  []*CheckRun `json:"check_runs"`
}

// CheckRun represents a single CI check
type CheckRun struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Status      string     `json:"status"`      // queued, in_progress, completed
	Conclusion  *string    `json:"conclusion"`  // success, failure, neutral, cancelled, timed_out, action_required
	StartedAt   time.Time  `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
	HTMLURL     string     `json:"html_url"`
}

// WorkflowRun represents a GitHub Actions workflow run
type WorkflowRun struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Status     string     `json:"status"`
	Conclusion *string    `json:"conclusion"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	RunNumber  int        `json:"run_number"`
	Event      string     `json:"event"`
	HTMLURL    string     `json:"html_url"`
}

// RateLimit represents GitHub API rate limit info
type RateLimit struct {
	Limit     int       `json:"limit"`
	Remaining int       `json:"remaining"`
	Reset     time.Time `json:"reset"`
}

