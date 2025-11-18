package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile     string
	cacheDir    string
	githubURL   string
	githubToken string
	verbose     bool
	quiet       bool
	logLevel    string
	logFormat   string
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "go-github-scraper",
	Short: "A GitHub PR/issue scraper with local disk caching",
	Long: `go-github-scraper is a lightweight, efficient Go-based GitHub scraper that 
fetches all pull requests, issues, and their complete history (including CI/integration 
data) from specified GitHub repositories with aggressive disk caching to minimize API calls.

Features:
  • Complete PR and issue scraping with history
  • Reviews, comments, commits, and CI/workflow data
  • Efficient disk caching (JSON files organized by github.com/owner/repo)
  • Smart incremental updates (only fetch changed items)
  • Concurrent fetching with worker pools
  • Rate limiting and auto-wait for GitHub's 5,000/hour limit
  • Support for GitHub Enterprise`,
	Version: "0.1.0",
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	// Global flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (searches: ./.go-github-scraper.yaml, ~/.go-github-scraper.yaml, /etc/.go-github-scraper.yaml)")
	rootCmd.PersistentFlags().StringVar(&cacheDir, "cache-dir", ".data", "cache directory")
	rootCmd.PersistentFlags().StringVar(&githubURL, "github-url", "https://api.github.com", "GitHub API base URL (use for GitHub Enterprise)")
	rootCmd.PersistentFlags().StringVar(&githubToken, "github-token", "", "GitHub API token")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "quiet mode (errors only)")
	rootCmd.PersistentFlags().StringVar(&logLevel, "log-level", "info", "log level (debug, info, warn, error)")
	rootCmd.PersistentFlags().StringVar(&logFormat, "log-format", "text", "log format (text, json)")

	// Bind flags to viper
	viper.BindPFlag("cache_dir", rootCmd.PersistentFlags().Lookup("cache-dir"))
	viper.BindPFlag("github_url", rootCmd.PersistentFlags().Lookup("github-url"))
	viper.BindPFlag("github_token", rootCmd.PersistentFlags().Lookup("github-token"))
	viper.BindPFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
	viper.BindPFlag("quiet", rootCmd.PersistentFlags().Lookup("quiet"))
	viper.BindPFlag("log_level", rootCmd.PersistentFlags().Lookup("log-level"))
	viper.BindPFlag("log_format", rootCmd.PersistentFlags().Lookup("log-format"))
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory.
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		// Search config in multiple locations (in order):
		// 1. Current directory
		// 2. Home directory
		// 3. /etc directory
		viper.AddConfigPath(".")    // Current directory
		viper.AddConfigPath(home)   // Home directory (~/.go-github-scraper.yaml)
		viper.AddConfigPath("/etc") // System-wide config
		viper.SetConfigType("yaml")
		viper.SetConfigName(".go-github-scraper")
	}

	// Read in environment variables that match
	viper.SetEnvPrefix("GITHUB")
	viper.AutomaticEnv()

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err == nil {
		if verbose {
			fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
		}
	}

	// Handle token priority: flag > config file > environment variable
	// If not set via flag, check config file (both flat and nested formats)
	if githubToken == "" {
		// Try flat format first
		if token := viper.GetString("github_token"); token != "" {
			githubToken = token
		} else if token := viper.GetString("github.token"); token != "" {
			// Try nested format
			githubToken = token
			viper.Set("github_token", token) // Set flat format for consistency
		} else if token := os.Getenv("GITHUB_TOKEN"); token != "" {
			// Finally, try environment variable
			githubToken = token
			viper.Set("github_token", token)
		}
	}
}

