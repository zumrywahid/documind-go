# DocuMind API — Go Backend

Smart document platform backend: upload, organize, search, and chat with your documents using AI.

## Tech Stack

- **Go** with Chi router
- **PostgreSQL** with pgvector for semantic search
- **MinIO** (S3-compatible) for document storage
- **Claude API** (Anthropic) for summarization and Q&A
- **OpenAI Embeddings** for vector generation

## Architecture

Clean architecture with clear separation of concerns:

```
cmd/api/           → Entry point and dependency wiring
internal/
  config/          → Environment-based configuration
  models/          → Domain models and interfaces
  repository/      → PostgreSQL data access (pgx)
  vectordb/        → pgvector similarity search
  storage/         → MinIO object storage
  ai/              → Claude API, embeddings, chunking
  service/         → Business logic layer
  handler/         → HTTP handlers and routing
migrations/        → SQL schema migrations
```

## Getting Started

### Prerequisites

- Go 1.22+
- Docker & Docker Compose (for PostgreSQL + MinIO)

### Setup

1. Start infrastructure:
   ```bash
   # From the project root (parent directory)
   docker compose up -d
   ```

2. Configure environment:
   ```bash
   cp .env.example .env
   # Edit .env with your API keys
   ```

3. Run the server:
   ```bash
   go run ./cmd/api
   ```

The API will be available at `http://localhost:8080`.

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/health` | Health check |
| `POST` | `/api/v1/documents` | Upload a document (multipart) |
| `GET` | `/api/v1/documents` | List documents (paginated) |
| `GET` | `/api/v1/documents/:id` | Get document details |
| `DELETE` | `/api/v1/documents/:id` | Delete a document |
| `POST` | `/api/v1/documents/:id/process` | Process document text |
| `GET` | `/api/v1/documents/:id/summary` | Get document summary |
| `POST` | `/api/v1/search` | Semantic search |
| `POST` | `/api/v1/chat` | Chat with documents |

## Environment Variables

See [`.env.example`](.env.example) for all configuration options.
