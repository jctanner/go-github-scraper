package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// statsCmd represents the stats command
var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show cache statistics",
	Long: `Display statistics about the local cache, including total items, 
storage size, and per-repository breakdowns.

Examples:
  # Show global cache statistics
  go-github-scraper stats

  # Show stats for a specific repository
  go-github-scraper stats --owner openshift --repo origin`,
	RunE: runStats,
}

func init() {
	rootCmd.AddCommand(statsCmd)

	statsCmd.Flags().StringVarP(&owner, "owner", "o", "", "repository owner (optional)")
	statsCmd.Flags().StringVarP(&repo, "repo", "r", "", "repository name (optional)")
	statsCmd.Flags().StringVar(&format, "format", "table", "output format: table, json")
}

func runStats(cmd *cobra.Command, args []string) error {
	if owner != "" && repo != "" {
		fmt.Printf("Cache statistics for %s/%s\n", owner, repo)
	} else {
		fmt.Println("Global cache statistics")
	}
	
	// TODO: Implement actual stats logic
	// 1. Create disk cache
	// 2. Call cache.GetCacheStats() or cache.GetRepoStats()
	// 3. Format and display results
	
	return fmt.Errorf("not yet implemented")
}

