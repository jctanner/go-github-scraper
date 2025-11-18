package github

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/jctanner/go-github-scraper/pkg/models"
)

// Client manages GitHub API interactions
type Client struct {
	baseURL    string
	httpClient *http.Client
	token      string
	perPage    int // Configurable, default 100
}

// New creates a new GitHub client with default settings
func New(token string) *Client {
	return &Client{
		baseURL:    "https://api.github.com",
		httpClient: &http.Client{Timeout: 30 * time.Second},
		token:      token,
		perPage:    100,
	}
}

// NewWithBaseURL creates a client for GitHub Enterprise
func NewWithBaseURL(baseURL, token string) *Client {
	return &Client{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		token:      token,
		perPage:    100,
	}
}

// SetPerPage sets the number of items per page (1-100)
func (c *Client) SetPerPage(size int) {
	if size < 1 {
		size = 1
	}
	if size > 100 {
		size = 100
	}
	c.perPage = size
}

// doRequest performs an HTTP request with authentication and retry logic
func (c *Client) doRequest(method, path string, query url.Values) ([]byte, error) {
	return c.doRequestWithRetry(method, path, query, 3)
}

// doRequestWithRetry performs an HTTP request with retry logic for rate limits
func (c *Client) doRequestWithRetry(method, path string, query url.Values, maxRetries int) ([]byte, error) {
	reqURL := c.baseURL + path
	if len(query) > 0 {
		reqURL += "?" + query.Encode()
	}

	log.Printf("Request: %s %s", method, reqURL)

	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			log.Printf("Retry attempt %d/%d", attempt, maxRetries)
		}

		req, err := http.NewRequest(method, reqURL, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}

		// Set headers (GitHub API v3)
		req.Header.Set("Authorization", "token "+c.token)
		req.Header.Set("Accept", "application/vnd.github.v3+json")
		req.Header.Set("User-Agent", "go-github-scraper/0.1.0")

		// Execute request
		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("request failed: %w", err)
			if attempt < maxRetries {
				waitTime := time.Duration(1<<uint(attempt+1)) * time.Second
				log.Printf("Request error. Waiting %v before retry...", waitTime)
				time.Sleep(waitTime)
			}
			continue
		}

		// Read response body
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("failed to read response body: %w", err)
			if attempt < maxRetries {
				waitTime := time.Duration(1<<uint(attempt+1)) * time.Second
				log.Printf("Read error. Waiting %v before retry...", waitTime)
				time.Sleep(waitTime)
			}
			continue
		}

		// Success!
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			log.Printf("Request successful (status %d)", resp.StatusCode)
			return body, nil
		}

		// Handle rate limiting (403 with X-RateLimit-Remaining: 0)
		if resp.StatusCode == 403 {
			remaining := resp.Header.Get("X-RateLimit-Remaining")
			if remaining == "0" {
				resetTime := resp.Header.Get("X-RateLimit-Reset")
				if resetTime != "" {
					if resetUnix, err := strconv.ParseInt(resetTime, 10, 64); err == nil {
						waitUntil := time.Unix(resetUnix, 0)
						waitTime := time.Until(waitUntil)
						if waitTime > 0 {
							log.Printf("Rate limit exceeded. Waiting %v until reset...", waitTime)
							time.Sleep(waitTime)
							continue
						}
					}
				}
			}
			// If not rate limit, treat as error
			log.Printf("API error: status %d (Forbidden)", resp.StatusCode)
			return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
		}

		// Handle 404
		if resp.StatusCode == 404 {
			return nil, fmt.Errorf("not found (404): %s", string(body))
		}

		// Other errors (don't retry)
		log.Printf("API error: status %d", resp.StatusCode)
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	log.Printf("Max retries (%d) exceeded", maxRetries)
	return nil, fmt.Errorf("max retries exceeded: %w", lastErr)
}

// PRListResponse represents a list of PRs from the API
type PRListResponse struct {
	PRs        []*models.PullRequest
	TotalCount int
	NextPage   int
}

// IssueListResponse represents a list of issues from the API
type IssueListResponse struct {
	Issues     []*models.Issue
	TotalCount int
	NextPage   int
}

// CheckRunsResponse represents check runs from the API
type CheckRunsResponse struct {
	CheckRuns *models.CheckRuns
}

// WorkflowRunsResponse represents workflow runs from the API
type WorkflowRunsResponse struct {
	WorkflowRuns []*models.WorkflowRun
	TotalCount   int
}

// ListPullRequests lists all PRs for a repository
func (c *Client) ListPullRequests(owner, repo string, state string, page int) (*PRListResponse, error) {
	path := fmt.Sprintf("/repos/%s/%s/pulls", owner, repo)
	query := url.Values{}
	query.Set("state", state)
	query.Set("per_page", fmt.Sprintf("%d", c.perPage))
	query.Set("page", fmt.Sprintf("%d", page))
	query.Set("sort", "updated")
	query.Set("direction", "desc")

	body, err := c.doRequest("GET", path, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list PRs: %w", err)
	}

	var prs []*models.PullRequest
	if err := json.Unmarshal(body, &prs); err != nil {
		return nil, fmt.Errorf("failed to parse PRs: %w", err)
	}

	return &PRListResponse{
		PRs:      prs,
		NextPage: page + 1,
	}, nil
}

