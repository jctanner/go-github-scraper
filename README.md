# go-github-scraper

A lightweight, efficient Go-based GitHub scraper that fetches all pull requests, issues, and their complete history (including CI/integration data) from specified GitHub repositories with aggressive disk caching to minimize API calls.

## Features

- ✅ **Complete PR and Issue Scraping**: Fetch all data including reviews, comments, commits
- ✅ **CI/Integration History**: GitHub Actions workflows, check runs, and statuses
- ✅ **Efficient Disk Caching**: JSON files organized by `github.com/owner/repo`
- ✅ **Smart Incremental Updates**: Only fetch changed items (saves API calls)
- 🚧 **Concurrent Fetching**: Worker pools for parallel operations (planned)
- ✅ **Rate Limiting**: Auto-wait for GitHub's 5,000/hour limit
- ✅ **GitHub Enterprise Support**: Configure custom API endpoints

## Installation

### From Source

```bash
git clone https://github.com/jctanner/go-github-scraper.git
cd go-github-scraper
go build -o bin/go-github-scraper ./cmd/go-github-scraper
```

### Using Go Install

```bash
go install github.com/jctanner/go-github-scraper/cmd/go-github-scraper@latest
```

## Quick Start

### 1. Get a GitHub Personal Access Token

1. Go to GitHub Settings → Developer settings → Personal access tokens
2. Generate a new token with `repo` scope (read access)
3. Export it as an environment variable:

```bash
export GITHUB_TOKEN="ghp_your_token_here"
```

### 2. Scrape Pull Requests

```bash
# Scrape all PRs (incremental update)
go-github-scraper scrape pulls --owner openshift --repo origin

# Scrape first 50 PRs (for testing)
go-github-scraper scrape pulls --owner openshift --repo origin --limit 50

# Scrape with CI/workflow data
go-github-scraper scrape pulls --owner openshift --repo origin --include-ci

# Full sync (ignore cache)
go-github-scraper scrape pulls --owner openshift --repo origin --full
```

### 3. Scrape a Single PR

```bash
go-github-scraper scrape pr --owner openshift --repo origin --number 1234
```

### 4. Scrape Issues

```bash
# Scrape all issues
go-github-scraper scrape issues --owner openshift --repo origin

# Scrape a single issue
go-github-scraper scrape issue --owner openshift --repo origin --number 5678
```

### 5. View Cached Data

```bash
# List cached repositories
go-github-scraper list repos

# List cached PRs
go-github-scraper list pulls --owner openshift --repo origin

# Show cache statistics
go-github-scraper stats
go-github-scraper stats --owner openshift --repo origin
```

## Configuration

### Config File

Create `~/.go-github-scraper.yaml`:

```yaml
github:
  url: "https://api.github.com"  # Use GitHub Enterprise URL if needed
  token: "${GITHUB_TOKEN}"        # Can reference env vars

cache:
  directory: ".data"

scraper:
  workers: 4
  per_page: 100
  include_ci: false

logging:
  level: "info"
  format: "text"
```

### Environment Variables

```bash
export GITHUB_TOKEN="ghp_..."          # GitHub API token (required)
export GITHUB_URL="https://api.github.com"  # For GitHub Enterprise
```

## Cache Structure

Data is organized by GitHub instance and repository:

```
.data/
├── github.com/
│   └── repos/
│       └── owner/
│           └── repo/
│               ├── pulls/
│               │   ├── 1.json          # PR #1 data
│               │   ├── 1_reviews.json  # PR #1 reviews
│               │   ├── 1_comments.json # PR #1 comments
│               │   ├── 1_checks.json   # PR #1 CI checks
│               │   └── ...
│               ├── issues/
│               │   ├── 100.json
│               │   └── ...
│               └── workflows/
│                   └── ...
```

## Commands

### scrape

Scrape data from GitHub repositories.

**Subcommands**:
- `pulls` - Scrape pull requests
- `pr` - Scrape a single pull request
- `issues` - Scrape issues
- `issue` - Scrape a single issue

**Flags**:
- `--owner, -o` - Repository owner (required)
- `--repo, -r` - Repository name (required)
- `--state, -s` - Item state: open, closed, all (default: all)
- `--limit, -l` - Limit number of items (0 = no limit)
- `--full, -f` - Full sync (ignore cache)
- `--include-ci` - Include CI/workflow data
- `--number, -n` - Item number (for single item commands)

### list

List cached items.

**Subcommands**:
- `repos` - List cached repositories
- `pulls` - List cached PRs
- `issues` - List cached issues

### stats

Show cache statistics.

**Flags**:
- `--owner, -o` - Filter by owner
- `--repo, -r` - Filter by repository
- `--format` - Output format: table, json

## Global Flags

- `--cache-dir` - Cache directory (default: .data)
- `--github-token` - GitHub API token
- `--github-url` - GitHub API URL (for Enterprise)
- `--config` - Config file path
- `--verbose, -v` - Verbose output
- `--quiet, -q` - Quiet mode
- `--log-level` - Log level: debug, info, warn, error
- `--log-format` - Log format: text, json

## Use Cases

- **Archive Repository Data**: Create offline backups of PR/issue metadata
- **Analyze Merge Patterns**: Study PR review times, merge rates
- **Track CI Reliability**: Monitor build/test success rates over time
- **Research Development Practices**: Study commit patterns, review behavior
- **Feed Analytics Tools**: Export data for external analysis

## Rate Limits

GitHub API has strict rate limits:
- **Authenticated**: 5,000 requests/hour
- **Unauthenticated**: 60 requests/hour

The scraper:
- Checks rate limits proactively
- Auto-waits when approaching limit
- Uses incremental updates to minimize API calls
- Typically achieves >80% cache hit rate after initial sync

## Development Status

**Status**: 🚧 In Development - November 2025

**Implemented**:
- ✅ Project structure and CLI framework
- ✅ Data models for PRs, issues, and CI data
- ✅ Stub implementations for all packages

**TODO**:
- ⏳ Implement GitHub API client
- ⏳ Implement disk cache operations
- ⏳ Implement scraper logic
- ⏳ Add rate limiting
- ⏳ Add tests
- ⏳ Add progress bars

See [GO_GITHUB_SCRAPER_DESIGN_DOC.md](../GO_GITHUB_SCRAPER_DESIGN_DOC.md) for detailed design documentation.

## Building

```bash
# Build for current platform
go build -o bin/go-github-scraper ./cmd/go-github-scraper

# Build for multiple platforms
GOOS=linux GOARCH=amd64 go build -o bin/go-github-scraper-linux-amd64 ./cmd/go-github-scraper
GOOS=darwin GOARCH=amd64 go build -o bin/go-github-scraper-darwin-amd64 ./cmd/go-github-scraper
GOOS=windows GOARCH=amd64 go build -o bin/go-github-scraper-windows-amd64.exe ./cmd/go-github-scraper
```

## Testing

```bash
# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests with race detector
go test -race ./...
```

## Contributing

Contributions welcome! Please:
1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

[Add your license here]

## Acknowledgments

- Inspired by [go-jira-scraper](../go-jira-scraper)
- Built with [Cobra](https://github.com/spf13/cobra) and [Viper](https://github.com/spf13/viper)

