package cache

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jctanner/go-github-scraper/pkg/models"
)

// DiskCache manages local disk caching of GitHub data
type DiskCache struct {
	baseDir string
	host    string // e.g., "github.com" or "github.enterprise.example.com"
}

// NewDiskCache creates a new disk cache for a GitHub instance
func NewDiskCache(baseDir, host string) *DiskCache {
	return &DiskCache{
		baseDir: baseDir,
		host:    host,
	}
}

// Initialize creates the cache directory structure
func (d *DiskCache) Initialize() error {
	// Create base directory for this host
	hostPath := filepath.Join(d.baseDir, d.host, "repos")
	if err := os.MkdirAll(hostPath, 0755); err != nil {
		return fmt.Errorf("failed to create host directory: %w", err)
	}
	return nil
}

// getRepoPath returns the path for a specific repository
// Format: .data/github.com/repos/owner/repo/
func (d *DiskCache) getRepoPath(owner, repo string) string {
	return filepath.Join(d.baseDir, d.host, "repos", owner, repo)
}

// ensureRepoDir creates the directory structure for a repository
func (d *DiskCache) ensureRepoDir(owner, repo string) error {
	repoPath := d.getRepoPath(owner, repo)
	dirs := []string{
		filepath.Join(repoPath, "pulls"),
		filepath.Join(repoPath, "issues"),
		filepath.Join(repoPath, "workflows"),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	return nil
}

// CachedPR wraps a GitHub PR with cache metadata
type CachedPR struct {
	CacheMetadata CacheMetadata                   `json:"_cache_metadata"`
	GitHubData    *models.PullRequestWithHistory `json:"github_data"`
}

// CachedIssue wraps a GitHub issue with cache metadata
type CachedIssue struct {
	CacheMetadata CacheMetadata `json:"_cache_metadata"`
	GitHubData    *models.Issue `json:"github_data"`
}

// CacheMetadata contains information about when and how data was cached
type CacheMetadata struct {
	FetchedAt         time.Time `json:"fetched_at"`
	FetchedBy         string    `json:"fetched_by"`
	APICallDurationMS int64     `json:"api_call_duration_ms"`
	APIEndpoint       string    `json:"api_endpoint"`
	GitHubHost        string    `json:"github_host"`
}

// CacheStats contains statistics about the cache
type CacheStats struct {
	TotalPRs    int
	TotalIssues int
	TotalRepos  int
	CacheSize   int64 // in bytes
}

// RepoStats contains statistics for a specific repository
type RepoStats struct {
	Owner       string
	Repo        string
	TotalPRs    int
	TotalIssues int
	CacheSize   int64 // in bytes
}

// WritePR stores a PR to disk with fetch metadata
// Path: .data/{host}/repos/{owner}/{repo}/pulls/{number}.json
func (d *DiskCache) WritePR(owner, repo string, pr *models.PullRequestWithHistory, duration time.Duration) (string, error) {
	if err := d.ensureRepoDir(owner, repo); err != nil {
		return "", err
	}

	// Wrap with cache metadata
	cached := &CachedPR{
		CacheMetadata: CacheMetadata{
			FetchedAt:         time.Now().UTC(),
			FetchedBy:         "go-github-scraper/0.1.0",
			APICallDurationMS: duration.Milliseconds(),
			APIEndpoint:       fmt.Sprintf("/repos/%s/%s/pulls/%d", owner, repo, pr.Number),
			GitHubHost:        d.host,
		},
		GitHubData: pr,
	}

	// Marshal to JSON
	data, err := json.MarshalIndent(cached, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal PR: %w", err)
	}

	// Write to pulls directory
	repoPath := d.getRepoPath(owner, repo)
	prPath := filepath.Join(repoPath, "pulls", fmt.Sprintf("%d.json", pr.Number))
	if err := os.WriteFile(prPath, data, 0644); err != nil {
		return "", fmt.Errorf("failed to write PR file: %w", err)
	}

	return prPath, nil
}

// WriteIssue stores an issue to disk with fetch metadata
// Path: .data/{host}/repos/{owner}/{repo}/issues/{number}.json
func (d *DiskCache) WriteIssue(owner, repo string, issue *models.Issue) (string, error) {
	if err := d.ensureRepoDir(owner, repo); err != nil {
		return "", err
	}

	// Wrap with cache metadata
	cached := &CachedIssue{
		CacheMetadata: CacheMetadata{
			FetchedAt:         time.Now().UTC(),
			FetchedBy:         "go-github-scraper/0.1.0",
			APICallDurationMS: 0, // Not tracked for issues yet
			APIEndpoint:       fmt.Sprintf("/repos/%s/%s/issues/%d", owner, repo, issue.Number),
			GitHubHost:        d.host,
		},
		GitHubData: issue,
	}

	// Marshal to JSON
	data, err := json.MarshalIndent(cached, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal issue: %w", err)
	}

	// Write to issues directory
	repoPath := d.getRepoPath(owner, repo)
	issuePath := filepath.Join(repoPath, "issues", fmt.Sprintf("%d.json", issue.Number))
	if err := os.WriteFile(issuePath, data, 0644); err != nil {
		return "", fmt.Errorf("failed to write issue file: %w", err)
	}

	return issuePath, nil
}

// WritePRReviews stores PR reviews separately
// Path: .data/{host}/repos/{owner}/{repo}/pulls/{number}_reviews.json
func (d *DiskCache) WritePRReviews(owner, repo string, number int, reviews []*models.Review) error {
	if err := d.ensureRepoDir(owner, repo); err != nil {
		return err
	}

	data, err := json.MarshalIndent(reviews, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal reviews: %w", err)
	}

	repoPath := d.getRepoPath(owner, repo)
	reviewsPath := filepath.Join(repoPath, "pulls", fmt.Sprintf("%d_reviews.json", number))
	if err := os.WriteFile(reviewsPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write reviews file: %w", err)
	}

	return nil
}

// WritePRComments stores PR comments separately
// Path: .data/{host}/repos/{owner}/{repo}/pulls/{number}_comments.json
func (d *DiskCache) WritePRComments(owner, repo string, number int, comments []*models.Comment) error {
	if err := d.ensureRepoDir(owner, repo); err != nil {
		return err
	}

	data, err := json.MarshalIndent(comments, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal comments: %w", err)
	}

	repoPath := d.getRepoPath(owner, repo)
	commentsPath := filepath.Join(repoPath, "pulls", fmt.Sprintf("%d_comments.json", number))
	if err := os.WriteFile(commentsPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write comments file: %w", err)
	}

	return nil
}

// WritePRChecks stores PR CI/check data separately
// Path: .data/{host}/repos/{owner}/{repo}/pulls/{number}_checks.json
func (d *DiskCache) WritePRChecks(owner, repo string, number int, checks *models.CheckRuns) error {
	if err := d.ensureRepoDir(owner, repo); err != nil {
		return err
	}

	data, err := json.MarshalIndent(checks, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal checks: %w", err)
	}

	repoPath := d.getRepoPath(owner, repo)
	checksPath := filepath.Join(repoPath, "pulls", fmt.Sprintf("%d_checks.json", number))
	if err := os.WriteFile(checksPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write checks file: %w", err)
	}

	return nil
}

// WritePRFiles stores PR file changes separately (optional, for large PRs)
// Path: .data/{host}/repos/{owner}/{repo}/pulls/{number}_files.json
func (d *DiskCache) WritePRFiles(owner, repo string, number int, files []*models.FileChange) error {
	if err := d.ensureRepoDir(owner, repo); err != nil {
		return err
	}

	data, err := json.MarshalIndent(files, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal files: %w", err)
	}

	repoPath := d.getRepoPath(owner, repo)
	filesPath := filepath.Join(repoPath, "pulls", fmt.Sprintf("%d_files.json", number))
	if err := os.WriteFile(filesPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write files file: %w", err)
	}

	return nil
}

// GetPR retrieves a PR from disk
func (d *DiskCache) GetPR(owner, repo string, number int) (*CachedPR, error) {
	repoPath := d.getRepoPath(owner, repo)
	prPath := filepath.Join(repoPath, "pulls", fmt.Sprintf("%d.json", number))

	data, err := os.ReadFile(prPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("PR not found in cache")
		}
		return nil, fmt.Errorf("failed to read PR file: %w", err)
	}

	var cached CachedPR
	if err := json.Unmarshal(data, &cached); err != nil {
		return nil, fmt.Errorf("failed to unmarshal PR: %w", err)
	}

	return &cached, nil
}