// GetPullRequest fetches a single PR with all details
func (c *Client) GetPullRequest(owner, repo string, number int) (*models.PullRequest, error) {
	path := fmt.Sprintf("/repos/%s/%s/pulls/%d", owner, repo, number)

	body, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get PR: %w", err)
	}

	var pr models.PullRequest
	if err := json.Unmarshal(body, &pr); err != nil {
		return nil, fmt.Errorf("failed to parse PR: %w", err)
	}

	return &pr, nil
}

// GetPullRequestWithHistory fetches PR with reviews, comments, and commits
func (c *Client) GetPullRequestWithHistory(owner, repo string, number int) (*models.PullRequestWithHistory, time.Duration, error) {
	start := time.Now()

	// Get the PR itself
	pr, err := c.GetPullRequest(owner, repo, number)
	if err != nil {
		return nil, 0, err
	}

	prWithHistory := &models.PullRequestWithHistory{
		PullRequest: *pr,
	}

	// Get reviews
	reviews, err := c.getPullRequestReviews(owner, repo, number)
	if err != nil {
		log.Printf("Warning: failed to fetch reviews for PR #%d: %v", number, err)
	} else {
		prWithHistory.Reviews = reviews
	}

	// Get comments
	comments, err := c.getPullRequestComments(owner, repo, number)
	if err != nil {
		log.Printf("Warning: failed to fetch comments for PR #%d: %v", number, err)
	} else {
		prWithHistory.Comments = comments
	}

	// Get commits
	commits, err := c.getPullRequestCommits(owner, repo, number)
	if err != nil {
		log.Printf("Warning: failed to fetch commits for PR #%d: %v", number, err)
	} else {
		prWithHistory.Commits = commits
	}

	// Get files changed
	files, err := c.getPullRequestFiles(owner, repo, number)
	if err != nil {
		log.Printf("Warning: failed to fetch files for PR #%d: %v", number, err)
	} else {
		prWithHistory.Files = files
	}

	duration := time.Since(start)
	return prWithHistory, duration, nil
}

// getPullRequestReviews fetches reviews for a PR
func (c *Client) getPullRequestReviews(owner, repo string, number int) ([]*models.Review, error) {
	path := fmt.Sprintf("/repos/%s/%s/pulls/%d/reviews", owner, repo, number)

	body, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var reviews []*models.Review
	if err := json.Unmarshal(body, &reviews); err != nil {
		return nil, fmt.Errorf("failed to parse reviews: %w", err)
	}

	return reviews, nil
}

// getPullRequestComments fetches comments for a PR
func (c *Client) getPullRequestComments(owner, repo string, number int) ([]*models.Comment, error) {
	path := fmt.Sprintf("/repos/%s/%s/pulls/%d/comments", owner, repo, number)

	body, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var comments []*models.Comment
	if err := json.Unmarshal(body, &comments); err != nil {
		return nil, fmt.Errorf("failed to parse comments: %w", err)
	}

	return comments, nil
}

// getPullRequestCommits fetches commits for a PR
func (c *Client) getPullRequestCommits(owner, repo string, number int) ([]*models.Commit, error) {
	path := fmt.Sprintf("/repos/%s/%s/pulls/%d/commits", owner, repo, number)

	body, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	// GitHub returns commits in a different format, we need to parse and simplify
	var rawCommits []map[string]interface{}
	if err := json.Unmarshal(body, &rawCommits); err != nil {
		return nil, fmt.Errorf("failed to parse commits: %w", err)
	}

	var commits []*models.Commit
	for _, raw := range rawCommits {
		commit := &models.Commit{
			SHA: raw["sha"].(string),
		}
		if commitData, ok := raw["commit"].(map[string]interface{}); ok {
			if msg, ok := commitData["message"].(string); ok {
				commit.Message = msg
			}
		}
		commits = append(commits, commit)
	}

	return commits, nil
}

// getPullRequestFiles fetches the list of files changed in a PR
func (c *Client) getPullRequestFiles(owner, repo string, number int) ([]*models.FileChange, error) {
	path := fmt.Sprintf("/repos/%s/%s/pulls/%d/files", owner, repo, number)

	body, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var files []*models.FileChange
	if err := json.Unmarshal(body, &files); err != nil {
		return nil, fmt.Errorf("failed to parse files: %w", err)
	}

	return files, nil
}

// GetPullRequestChecks fetches CI/check run data for a PR
func (c *Client) GetPullRequestChecks(owner, repo string, ref string) (*CheckRunsResponse, error) {
	path := fmt.Sprintf("/repos/%s/%s/commits/%s/check-runs", owner, repo, ref)

	body, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get check runs: %w", err)
	}

	var checkRuns models.CheckRuns
	if err := json.Unmarshal(body, &checkRuns); err != nil {
		return nil, fmt.Errorf("failed to parse check runs: %w", err)
	}

	return &CheckRunsResponse{CheckRuns: &checkRuns}, nil
}

