package cmd

import (
	"fmt"
	"log"
	"net/url"

	"github.com/jctanner/go-github-scraper/pkg/cache"
	"github.com/jctanner/go-github-scraper/pkg/github"
	"github.com/jctanner/go-github-scraper/pkg/scraper"
	"github.com/spf13/cobra"
)

var (
	owner     string
	repo      string
	state     string
	full      bool
	workers   int
	limit     int
	perPage   int
	includeCI bool
)

// scrapePullsCmd represents the scrape pulls command
var scrapePullsCmd = &cobra.Command{
	Use:   "pulls",
	Short: "Scrape pull requests from a repository",
	Long: `Scrape all pull requests from a GitHub repository, including reviews, 
comments, commits, and optionally CI/workflow data.

Examples:
  # Scrape all PRs (incremental update)
  go-github-scraper scrape pulls --owner openshift --repo origin

  # Scrape first 50 PRs (for testing)
  go-github-scraper scrape pulls --owner openshift --repo origin --limit 50

  # Scrape with CI data
  go-github-scraper scrape pulls --owner openshift --repo origin --include-ci

  # Full sync (ignore cache)
  go-github-scraper scrape pulls --owner openshift --repo origin --full`,
	RunE: runScrapePulls,
}

func init() {
	scrapeCmd.AddCommand(scrapePullsCmd)

	scrapePullsCmd.Flags().StringVarP(&owner, "owner", "o", "", "repository owner (required)")
	scrapePullsCmd.Flags().StringVarP(&repo, "repo", "r", "", "repository name (required)")
	scrapePullsCmd.Flags().StringVarP(&state, "state", "s", "all", "PR state: open, closed, all")
	scrapePullsCmd.Flags().BoolVarP(&full, "full", "f", false, "full sync (ignore cache, fetch everything)")
	scrapePullsCmd.Flags().IntVarP(&workers, "workers", "w", 4, "number of concurrent workers")
	scrapePullsCmd.Flags().IntVarP(&limit, "limit", "l", 0, "limit number of PRs to fetch (0 = no limit)")
	scrapePullsCmd.Flags().IntVar(&perPage, "per-page", 100, "items per API page (max 100)")
	scrapePullsCmd.Flags().BoolVar(&includeCI, "include-ci", false, "include CI/workflow run data")

	scrapePullsCmd.MarkFlagRequired("owner")
	scrapePullsCmd.MarkFlagRequired("repo")
}

func runScrapePulls(cmd *cobra.Command, args []string) error {
	// Check for GitHub token
	if githubToken == "" {
		return fmt.Errorf("GitHub token is required. Set via --github-token, config file, or GITHUB_TOKEN environment variable")
	}

	log.Printf("Scraping PRs from %s/%s", owner, repo)
	log.Printf("State: %s, Limit: %d, Workers: %d, Include CI: %v", state, limit, workers, includeCI)

	// Extract host from GitHub URL for cache organization
	parsed, err := url.Parse(githubURL)
	if err != nil {
		return fmt.Errorf("invalid GitHub URL: %w", err)
	}
	host := parsed.Host
	if host == "" {
		host = "github.com"
	}

	// Create GitHub client
	var client *github.Client
	if githubURL == "https://api.github.com" {
		client = github.New(githubToken)
	} else {
		client = github.NewWithBaseURL(githubURL, githubToken)
	}

	// Set per-page if specified
	if perPage > 0 {
		client.SetPerPage(perPage)
	}

	// Create disk cache
	diskCache := cache.NewDiskCache(cacheDir, host)

	// Create scraper
	s := scraper.New(client, diskCache, scraper.Options{
		Workers:   workers,
		FullSync:  full,
		IncludeCI: includeCI,
	})

	// Scrape options
	opts := &scraper.ScrapeOptions{
		State:     state,
		Limit:     limit,
		IncludeCI: includeCI,
		FullSync:  full,
	}

	// Scrape PRs
	result, err := s.ScrapePullRequests(owner, repo, opts)
	if err != nil {
		return fmt.Errorf("failed to scrape PRs: %w", err)
	}

	// Print summary
	log.Printf("\n=== Scrape Complete ===")
	log.Printf("Items processed: %d", result.ItemsProcessed)
	log.Printf("API calls: %d", result.APICalls)
	log.Printf("Cache hits: %d", result.CacheHits)
	log.Printf("Errors: %d", result.Errors)
	log.Printf("Duration: %v", result.Duration)

	if result.Errors > 0 {
		return fmt.Errorf("completed with %d errors", result.Errors)
	}

	return nil
}

