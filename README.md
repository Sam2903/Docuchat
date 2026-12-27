# docuchat

Chat with your documents: upload a file, ask questions, get answers with citations (RAG).

Go + Gin backend, Postgres with pgvector, Gemini embeddings. A React frontend is planned.

> **Status: work in progress.** Upload, chunking and embedding work. Retrieval and answering are next (see the roadmap).

## How it works

```
Upload ──► extract text (per page) ──► split into chunks ──► store in Postgres
                                                              │
                                  POST /documents/:id/embed   ▼
                                  embed each chunk (Gemini) ──► save vectors (pgvector)

Question ──► embed question ──► find nearest chunks ──► prompt an LLM ──► answer + citations   (planned)
```

Design choices:

- **Chunking:** about 2,000 characters (roughly 500 tokens) with 300 characters of overlap, cut at sentence boundaries where possible. Each page is split separately, so a chunk never crosses a page and every citation can point to one page.
- **Embeddings:** `gemini-embedding-001` at 768 dimensions. Chunks use the `RETRIEVAL_DOCUMENT` task type and questions will use `RETRIEVAL_QUERY`.
- **Storage:** `documents` and `chunks` tables. Chunks keep their page number and position, a nullable `vector(768)` embedding with an HNSW index (cosine), and a generated `tsvector` column with a GIN index for keyword search.
- **Supported files:** PDF (text layer only, no OCR), DOCX, TXT and Markdown. Maximum 10 MB; PDFs are limited to 150 pages.

## Requirements

- Go 1.25 or newer
- Docker (for Postgres with the pgvector extension)
- A Gemini API key from Google AI Studio

## Run locally

```bash
cp .env.example .env     # then set LLM_API_KEY
make up                  # Postgres + pgvector via Docker
go mod tidy
make run
curl localhost:8080/health
```

The SQL in `migrations/` runs only the first time the database container starts with an empty volume. To rebuild the schema from scratch: `docker compose down -v && make up`.

### Environment variables

| Variable | Description | Default |
|---|---|---|
| `PORT` | HTTP port | `8080` |
| `DATABASE_URL` | Postgres connection string | none |
| `LLM_API_KEY` | Gemini API key | none |
| `ALLOWED_ORIGINS` | Comma-separated CORS origins | `http://localhost:5173` |

Never commit `.env`.

## API

Responses use one envelope:

```json
{
  "success": true,
  "message": "...",
  "data": {},
  "error": { "code": 400, "displayMessage": "...", "errorMessage": "..." }
}
```

`error` is omitted on success.

| Method | Path | Description |
|---|---|---|
| GET | `/health` | Liveness check, returns `ok` |
| GET | `/ready` | Checks the database connection |
| GET | `/ping` | Returns `{"pong": true}` |
| GET | `/api/v1/documents` | List documents. Optional `?documentIds=id1,id2` |
| POST | `/api/v1/documents` | Upload a file (multipart, field `file`) |
| GET | `/api/v1/documents/:id` | Document details and its chunk text |
| POST | `/api/v1/documents/:id/embed` | Embed the document's chunks |
| POST | `/api/v1/ask` | Not implemented yet (returns 501) |

Examples:

```bash
# Upload
curl -F "file=@notes.pdf" localhost:8080/api/v1/documents

# Embed (use the documentId from the upload response)
curl -X POST localhost:8080/api/v1/documents/<documentId>/embed

# List
curl localhost:8080/api/v1/documents
```

Document status is `processing`, `ready` or `failed`.

## Project structure

```
cmd/server/            entry point
internal/
├── config/            environment-based configuration
├── constants/         shared constants (document statuses)
├── db/                connection pool, Store, DBTX interface
├── deps/              dependency container passed to routes
├── handlers/          HTTP layer: parse requests, write responses
├── ingest/            text extraction (PDF, DOCX, text) and chunking
├── llm/               provider interface and Gemini implementation
├── models/            database models and response types
├── repositories/      all SQL queries
├── server/            router and middleware
└── services/          business logic (upload, embedding)
migrations/            SQL schema
```