// GetWorkflowRuns fetches GitHub Actions workflow runs for a PR
func (c *Client) GetWorkflowRuns(owner, repo string, prNumber int) (*WorkflowRunsResponse, error) {
	path := fmt.Sprintf("/repos/%s/%s/actions/runs", owner, repo)
	query := url.Values{}
	query.Set("event", "pull_request")
	// Note: GitHub doesn't have a direct filter for PR number in workflow runs API
	// We may need to fetch all and filter, or use a different approach

	body, err := c.doRequest("GET", path, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get workflow runs: %w", err)
	}

	var response struct {
		TotalCount   int                     `json:"total_count"`
		WorkflowRuns []*models.WorkflowRun `json:"workflow_runs"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse workflow runs: %w", err)
	}

	return &WorkflowRunsResponse{
		WorkflowRuns: response.WorkflowRuns,
		TotalCount:   response.TotalCount,
	}, nil
}

// ListIssues lists all issues for a repository
func (c *Client) ListIssues(owner, repo string, state string, page int) (*IssueListResponse, error) {
	path := fmt.Sprintf("/repos/%s/%s/issues", owner, repo)
	query := url.Values{}
	query.Set("state", state)
	query.Set("per_page", fmt.Sprintf("%d", c.perPage))
	query.Set("page", fmt.Sprintf("%d", page))
	query.Set("sort", "updated")
	query.Set("direction", "desc")

	body, err := c.doRequest("GET", path, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list issues: %w", err)
	}

	var issues []*models.Issue
	if err := json.Unmarshal(body, &issues); err != nil {
		return nil, fmt.Errorf("failed to parse issues: %w", err)
	}

	return &IssueListResponse{
		Issues:   issues,
		NextPage: page + 1,
	}, nil
}

// GetIssue fetches a single issue with all details
func (c *Client) GetIssue(owner, repo string, number int) (*models.Issue, error) {
	path := fmt.Sprintf("/repos/%s/%s/issues/%d", owner, repo, number)

	body, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get issue: %w", err)
	}

	var issue models.Issue
	if err := json.Unmarshal(body, &issue); err != nil {
		return nil, fmt.Errorf("failed to parse issue: %w", err)
	}

	return &issue, nil
}

// GetAllPRsInRepo fetches all PR numbers for a repository
func (c *Client) GetAllPRsInRepo(owner, repo string, state string, limit int) ([]int, error) {
	var allNumbers []int
	page := 1

	log.Printf("Fetching PRs with per_page: %d", c.perPage)
	if limit > 0 {
		log.Printf("Limiting fetch to %d PRs", limit)
	}

	for {
		resp, err := c.ListPullRequests(owner, repo, state, page)
		if err != nil {
			return nil, err
		}

		if len(resp.PRs) == 0 {
			break
		}

		for _, pr := range resp.PRs {
			allNumbers = append(allNumbers, pr.Number)

			// Check if we've hit the limit
			if limit > 0 && len(allNumbers) >= limit {
				log.Printf("Reached limit of %d PRs, stopping fetch", limit)
				return allNumbers, nil
			}
		}

		// If we got fewer than perPage, we've reached the end
		if len(resp.PRs) < c.perPage {
			break
		}

		page++

		// Small delay between pagination requests to be polite
		time.Sleep(200 * time.Millisecond)
	}

	return allNumbers, nil
}

// GetAllIssuesInRepo fetches all issue numbers for a repository
func (c *Client) GetAllIssuesInRepo(owner, repo string, state string, limit int) ([]int, error) {
	var allNumbers []int
	page := 1

	log.Printf("Fetching issues with per_page: %d", c.perPage)
	if limit > 0 {
		log.Printf("Limiting fetch to %d issues", limit)
	}

	for {
		resp, err := c.ListIssues(owner, repo, state, page)
		if err != nil {
			return nil, err
		}

		if len(resp.Issues) == 0 {
			break
		}

		for _, issue := range resp.Issues {
			allNumbers = append(allNumbers, issue.Number)

			// Check if we've hit the limit
			if limit > 0 && len(allNumbers) >= limit {
				log.Printf("Reached limit of %d issues, stopping fetch", limit)
				return allNumbers, nil
			}
		}

		// If we got fewer than perPage, we've reached the end
		if len(resp.Issues) < c.perPage {
			break
		}

		page++

		// Small delay between pagination requests to be polite
		time.Sleep(200 * time.Millisecond)
	}

	return allNumbers, nil
}

// TestConnection verifies the GitHub connection and authentication
func (c *Client) TestConnection() error {
	_, err := c.doRequest("GET", "/user", nil)
	if err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}
	log.Printf("Connection test successful")
	return nil
}

// GetRateLimit checks current API rate limit status
func (c *Client) GetRateLimit() (*models.RateLimit, error) {
	body, err := c.doRequest("GET", "/rate_limit", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get rate limit: %w", err)
	}

	var response struct {
		Resources struct {
			Core models.RateLimit `json:"core"`
		} `json:"resources"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse rate limit: %w", err)
	}

	return &response.Resources.Core, nil
}