// GetIssue retrieves an issue from disk
func (d *DiskCache) GetIssue(owner, repo string, number int) (*CachedIssue, error) {
	repoPath := d.getRepoPath(owner, repo)
	issuePath := filepath.Join(repoPath, "issues", fmt.Sprintf("%d.json", number))

	data, err := os.ReadFile(issuePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("issue not found in cache")
		}
		return nil, fmt.Errorf("failed to read issue file: %w", err)
	}

	var cached CachedIssue
	if err := json.Unmarshal(data, &cached); err != nil {
		return nil, fmt.Errorf("failed to unmarshal issue: %w", err)
	}

	return &cached, nil
}

// GetLastFetched returns when a PR/issue was last fetched (uses file mtime as fallback)
func (d *DiskCache) GetLastFetched(owner, repo string, number int, itemType string) (time.Time, error) {
	repoPath := d.getRepoPath(owner, repo)
	var filePath string

	if itemType == "pull" || itemType == "pr" {
		filePath = filepath.Join(repoPath, "pulls", fmt.Sprintf("%d.json", number))
	} else {
		filePath = filepath.Join(repoPath, "issues", fmt.Sprintf("%d.json", number))
	}

	// Try to read the file and get metadata
	data, err := os.ReadFile(filePath)
	if err != nil {
		return time.Time{}, fmt.Errorf("item not in cache")
	}

	// Try to parse metadata first
	var cached struct {
		CacheMetadata CacheMetadata `json:"_cache_metadata"`
	}
	if err := json.Unmarshal(data, &cached); err == nil && !cached.CacheMetadata.FetchedAt.IsZero() {
		return cached.CacheMetadata.FetchedAt, nil
	}

	// Fall back to file mtime
	info, err := os.Stat(filePath)
	if err != nil {
		return time.Time{}, err
	}

	return info.ModTime(), nil
}

