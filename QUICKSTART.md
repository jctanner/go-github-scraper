# Quick Start Guide - go-github-scraper

Get started scraping GitHub repositories in 5 minutes!

---

## Prerequisites

### 1. GitHub Personal Access Token

You need a GitHub token to authenticate API requests:

1. Go to [GitHub Settings → Tokens](https://github.com/settings/tokens)
2. Click "Generate new token (classic)"
3. Give it a name (e.g., "github-scraper")
4. Select scope: **`repo`** (Full control of private repositories)
   - Or just **`public_repo`** if you only need public repositories
5. Click "Generate token"
6. **Copy the token** (you won't see it again!)

### 2. Set Environment Variable

```bash
export GITHUB_TOKEN="ghp_your_token_here"
```

Or add to your `~/.bashrc` or `~/.zshrc`:
```bash
echo 'export GITHUB_TOKEN="ghp_your_token_here"' >> ~/.bashrc
source ~/.bashrc
```

---

## Basic Usage

### Scrape a Single PR

Perfect for testing or investigating specific PRs:

```bash
./bin/go-github-scraper scrape pr \
  --owner octocat \
  --repo Hello-World \
  --number 1
```

**Output**:
```
2025/11/13 12:00:00 Scraping PR #1 from octocat/Hello-World
2025/11/13 12:00:00 Request: GET https://api.github.com/repos/octocat/Hello-World/pulls/1
2025/11/13 12:00:01 Request successful (status 200)
2025/11/13 12:00:01 Fetching reviews...
2025/11/13 12:00:02 Fetching comments...
2025/11/13 12:00:03 Fetching commits...
2025/11/13 12:00:04 Successfully cached PR #1 to .data/github.com/repos/octocat/Hello-World/pulls/1.json (took 3.2s)
2025/11/13 12:00:04 ✓ Successfully scraped PR #1
```

**Check the cached data**:
```bash
cat .data/github.com/repos/octocat/Hello-World/pulls/1.json | jq .
```

---

### Scrape Multiple PRs (with Limit)

Good for testing or scraping recent PRs:

```bash
./bin/go-github-scraper scrape pulls \
  --owner octocat \
  --repo Hello-World \
  --limit 10
```

**What happens**:
- Fetches the 10 most recently updated PRs
- Saves each to `.data/github.com/repos/octocat/Hello-World/pulls/`
- Shows progress for each PR
- Displays summary statistics

---

### Scrape All PRs (No Limit)

For complete repository archival:

```bash
./bin/go-github-scraper scrape pulls \
  --owner your-org \
  --repo your-repo
```

**Warning**: This will fetch **ALL** PRs. For large repos (1000+ PRs), this takes time!

**Tip**: Start with `--limit 100` to test first.

---

### Incremental Updates (Smart Caching)

Run the same command again - it will skip already-cached PRs:

```bash
# First run: fetches 10 PRs
./bin/go-github-scraper scrape pulls \
  --owner octocat \
  --repo Hello-World \
  --limit 10

# Second run: skips all 10 (already cached)
./bin/go-github-scraper scrape pulls \
  --owner octocat \
  --repo Hello-World \
  --limit 10
```

**Output on second run**:
```
2025/11/13 12:05:00 Processing PR #1 (1/10)
2025/11/13 12:05:00 PR #1 already cached, skipping
2025/11/13 12:05:00 Processing PR #2 (2/10)
2025/11/13 12:05:00 PR #2 already cached, skipping
...
Cache hits: 10
API calls: 1 (just the list call)
```

**Result**: Saves time and API quota!

---

### Force Full Sync (Ignore Cache)

Re-fetch everything, even if cached:

```bash
./bin/go-github-scraper scrape pulls \
  --owner octocat \
  --repo Hello-World \
  --limit 10 \
  --full
```

Use this when:
- You want fresh data
- PRs might have been updated
- You suspect cache corruption

---

### Include CI/Workflow Data

Fetch GitHub Actions and check runs:

```bash
./bin/go-github-scraper scrape pr \
  --owner octocat \
  --repo Hello-World \
  --number 1 \
  --include-ci
```

**Additional data saved**:
- `.data/.../pulls/1_checks.json` - CI check runs and statuses

---

## Advanced Usage

### Filter by State

```bash
# Only open PRs
./bin/go-github-scraper scrape pulls \
  --owner octocat \
  --repo Hello-World \
  --state open

# Only closed PRs
./bin/go-github-scraper scrape pulls \
  --owner octocat \
  --repo Hello-World \
  --state closed

# All PRs (default)
./bin/go-github-scraper scrape pulls \
  --owner octocat \
  --repo Hello-World \
  --state all
```

---

### Custom Cache Directory

```bash
./bin/go-github-scraper scrape pr \
  --owner octocat \
  --repo Hello-World \
  --number 1 \
  --cache-dir /path/to/my/cache
```

---

### GitHub Enterprise

```bash
./bin/go-github-scraper scrape pr \
  --owner your-org \
  --repo your-repo \
  --number 123 \
  --github-url https://github.enterprise.company.com/api/v3 \
  --github-token your_enterprise_token
```

---

## Understanding the Cache

### Directory Structure

```
.data/
└── github.com/
    └── repos/
        └── owner/
            └── repo/
                ├── pulls/
                │   ├── 1.json          # PR #1 full data
                │   ├── 1_reviews.json  # PR #1 reviews
                │   ├── 1_comments.json # PR #1 comments
                │   ├── 1_checks.json   # PR #1 CI data
                │   └── ...
                ├── issues/
                │   └── ...
                └── workflows/
                    └── ...
```

### Examining Cached Data

```bash
# View PR data (pretty-printed)
cat .data/github.com/repos/octocat/Hello-World/pulls/1.json | jq .

# Extract specific fields
cat .data/github.com/repos/octocat/Hello-World/pulls/1.json | jq '.github_data.title'

# See when it was fetched
cat .data/github.com/repos/octocat/Hello-World/pulls/1.json | jq '._cache_metadata.fetched_at'

# Count how many PRs are cached
ls .data/github.com/repos/octocat/Hello-World/pulls/*.json | wc -l
```

---

## Common Workflows

### Daily Update Script

```bash
#!/bin/bash
# daily-update.sh - Run daily to keep cache fresh

OWNER="your-org"
REPO="your-repo"

echo "Updating PRs for $OWNER/$REPO..."
./bin/go-github-scraper scrape pulls \
  --owner "$OWNER" \
  --repo "$REPO" \
  --state all

echo "Done! Cache is up to date."
```

Make it executable and add to cron:
```bash
chmod +x daily-update.sh
# Run daily at 2 AM
echo "0 2 * * * /path/to/daily-update.sh" | crontab -
```

---

### Archive Multiple Repositories

```bash
#!/bin/bash
# archive-repos.sh - Archive multiple repos

REPOS=(
  "kubernetes/kubernetes"
  "openshift/origin"
  "your-org/repo1"
  "your-org/repo2"
)

for repo in "${REPOS[@]}"; do
  IFS='/' read -r owner name <<< "$repo"
  echo "Archiving $owner/$name..."
  
  ./bin/go-github-scraper scrape pulls \
    --owner "$owner" \
    --repo "$name" \
    --state all
  
  echo "Sleeping 10s to be nice to API..."
  sleep 10
done

echo "All repos archived!"
```

---

## Troubleshooting

### "GitHub token is required"

**Solution**: Set your token:
```bash
export GITHUB_TOKEN="ghp_your_token_here"
```

Or use the flag:
```bash
--github-token ghp_your_token_here
```

---

### Rate Limit Exceeded

**Error**: `API returned status 403: ...`

**Solution**: The scraper auto-waits! Just let it run. It will pause and resume when the rate limit resets.

**Check your rate limit**:
```bash
curl -H "Authorization: token $GITHUB_TOKEN" \
  https://api.github.com/rate_limit
```

---

### Connection Timeout

**Error**: `request failed: ...timeout...`

**Solution**: 
1. Check your internet connection
2. Try again (the scraper has retry logic)
3. For flaky connections, reduce `--workers` (default is 4)

---

### Not Found (404)

**Error**: `not found (404)`

**Possible causes**:
1. Repository doesn't exist
2. Repository is private and your token doesn't have access
3. PR number doesn't exist

**Solution**: Verify the owner/repo/number are correct and your token has `repo` scope.

---

## Tips & Best Practices

### 1. Start Small
```bash
# Always test with --limit first
./bin/go-github-scraper scrape pulls --owner foo --repo bar --limit 5
```

### 2. Monitor Rate Limits
```bash
# Check remaining quota before large scrapes
curl -H "Authorization: token $GITHUB_TOKEN" \
  https://api.github.com/rate_limit | jq .rate
```

### 3. Use Incremental Updates
- Don't use `--full` unless necessary
- Let the cache work for you
- Re-run periodically for updates

### 4. Backup Your Cache
```bash
# Create a backup
tar -czf github-cache-backup-$(date +%Y%m%d).tar.gz .data/

# Restore from backup
tar -xzf github-cache-backup-20251113.tar.gz
```

### 5. Compress Old Data
```bash
# Find old cached PRs (not accessed in 90 days) and compress
find .data/ -name "*.json" -atime +90 -exec gzip {} \;
```

---

## Next Steps

1. **Test with your repositories**: Start with `--limit 10`
2. **Set up daily updates**: Use the cron example above
3. **Explore the cached data**: Use `jq` to analyze JSON
4. **Build on top**: The cache is just JSON files - use any tool you want!

---

## Getting Help

- **README**: See [`README.md`](README.md) for full documentation
- **Design Doc**: See [`GO_GITHUB_SCRAPER_DESIGN_DOC.md`](../GO_GITHUB_SCRAPER_DESIGN_DOC.md)
- **Implementation**: See [`IMPLEMENTATION_SUMMARY.md`](IMPLEMENTATION_SUMMARY.md)

---

**Happy scraping!** 🚀


