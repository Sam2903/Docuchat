# docuchat

Chat with your documents: upload PDFs, ask questions, get answers with citations (RAG).
Go + Gin backend, Postgres with pgvector, React frontend (coming next).

## Run locally
```bash
cp .env.example .env
go mod tidy
make up          # Postgres + pgvector via Docker
make run
curl localhost:8080/health
```

## Endpoints
| Method | Path | Status |
|---|---|---|
| GET | /health | done |
| GET | /ready | done (checks database) |
| GET | /api/v1/ping | done |
| GET | /api/v1/documents | stub |
| POST | /api/v1/documents | stub (501) |
| POST | /api/v1/ask | stub (501) |

## Roadmap
- [ ] Document ingestion (extract, chunk)
- [ ] Embeddings
- [ ] Retrieval (vector + full-text)
- [ ] Streaming answers
- [ ] Citations UI
- [ ] Rate limiting
- [ ] Evaluation set and results

## Folder Structure
```text
internal/
├── config/
├── db/                    # existing: only creates the connection pool
├── models/                # plain structs that mirror the tables, no logic
│   ├── document.go
│   └── chunk.go
├── repository/            # every SQL query lives here
│   ├── document_repo.go
│   └── chunk_repo.go
├── ingest/                # text extraction and chunking, knows nothing about the DB
│   ├── extract.go
│   └── chunk.go
├── service/               # orchestrates an upload: extract, chunk, save
│   └── document_service.go
├── handlers/              # HTTP only: parse the request, call the service, write the response
│   └── documents.go
```