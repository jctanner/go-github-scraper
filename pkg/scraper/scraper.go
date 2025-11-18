package scraper

import (
	"fmt"
	"log"
	"time"

	"github.com/jctanner/go-github-scraper/pkg/cache"
	"github.com/jctanner/go-github-scraper/pkg/github"
)

// Scraper orchestrates the scraping process
type Scraper struct {
	client    *github.Client
	cache     *cache.DiskCache
	workers   int
	fullSync  bool
	includeCI bool // Whether to fetch CI/check data
}

// Options configures the scraper
type Options struct {
	Workers   int
	FullSync  bool
	IncludeCI bool
}

// New creates a new scraper
func New(client *github.Client, cache *cache.DiskCache, opts Options) *Scraper {
	return &Scraper{
		client:    client,
		cache:     cache,
		workers:   opts.Workers,
		fullSync:  opts.FullSync,
		includeCI: opts.IncludeCI,
	}
}

// ScrapeOptions provides options for individual scrape operations
type ScrapeOptions struct {
	State     string // "open", "closed", "all"
	Limit     int    // Maximum number of items to fetch (0 = no limit)
	IncludeCI bool   // Whether to fetch CI/check data
	FullSync  bool   // Force full sync, ignore cache
}

// ScrapeResult contains the results of a scrape operation
type ScrapeResult struct {
	ItemsProcessed int
	APICalls       int
	CacheHits      int
	Errors         int
	Duration       time.Duration
}

// ScrapeRepository fetches all PRs and issues from a repository
func (s *Scraper) ScrapeRepository(owner, repo string, opts *ScrapeOptions) (*ScrapeResult, error) {
	start := time.Now()

	// Initialize cache
	if err := s.cache.Initialize(); err != nil {
		return nil, fmt.Errorf("failed to initialize cache: %w", err)
	}

	// Scrape PRs
	prResult, err := s.ScrapePullRequests(owner, repo, opts)
	if err != nil {
		return nil, err
	}

	// Scrape Issues
	issueResult, err := s.ScrapeIssues(owner, repo, opts)
	if err != nil {
		return nil, err
	}

	// Combine results
	result := &ScrapeResult{
		ItemsProcessed: prResult.ItemsProcessed + issueResult.ItemsProcessed,
		APICalls:       prResult.APICalls + issueResult.APICalls,
		CacheHits:      prResult.CacheHits + issueResult.CacheHits,
		Errors:         prResult.Errors + issueResult.Errors,
		Duration:       time.Since(start),
	}

	return result, nil
}

// ScrapePullRequests fetches all PRs from a repository
func (s *Scraper) ScrapePullRequests(owner, repo string, opts *ScrapeOptions) (*ScrapeResult, error) {
	start := time.Now()
	result := &ScrapeResult{}

	// Initialize cache
	if err := s.cache.Initialize(); err != nil {
		return nil, fmt.Errorf("failed to initialize cache: %w", err)
	}

	log.Printf("Fetching PR list for %s/%s (state: %s)", owner, repo, opts.State)

	// Get all PR numbers from GitHub
	prNumbers, err := s.client.GetAllPRsInRepo(owner, repo, opts.State, opts.Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get PR list: %w", err)
	}

	result.APICalls++ // Counting the list API call
	log.Printf("Found %d PRs", len(prNumbers))

	// Fetch each PR
	for i, number := range prNumbers {
		log.Printf("Processing PR #%d (%d/%d)", number, i+1, len(prNumbers))

		// Check if we need to fetch this PR
		needsFetch := opts.FullSync || s.fullSync

		if !needsFetch {
			// Check cache
			_, err := s.cache.GetPR(owner, repo, number)
			if err != nil {
				// Not in cache, needs fetch
				needsFetch = true
			} else {
				result.CacheHits++
				log.Printf("PR #%d already cached, skipping", number)
			}
		}

		if needsFetch {
			// Fetch PR with history
			pr, duration, err := s.client.GetPullRequestWithHistory(owner, repo, number)
			if err != nil {
				log.Printf("Error fetching PR #%d: %v", number, err)
				result.Errors++
				continue
			}

			result.APICalls++ // Main PR fetch
			// Note: GetPullRequestWithHistory makes additional API calls for reviews/comments/commits
			// We're not counting those separately for simplicity

			// Save to cache
			path, err := s.cache.WritePR(owner, repo, pr, duration)
			if err != nil {
				log.Printf("Error caching PR #%d: %v", number, err)
				result.Errors++
				continue
			}

			log.Printf("Cached PR #%d to %s (took %v)", number, path, duration)

			// Fetch CI data if requested
			if opts.IncludeCI || s.includeCI {
				if pr.Head != nil && pr.Head.SHA != "" {
					checks, err := s.client.GetPullRequestChecks(owner, repo, pr.Head.SHA)
					if err != nil {
						log.Printf("Warning: failed to fetch checks for PR #%d: %v", number, err)
					} else {
						result.APICalls++
						if err := s.cache.WritePRChecks(owner, repo, number, checks.CheckRuns); err != nil {
							log.Printf("Warning: failed to cache checks for PR #%d: %v", number, err)
						}
					}
				}
			}
		}

		result.ItemsProcessed++

		// Small delay to be polite to the API
		time.Sleep(100 * time.Millisecond)
	}

	result.Duration = time.Since(start)
	return result, nil
}

