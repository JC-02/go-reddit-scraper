# Testing Documentation

## Test Coverage Summary

### Unit Tests

#### 1. Embedding Client Tests (`internal/ai/embeddings_test.go`)
**Status:** ✅ All passing

Tests cover:
- **CosineSimilarity function**:
  - Identical vectors (similarity = 1.0)
  - Orthogonal vectors (similarity = 0.0)
  - Opposite vectors (similarity = -1.0)
  - Similar vectors (similarity ≈ 0.9989)
  - Error handling for different-length vectors
  - Error handling for zero vectors

- **IsUnique function**:
  - Empty existing embeddings list
  - Unique candidates against existing embeddings
  - Duplicate detection (identical vectors)
  - Nearly duplicate detection (> 0.95 similarity)
  - Multiple existing embeddings with one duplicate

- **Performance benchmarks**:
  - CosineSimilarity with 768-dimensional vectors
  - IsUnique against 100 existing embeddings

#### 2. Configuration Tests (`internal/config/config_test.go`)
**Status:** ✅ All passing

Tests cover:
- **Valid configuration loading**:
  - All environment variables properly parsed
  - Subreddits parsed from comma-separated list
  - Integer and float values correctly converted

- **Error handling**:
  - Missing required DATABASE_URL
  - Invalid integer values (POSTS_PER_SUBREDDIT)
  - Invalid float values (UNIQUENESS_THRESHOLD)

- **Default values**:
  - Defaults applied when variables not set
  - Empty SUBREDDITS uses default list
  - All optional settings have sensible defaults

- **getEnv helper function**:
  - Returns environment variable when set
  - Returns default when variable missing

#### 3. Database Tests (`internal/database/db_test.go`)
**Status:** ✅ All passing (integration tests skipped without DATABASE_URL)

Tests cover:
- **Connection error handling**:
  - Invalid connection strings
  - Unreachable database hosts

- **Integration tests** (requires DATABASE_URL):
  - Schema initialization (idempotent)
  - Health check
  - Saving and retrieving ideas
  - Getting recent embeddings
  - Counting ideas by date

### Running the Tests

#### Run all unit tests:
```bash
go test ./... -v
```

#### Run tests excluding integration tests:
```bash
go test ./... -v -short
```

#### Run integration tests (requires PostgreSQL):
```bash
# Start PostgreSQL with Docker Compose
docker-compose up -d postgres

# Set DATABASE_URL
export DATABASE_URL="postgresql://reddit_user:reddit_pass@localhost:5432/reddit_scraper?sslmode=disable"

# Run all tests including integration
go test ./... -v
```

#### Run benchmarks:
```bash
go test -bench=. -benchmem ./internal/ai/
```

### Test Results

Last run: 2025-11-11

```
✓ internal/ai (0.513s)
  - TestCosineSimilarity: 6/6 subtests passed
  - TestIsUnique: 5/5 subtests passed

✓ internal/config (0.394s)
  - TestLoad: 6/6 subtests passed
  - TestGetEnv: 2/2 subtests passed

✓ internal/database (7.955s)
  - TestNewDBErrors: 2/2 subtests passed
  - TestDatabaseIntegration: Skipped (no DATABASE_URL)
```

**Total:** 21 tests passed, 1 skipped

### Coverage Gaps

The following components still need test coverage:
- [ ] Reddit scraper (`internal/scraper/reddit.go`)
- [ ] Ollama client (`internal/ai/ollama.go`)
- [ ] Worker pipeline (`cmd/worker/main.go`)

These will require:
- Mock HTTP servers for Reddit API testing
- Mock Ollama endpoints for AI client testing
- End-to-end integration tests for the full pipeline

### Continuous Integration

Following Directive D7 (Test-First Protocol), tests must:
1. Run automatically on every commit via GitHub Actions
2. Pass before any PR can be merged
3. Include both unit and integration tests
4. Maintain > 80% code coverage for core logic

## Test Philosophy

Per the ai-manifest.xml (Directive D7):
- **Test-First Protocol**: New functionality must have corresponding tests
- **Regression Testing**: Bug fixes must include tests that fail before the fix
- **Quality Gate**: CI/CD pipeline is the final arbiter of quality
- **No Broken Builds**: Failed builds are treated as critical failures