// GetItemUpdatedTime returns the GitHub 'updated_at' timestamp from cached item
func (d *DiskCache) GetItemUpdatedTime(owner, repo string, number int, itemType string) (time.Time, error) {
	if itemType == "pull" || itemType == "pr" {
		cached, err := d.GetPR(owner, repo, number)
		if err != nil {
			return time.Time{}, err
		}
		return cached.GitHubData.UpdatedAt, nil
	} else {
		cached, err := d.GetIssue(owner, repo, number)
		if err != nil {
			return time.Time{}, err
		}
		return cached.GitHubData.UpdatedAt, nil
	}
}

// NeedsUpdate checks if a cached item needs to be re-fetched
func (d *DiskCache) NeedsUpdate(owner, repo string, number int, itemType string, githubUpdatedTime time.Time) (bool, error) {
	lastFetched, err := d.GetLastFetched(owner, repo, number, itemType)
	if err != nil {
		// Item not in cache, needs fetch
		return true, nil
	}

	// Re-fetch if GitHub's updated time is after our last fetch
	return githubUpdatedTime.After(lastFetched), nil
}

// ListPRs returns all cached PR numbers for a repository
func (d *DiskCache) ListPRs(owner, repo string) ([]int, error) {
	repoPath := d.getRepoPath(owner, repo)
	pullsPath := filepath.Join(repoPath, "pulls")

	entries, err := os.ReadDir(pullsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []int{}, nil
		}
		return nil, fmt.Errorf("failed to read pulls directory: %w", err)
	}

	var numbers []int
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		// Skip non-json files and supplementary files (reviews, comments, checks)
		if !strings.HasSuffix(name, ".json") || strings.Contains(name, "_") {
			continue
		}

		// Extract number from filename
		numStr := strings.TrimSuffix(name, ".json")
		num, err := strconv.Atoi(numStr)
		if err != nil {
			continue
		}

		numbers = append(numbers, num)
	}

	return numbers, nil
}