// ScrapeIssues fetches all issues from a repository
func (s *Scraper) ScrapeIssues(owner, repo string, opts *ScrapeOptions) (*ScrapeResult, error) {
	start := time.Now()
	result := &ScrapeResult{}

	// Initialize cache
	if err := s.cache.Initialize(); err != nil {
		return nil, fmt.Errorf("failed to initialize cache: %w", err)
	}

	log.Printf("Fetching issue list for %s/%s (state: %s)", owner, repo, opts.State)

	// Get all issue numbers from GitHub
	issueNumbers, err := s.client.GetAllIssuesInRepo(owner, repo, opts.State, opts.Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get issue list: %w", err)
	}

	result.APICalls++ // Counting the list API call
	log.Printf("Found %d issues", len(issueNumbers))

	// Fetch each issue
	for i, number := range issueNumbers {
		log.Printf("Processing issue #%d (%d/%d)", number, i+1, len(issueNumbers))

		// Check if we need to fetch this issue
		needsFetch := opts.FullSync || s.fullSync

		if !needsFetch {
			// Check cache
			_, err := s.cache.GetIssue(owner, repo, number)
			if err != nil {
				// Not in cache, needs fetch
				needsFetch = true
			} else {
				result.CacheHits++
				log.Printf("Issue #%d already cached, skipping", number)
			}
		}

		if needsFetch {
			// Fetch issue
			issue, err := s.client.GetIssue(owner, repo, number)
			if err != nil {
				log.Printf("Error fetching issue #%d: %v", number, err)
				result.Errors++
				continue
			}

			result.APICalls++

			// Save to cache
			path, err := s.cache.WriteIssue(owner, repo, issue)
			if err != nil {
				log.Printf("Error caching issue #%d: %v", number, err)
				result.Errors++
				continue
			}

			log.Printf("Cached issue #%d to %s", number, path)
		}

		result.ItemsProcessed++

		// Small delay to be polite to the API
		time.Sleep(100 * time.Millisecond)
	}

	result.Duration = time.Since(start)
	return result, nil
}

// ScrapePullRequest fetches a single PR with all related data
func (s *Scraper) ScrapePullRequest(owner, repo string, number int) error {
	// Initialize cache
	if err := s.cache.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize cache: %w", err)
	}

	log.Printf("Fetching PR #%d from %s/%s", number, owner, repo)

	// Fetch PR with history
	pr, duration, err := s.client.GetPullRequestWithHistory(owner, repo, number)
	if err != nil {
		return fmt.Errorf("failed to fetch PR: %w", err)
	}

	// Save to cache
	path, err := s.cache.WritePR(owner, repo, pr, duration)
	if err != nil {
		return fmt.Errorf("failed to cache PR: %w", err)
	}

	log.Printf("Successfully cached PR #%d to %s (took %v)", number, path, duration)

	// Fetch CI data if requested
	if s.includeCI && pr.Head != nil && pr.Head.SHA != "" {
		log.Printf("Fetching CI data for PR #%d", number)
		checks, err := s.client.GetPullRequestChecks(owner, repo, pr.Head.SHA)
		if err != nil {
			log.Printf("Warning: failed to fetch checks: %v", err)
		} else {
			if err := s.cache.WritePRChecks(owner, repo, number, checks.CheckRuns); err != nil {
				log.Printf("Warning: failed to cache checks: %v", err)
			} else {
				log.Printf("Cached CI data for PR #%d", number)
			}
		}
	}

	return nil
}

// ScrapeIssue fetches a single issue with all related data
func (s *Scraper) ScrapeIssue(owner, repo string, number int) error {
	// Initialize cache
	if err := s.cache.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize cache: %w", err)
	}

	log.Printf("Fetching issue #%d from %s/%s", number, owner, repo)

	// Fetch issue
	issue, err := s.client.GetIssue(owner, repo, number)
	if err != nil {
		return fmt.Errorf("failed to fetch issue: %w", err)
	}

	// Save to cache
	path, err := s.cache.WriteIssue(owner, repo, issue)
	if err != nil {
		return fmt.Errorf("failed to cache issue: %w", err)
	}

	log.Printf("Successfully cached issue #%d to %s", number, path)

	return nil
}

// GetUpdateCandidates determines which items need re-fetching
func (s *Scraper) GetUpdateCandidates(owner, repo string, itemType string) ([]int, error) {
	// This is a placeholder for future incremental update logic
	// For now, we rely on the cache check in ScrapePullRequests/ScrapeIssues
	return nil, fmt.Errorf("not yet implemented")
}

