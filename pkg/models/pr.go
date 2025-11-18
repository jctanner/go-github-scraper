package models

import "time"

// PullRequest represents a GitHub pull request
type PullRequest struct {
	Number         int        `json:"number"`
	State          string     `json:"state"`
	Title          string     `json:"title"`
	Body           string     `json:"body"`
	User           *User      `json:"user"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	ClosedAt       *time.Time `json:"closed_at"`
	MergedAt       *time.Time `json:"merged_at"`
	MergeCommitSHA *string    `json:"merge_commit_sha"`
	Head           *PRRef     `json:"head"`
	Base           *PRRef     `json:"base"`
	Draft          bool       `json:"draft"`
	Merged         bool       `json:"merged"`
	Mergeable      *bool      `json:"mergeable"`
	Additions      int        `json:"additions"`
	Deletions      int        `json:"deletions"`
	ChangedFiles   int        `json:"changed_files"`
}

// PullRequestWithHistory includes reviews, comments, commits, and file changes
type PullRequestWithHistory struct {
	PullRequest
	Reviews   []*Review      `json:"reviews,omitempty"`
	Comments  []*Comment     `json:"comments,omitempty"`
	Commits   []*Commit      `json:"commits,omitempty"`
	Files     []*FileChange  `json:"files,omitempty"`
	CheckRuns *CheckRuns     `json:"check_runs,omitempty"`
	Workflows []*WorkflowRun `json:"workflows,omitempty"`
}

// Review represents a PR review
type Review struct {
	ID          int64     `json:"id"`
	User        *User     `json:"user"`
	Body        string    `json:"body"`
	State       string    `json:"state"` // APPROVED, CHANGES_REQUESTED, COMMENTED
	SubmittedAt time.Time `json:"submitted_at"`
}

// Comment represents a comment (on PR or issue)
type Comment struct {
	ID               int64     `json:"id"`
	User             *User     `json:"user"`
	Body             string    `json:"body"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
	Path             *string   `json:"path,omitempty"`               // File path (for review comments)
	Position         *int      `json:"position,omitempty"`           // Line position in diff (for review comments)
	OriginalPosition *int      `json:"original_position,omitempty"`  // Original line position
	CommitID         *string   `json:"commit_id,omitempty"`          // Commit SHA (for review comments)
	OriginalCommitID *string   `json:"original_commit_id,omitempty"` // Original commit SHA
	DiffHunk         *string   `json:"diff_hunk,omitempty"`          // CODE CONTEXT for review comments!
	Line             *int      `json:"line,omitempty"`               // Line number in file
	OriginalLine     *int      `json:"original_line,omitempty"`      // Original line number
	StartLine        *int      `json:"start_line,omitempty"`         // For multi-line comments
	StartSide        *string   `json:"start_side,omitempty"`         // LEFT or RIGHT
	Side             *string   `json:"side,omitempty"`               // LEFT or RIGHT
	InReplyToID      *int64    `json:"in_reply_to_id,omitempty"`    // For threaded comments
}

// Commit represents a commit in a PR
type Commit struct {
	SHA     string    `json:"sha"`
	Message string    `json:"message"`
	Author  *GitUser  `json:"author"`
	Date    time.Time `json:"date"`
}

// GitUser represents a git commit author
type GitUser struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// PRRef represents head or base reference in a PR
type PRRef struct {
	Ref  string `json:"ref"`
	SHA  string `json:"sha"`
	Repo *Repo  `json:"repo"`
}

// Repo represents a GitHub repository
type Repo struct {
	Name     string `json:"name"`
	FullName string `json:"full_name"`
}

// FileChange represents a file changed in a PR
type FileChange struct {
	SHA              string  `json:"sha"`
	Filename         string  `json:"filename"`
	Status           string  `json:"status"` // added, modified, deleted, renamed, copied, changed, unchanged
	Additions        int     `json:"additions"`
	Deletions        int     `json:"deletions"`
	Changes          int     `json:"changes"`
	Patch            *string `json:"patch,omitempty"`            // The diff for this file (may be null for binary files)
	PreviousFilename *string `json:"previous_filename,omitempty"` // If renamed
	BlobURL          string  `json:"blob_url,omitempty"`
	RawURL           string  `json:"raw_url,omitempty"`
	ContentsURL      string  `json:"contents_url,omitempty"`
}