// ListIssues returns all cached issue numbers for a repository
func (d *DiskCache) ListIssues(owner, repo string) ([]int, error) {
	repoPath := d.getRepoPath(owner, repo)
	issuesPath := filepath.Join(repoPath, "issues")

	entries, err := os.ReadDir(issuesPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []int{}, nil
		}
		return nil, fmt.Errorf("failed to read issues directory: %w", err)
	}

	var numbers []int
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		// Skip non-json files and supplementary files
		if !strings.HasSuffix(name, ".json") || strings.Contains(name, "_") {
			continue
		}

		// Extract number from filename
		numStr := strings.TrimSuffix(name, ".json")
		num, err := strconv.Atoi(numStr)
		if err != nil {
			continue
		}

		numbers = append(numbers, num)
	}

	return numbers, nil
}

// ListRepos returns all cached repositories in format "owner/repo"
func (d *DiskCache) ListRepos() ([]string, error) {
	reposPath := filepath.Join(d.baseDir, d.host, "repos")

	// Check if repos directory exists
	if _, err := os.Stat(reposPath); os.IsNotExist(err) {
		return []string{}, nil
	}

	var repos []string

	// Walk through owner directories
	owners, err := os.ReadDir(reposPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read repos directory: %w", err)
	}

	for _, owner := range owners {
		if !owner.IsDir() {
			continue
		}

		ownerPath := filepath.Join(reposPath, owner.Name())
		repoEntries, err := os.ReadDir(ownerPath)
		if err != nil {
			continue
		}

		for _, repoEntry := range repoEntries {
			if !repoEntry.IsDir() {
				continue
			}

			repos = append(repos, fmt.Sprintf("%s/%s", owner.Name(), repoEntry.Name()))
		}
	}

	return repos, nil
}

// GetCacheStats returns cache statistics
func (d *DiskCache) GetCacheStats() (*CacheStats, error) {
	repos, err := d.ListRepos()
	if err != nil {
		return nil, err
	}

	stats := &CacheStats{
		TotalRepos: len(repos),
	}

	for _, repo := range repos {
		parts := strings.Split(repo, "/")
		if len(parts) != 2 {
			continue
		}

		prs, _ := d.ListPRs(parts[0], parts[1])
		stats.TotalPRs += len(prs)

		issues, _ := d.ListIssues(parts[0], parts[1])
		stats.TotalIssues += len(issues)
	}

	// Calculate cache size (walk directory tree)
	rootPath := filepath.Join(d.baseDir, d.host)
	filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			stats.CacheSize += info.Size()
		}
		return nil
	})

	return stats, nil
}

// GetRepoStats returns cache statistics for a specific repository
func (d *DiskCache) GetRepoStats(owner, repo string) (*RepoStats, error) {
	prs, err := d.ListPRs(owner, repo)
	if err != nil {
		return nil, err
	}

	issues, err := d.ListIssues(owner, repo)
	if err != nil {
		return nil, err
	}

	stats := &RepoStats{
		Owner:       owner,
		Repo:        repo,
		TotalPRs:    len(prs),
		TotalIssues: len(issues),
	}

	// Calculate cache size for this repo
	repoPath := d.getRepoPath(owner, repo)
	filepath.Walk(repoPath, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			stats.CacheSize += info.Size()
		}
		return nil
	})

	return stats, nil
}

