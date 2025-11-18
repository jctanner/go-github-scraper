package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	issueNumber int
)

// scrapeIssueCmd represents the scrape issue command
var scrapeIssueCmd = &cobra.Command{
	Use:   "issue",
	Short: "Scrape a single issue by number",
	Long: `Scrape a single issue from a GitHub repository, including comments.

Examples:
  # Scrape issue #5678
  go-github-scraper scrape issue --owner openshift --repo origin --number 5678

  # Force re-fetch even if cached
  go-github-scraper scrape issue --owner openshift --repo origin --number 5678 --force`,
	RunE: runScrapeIssue,
}

func init() {
	scrapeCmd.AddCommand(scrapeIssueCmd)

	scrapeIssueCmd.Flags().StringVarP(&owner, "owner", "o", "", "repository owner (required)")
	scrapeIssueCmd.Flags().StringVarP(&repo, "repo", "r", "", "repository name (required)")
	scrapeIssueCmd.Flags().IntVarP(&issueNumber, "number", "n", 0, "issue number (required)")
	scrapeIssueCmd.Flags().BoolVar(&force, "force", false, "force re-fetch even if cached")

	scrapeIssueCmd.MarkFlagRequired("owner")
	scrapeIssueCmd.MarkFlagRequired("repo")
	scrapeIssueCmd.MarkFlagRequired("number")
}

func runScrapeIssue(cmd *cobra.Command, args []string) error {
	fmt.Printf("Scraping issue #%d from %s/%s\n", issueNumber, owner, repo)
	fmt.Printf("Force: %v\n", force)
	
	// TODO: Implement actual scraping logic
	// 1. Create GitHub client
	// 2. Create disk cache
	// 3. Create scraper
	// 4. Run scraper.ScrapeIssue()
	
	return fmt.Errorf("not yet implemented")
}

