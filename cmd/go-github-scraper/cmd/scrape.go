package cmd

import (
	"github.com/spf13/cobra"
)

// scrapeCmd represents the scrape command
var scrapeCmd = &cobra.Command{
	Use:   "scrape",
	Short: "Scrape data from GitHub",
	Long: `Scrape pull requests, issues, and related data from GitHub repositories.
Supports full and incremental syncs, with optional CI/workflow data collection.`,
}

func init() {
	rootCmd.AddCommand(scrapeCmd)
}

