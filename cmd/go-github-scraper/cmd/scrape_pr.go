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
	prNumber int
	force    bool
)

// scrapePRCmd represents the scrape pr command
var scrapePRCmd = &cobra.Command{
	Use:   "pr",
	Short: "Scrape a single pull request by number",
	Long: `Scrape a single pull request from a GitHub repository, including reviews, 
comments, commits, and optionally CI/workflow data.

Examples:
  # Scrape PR #1234
  go-github-scraper scrape pr --owner openshift --repo origin --number 1234

  # Scrape with CI data
  go-github-scraper scrape pr --owner openshift --repo origin --number 1234 --include-ci

  # Force re-fetch even if cached
  go-github-scraper scrape pr --owner openshift --repo origin --number 1234 --force`,
	RunE: runScrapePR,
}

func init() {
	scrapeCmd.AddCommand(scrapePRCmd)

	scrapePRCmd.Flags().StringVarP(&owner, "owner", "o", "", "repository owner (required)")
	scrapePRCmd.Flags().StringVarP(&repo, "repo", "r", "", "repository name (required)")
	scrapePRCmd.Flags().IntVarP(&prNumber, "number", "n", 0, "PR number (required)")
	scrapePRCmd.Flags().BoolVar(&includeCI, "include-ci", false, "include CI/workflow run data")
	scrapePRCmd.Flags().BoolVar(&force, "force", false, "force re-fetch even if cached")

	scrapePRCmd.MarkFlagRequired("owner")
	scrapePRCmd.MarkFlagRequired("repo")
	scrapePRCmd.MarkFlagRequired("number")
}

func runScrapePR(cmd *cobra.Command, args []string) error {
	// Check for GitHub token
	if githubToken == "" {
		return fmt.Errorf("GitHub token is required. Set via --github-token, config file, or GITHUB_TOKEN environment variable")
	}

	log.Printf("Scraping PR #%d from %s/%s", prNumber, owner, repo)
	if includeCI {
		log.Printf("Including CI/workflow data")
	}
	if force {
		log.Printf("Force mode: ignoring cache")
	}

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

	// Create disk cache
	diskCache := cache.NewDiskCache(cacheDir, host)

	// Create scraper
	s := scraper.New(client, diskCache, scraper.Options{
		Workers:   1, // Single item fetch
		FullSync:  force,
		IncludeCI: includeCI,
	})

	// Scrape the PR
	if err := s.ScrapePullRequest(owner, repo, prNumber); err != nil {
		return fmt.Errorf("failed to scrape PR: %w", err)
	}

	log.Printf("✓ Successfully scraped PR #%d", prNumber)
	return nil
}

