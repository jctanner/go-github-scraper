package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// scrapeIssuesCmd represents the scrape issues command
var scrapeIssuesCmd = &cobra.Command{
	Use:   "issues",
	Short: "Scrape issues from a repository",
	Long: `Scrape all issues from a GitHub repository, including comments.

Examples:
  # Scrape all issues (incremental update)
  go-github-scraper scrape issues --owner openshift --repo origin

  # Scrape first 50 issues (for testing)
  go-github-scraper scrape issues --owner openshift --repo origin --limit 50

  # Scrape only open issues
  go-github-scraper scrape issues --owner openshift --repo origin --state open

  # Full sync (ignore cache)
  go-github-scraper scrape issues --owner openshift --repo origin --full`,
	RunE: runScrapeIssues,
}

func init() {
	scrapeCmd.AddCommand(scrapeIssuesCmd)

	scrapeIssuesCmd.Flags().StringVarP(&owner, "owner", "o", "", "repository owner (required)")
	scrapeIssuesCmd.Flags().StringVarP(&repo, "repo", "r", "", "repository name (required)")
	scrapeIssuesCmd.Flags().StringVarP(&state, "state", "s", "all", "issue state: open, closed, all")
	scrapeIssuesCmd.Flags().BoolVarP(&full, "full", "f", false, "full sync (ignore cache, fetch everything)")
	scrapeIssuesCmd.Flags().IntVarP(&workers, "workers", "w", 4, "number of concurrent workers")
	scrapeIssuesCmd.Flags().IntVarP(&limit, "limit", "l", 0, "limit number of issues to fetch (0 = no limit)")
	scrapeIssuesCmd.Flags().IntVar(&perPage, "per-page", 100, "items per API page (max 100)")

	scrapeIssuesCmd.MarkFlagRequired("owner")
	scrapeIssuesCmd.MarkFlagRequired("repo")
}

func runScrapeIssues(cmd *cobra.Command, args []string) error {
	fmt.Printf("Scraping issues from %s/%s\n", owner, repo)
	fmt.Printf("State: %s, Limit: %d, Workers: %d\n", state, limit, workers)
	
	// TODO: Implement actual scraping logic
	// 1. Create GitHub client
	// 2. Create disk cache
	// 3. Create scraper
	// 4. Run scraper.ScrapeIssues()
	
	return fmt.Errorf("not yet implemented")
}

