## Go Reddit Scraper — Copilot Instructions

This file gives concise, actionable context for AI coding agents working on this repository. Focus on making small, safe edits and surfacing TODOs; reference code when in doubt.

1) Big picture (what runs where)
- Worker: `cmd/worker/main.go` — long-running Go process that scrapes Reddit, calls Ollama, computes embeddings and saves ideas to Postgres. Run locally with `go run cmd/worker/main.go`.
- API: `cmd/api/main.go` — lightweight serverless API placeholder (Phase 2) meant for Vercel; it reads from Postgres and serves ideas to the frontend.
- AI clients: `internal/ai/ollama.go`, `internal/ai/embeddings.go` — Ollama generate calls and embedding helpers. `ollama.go` already implements generation and parsing logic; `embeddings.go` is a TODO.
- Scraper: `internal/scraper/reddit.go` — rate-limited Reddit JSON scraping (ticker = 2s). Uses `internal/models` types.
- DB: `internal/database/db.go` — Postgres connection and schema initialization. Note: schema uses `gen_random_uuid()` so ensure the DB has the appropriate extension (e.g., `pgcrypto`) available.

2) Immediate developer workflows (how to run & verify)
- Start local Postgres: `docker-compose up -d postgres` (see `docker-compose.yml`).
- Ollama (local LLM): `ollama serve` then `ollama pull llama3` and `ollama pull nomic-embed-text` — `internal/ai/ollama.go` calls `/api/generate` and `/api/tags`.
- Run the worker locally: `go run cmd/worker/main.go` (worker is the main integration surface for scraping, LLM calls, embeddings and DB writes).
- API: currently a placeholder; run with `go run cmd/api/main.go` for a simple / health page.

3) Project-specific conventions & patterns
- Uniqueness threshold: embeddings uniqueness uses threshold 0.95 (see `internal/ai/embeddings.go` — `IsUnique`). Treat this as a hard cutoff for acceptance.
- Embedding storage: idea embeddings are serialized and stored in the `embedding_vector` TEXT column (see `internal/database/db.go` and `internal/models/types.go`). The repo currently serializes vectors as text — keep parsing/serialization consistent when implementing the embedding client or migration.
- Numbered logline parsing: `internal/ai/ollama.go` expects Ollama to return numbered lines like `1. ...` or `10. ...`. Keep prompts consistent with that format (the client also contains `parseNumberedLoglines`).
- Rate limiting: `internal/scraper/reddit.go` enforces a 2s delay between HTTP requests with a ticker — do not bypass this when adding scraping logic.

4) Integration points & TODOs to watch
- Ollama endpoints: `POST {OLLAMA_BASE_URL}/api/generate` (implemented) and `POST /api/embeddings` (TODO in `embeddings.go`). Implement embeddings to call `nomic-embed-text` via Ollama.
- DB schema initialization: `DB.InitSchema()` creates `ideas` table with `embedding_vector TEXT` and index on `created_at` — ensure migrations or extension requirements are handled during deployment.
- Health checks: `OllamaClient.HealthCheck()` calls `/api/tags` to validate models are present; use this for pre-run checks.

5) Minimal contract for edits
- Inputs: any change that touches scraping, AI calls, or DB must preserve existing JSON shapes in `internal/models/types.go` and not break the worker run flow.
- Outputs: `ideas` table rows with `logline`, `source_subreddits`, `created_at`, and `embedding_vector` (serialized).
- Error modes: network failures (Reddit/Ollama), parse errors (LLM output), DB connectivity. Prefer explicit errors and early returns — the repo uses `fmt.Errorf` wrapping.

6) Quick implementation examples
- Adding embeddings call (sketch): implement `EmbeddingClient.GenerateEmbedding` to POST to `{OLLAMA_BASE_URL}/api/embeddings` with model `nomic-embed-text`, parse vector into []float64 and return.
- Parsing loglines: rely on `parseNumberedLoglines` in `internal/ai/ollama.go`. If you change prompt formatting, update the parser.

7) Files to inspect for context
- `README.md` and `ProjectBlueprint.md` — architecture, run commands, and env var list.
- `internal/ai/ollama.go`, `internal/ai/embeddings.go` — LLM & embedding logic.
- `internal/scraper/reddit.go` — scraping and rate limiting.
- `internal/database/db.go` — DB connection and schema.
- `internal/models/types.go` — canonical data shapes used across the system.

8) Environment variables (used across code)
- `DATABASE_URL` — Postgres connection string (used by `internal/database`)
- `OLLAMA_BASE_URL` — e.g. `http://localhost:11434` used by `internal/ai`.
- `REDDIT_USER_AGENT`, `SUBREDDITS` — scraping configuration.

9) When to ask the repo owner
- If you need to change the DB schema (e.g., move embedding_vector to `jsonb`) ask before migrating production data.
- If you plan to alter the LLM model names or prompt formats that affect parsing, confirm since `parseNumberedLoglines` is format-sensitive.

If anything here is unclear or you want additional examples (sample embedding JSON, typical Ollama output, or a small unit test for `CosineSimilarity`), tell me which part to expand and I will add it.
