# Go Reddit Scraper

A sophisticated, fully-automated content inspiration pipeline that scrapes Reddit, generates unique narrative ideas using local AI, and presents them through a clean web interface.

## Project Overview

This is a portfolio project demonstrating expertise in modern backend development, AI integration, and full-stack architecture. The system autonomously processes Reddit content daily, uses self-hosted LLMs to generate creative story ideas, and ensures semantic uniqueness through vector embeddings.

## Architecture

### Hybrid Decoupled System
- **Frontend**: Next.js (React) with Tailwind CSS on Vercel
- **API Service**: Golang serverless function on Vercel (data retrieval)
- **Background Worker**: Containerized Golang application on Fly.io (data processing)
- **AI Core**: Self-hosted Ollama with Llama 3 8B and nomic-embed-text
- **Database**: PostgreSQL on Supabase
- **Automation**: Vercel Cron Jobs triggering secure webhook

## Key Features

### RAG & Uniqueness Pipeline
1. **Scrape & Summarize**: Concurrent Reddit scraping with LLM summarization
2. **Generate Candidates**: 30 story loglines from daily briefing
3. **Embed & Compare**: Vector embeddings with cosine similarity
4. **Filter for Uniqueness**: 0.95 similarity threshold to prevent duplicates
5. **Accept & Store**: Top 10 unique ideas persisted to database

## Project Structure

```
.
├── cmd/
│   ├── worker/          # Background worker application
│   └── api/             # Serverless API (Phase 2)
├── internal/
│   ├── scraper/         # Reddit scraping logic
│   ├── ai/              # Ollama client and embeddings
│   ├── database/        # PostgreSQL connection and queries
│   └── models/          # Shared data structures
├── web/                 # Next.js frontend (Phase 4)
├── Dockerfile           # Worker containerization (Phase 3)
└── docker-compose.yml   # Local development environment
```

## Development Phases

### Phase 1: Local Foundation & Core Logic (Current)
- ✅ Initialize Go project structure
- ⏳ Build Reddit scraper and Ollama client
- ⏳ Set up local PostgreSQL with Docker
- ⏳ Implement full RAG & Uniqueness Pipeline

### Phase 2: Decoupling & API Development
- Refactor into worker and API components
- Add secure `/trigger-job` endpoint
- Implement data retrieval endpoints

### Phase 3: Deployment & Automation
- Deploy to Supabase, Fly.io, and Vercel
- Configure automated daily workflow

### Phase 4: Frontend Development
- Build Next.js UI
- Set up CI/CD with GitHub Actions

## Local Development Setup

### Prerequisites
- Go 1.21+
- Docker and Docker Compose
- Ollama installed locally

### Getting Started

1. Clone the repository:
```bash
git clone https://github.com/JC-02/go-reddit-scraper.git
cd go-reddit-scraper
```

2. Set up environment variables:
```bash
cp .env.example .env
# Edit .env with your configuration
```

3. Start local PostgreSQL:
```bash
docker-compose up -d postgres
```

4. Start Ollama and pull required models:
```bash
ollama serve
ollama pull llama3
ollama pull nomic-embed-text
```

5. Run the worker:
```bash
go run cmd/worker/main.go
```

## Environment Variables

```env
# Database
DATABASE_URL=postgresql://user:password@localhost:5432/reddit_scraper

# Ollama
OLLAMA_BASE_URL=http://localhost:11434

# Reddit
REDDIT_USER_AGENT=go-reddit-scraper/1.0

# Target Subreddits (comma-separated)
SUBREDDITS=WritingPrompts,nosleep,shortstories
```

## Technology Stack

- **Backend**: Go 1.21 (net/http, database/sql)
- **Frontend**: Next.js 14, React, Tailwind CSS
- **Database**: PostgreSQL 15
- **AI/ML**: Ollama, Llama 3 8B, nomic-embed-text
- **Infrastructure**: Docker, Fly.io, Vercel, Supabase
- **CI/CD**: GitHub Actions

## Guiding Principles

- **Technical Excellence**: Industry-standard, well-regarded technologies
- **Automation**: Zero daily manual intervention
- **Efficiency**: Optimized for minimal resource consumption
- **Developer-Centric**: Easy maintenance and deployment

## License

This is a private portfolio project.

## Author

JC-02
