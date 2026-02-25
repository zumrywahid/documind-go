# DocuMind API

Backend for the DocuMind document intelligence platform. Upload documents, process them with AI, search by meaning, and chat with your files.

## Tech Stack

- **Go** with Chi router
- **PostgreSQL + pgvector** for data storage and semantic search
- **MinIO** for document file storage (S3-compatible)
- **DeepSeek** for summarization and chat (OpenAI-compatible API)
- **Ollama** for local vector embeddings (free, no API key)

## Project Structure

```
cmd/api/           Entry point, config loading, dependency wiring
internal/
  config/          Environment-based configuration
  models/          Domain models and interfaces
  repository/      PostgreSQL data access layer
  vectordb/        pgvector similarity search
  storage/         MinIO object storage
  ai/              LLM integration, embeddings, text chunking
  service/         Business logic
  handler/         HTTP handlers, routing, middleware
migrations/        SQL schema migrations (auto-applied on startup)
```

## Prerequisites

- **Go 1.22+** — [go.dev/dl](https://go.dev/dl/)
- **Docker Desktop** — [docker.com](https://www.docker.com/products/docker-desktop/)
- **DeepSeek API key** — [platform.deepseek.com/api_keys](https://platform.deepseek.com/api_keys)

## Setup

### 1. Start the infrastructure

From the parent directory (`go_documind/`), start PostgreSQL, MinIO, and Ollama:

```bash
docker compose up -d
```

This starts three containers:

| Service | Port | Purpose |
|---------|------|---------|
| PostgreSQL + pgvector | 5432 | Database with vector search |
| MinIO | 9000 / 9001 | Document file storage |
| Ollama | 11434 | Local embedding model |

### 2. Pull the embedding model

The first time you set up, pull the embedding model into Ollama:

```bash
docker exec go_documind-ollama-1 ollama pull nomic-embed-text
```

This downloads ~274MB. Only needed once — the model persists in a Docker volume.

### 3. Configure environment

```bash
cd documind-go
cp .env.example .env
```

Open `.env` and set your DeepSeek API key:

```
LLM_API_KEY=sk-your-deepseek-key-here
```

The rest of the defaults work out of the box with the Docker setup. Here's the full list:

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | `8080` | API server port |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `documind` | Database user |
| `DB_PASSWORD` | `documind` | Database password |
| `DB_NAME` | `documind` | Database name |
| `MINIO_ENDPOINT` | `localhost:9000` | MinIO endpoint |
| `MINIO_ACCESS_KEY` | `minioadmin` | MinIO access key |
| `MINIO_SECRET_KEY` | `minioadmin` | MinIO secret key |
| `MINIO_BUCKET` | `documents` | Storage bucket name |
| `OLLAMA_ENDPOINT` | `http://localhost:11434` | Ollama API endpoint |
| `EMBEDDING_MODEL` | `nomic-embed-text` | Embedding model name |
| `LLM_ENDPOINT` | `https://api.deepseek.com` | LLM API endpoint |
| `LLM_API_KEY` | — | DeepSeek API key (required) |
| `LLM_MODEL` | `deepseek-chat` | LLM model name |

### 4. Run the server

```bash
go run ./cmd/api
```

The server starts at `http://localhost:8080`. Database migrations run automatically on startup.

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/health` | Health check |
| `POST` | `/api/v1/documents` | Upload a document (multipart form) |
| `GET` | `/api/v1/documents` | List documents (supports `?limit=` and `?offset=`) |
| `GET` | `/api/v1/documents/:id` | Get a single document |
| `DELETE` | `/api/v1/documents/:id` | Delete a document |
| `POST` | `/api/v1/documents/:id/process` | Process document text (chunking + embeddings + summary) |
| `GET` | `/api/v1/documents/:id/summary` | Get the AI-generated summary |
| `POST` | `/api/v1/search` | Semantic search across documents |
| `POST` | `/api/v1/chat` | Chat with your documents |

### Example requests

**Upload a document:**
```bash
curl -F "file=@document.pdf" -F "title=My Document" http://localhost:8080/api/v1/documents
```

**Process a document:**
```bash
curl -X POST http://localhost:8080/api/v1/documents/<id>/process \
  -H "Content-Type: application/json" \
  -d '{"text_content": "The extracted text from the document..."}'
```

**Search:**
```bash
curl -X POST http://localhost:8080/api/v1/search \
  -H "Content-Type: application/json" \
  -d '{"query": "what are the key findings?", "limit": 5}'
```

**Chat:**
```bash
curl -X POST http://localhost:8080/api/v1/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "Summarize the main points"}'
```

## How it works

1. **Upload** — Files are stored in MinIO, metadata saved to PostgreSQL
2. **Process** — Text is split into chunks, each chunk is embedded using Ollama (nomic-embed-text), vectors stored in pgvector, and a summary is generated using DeepSeek
3. **Search** — Your query is embedded, then pgvector finds the most similar document chunks using cosine distance
4. **Chat** — Your question is embedded, relevant chunks are retrieved, and DeepSeek generates an answer using those chunks as context (RAG)

## Using a different LLM

The LLM integration uses the OpenAI-compatible chat completions format. You can swap DeepSeek for any compatible provider by changing the `.env`:

```bash
# OpenAI
LLM_ENDPOINT=https://api.openai.com
LLM_API_KEY=sk-your-openai-key
LLM_MODEL=gpt-4o-mini

# Anthropic (via proxy) or any OpenAI-compatible API
LLM_ENDPOINT=https://your-provider.com
LLM_API_KEY=your-key
LLM_MODEL=model-name
```

## Related

- [documind-flutter](../documind-flutter) — Mobile app (Flutter)
- [documind-nextjs](../documind-nextjs) — Web frontend (Next.js)
