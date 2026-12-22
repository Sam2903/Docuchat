package dbmodels

import "github.com/pgvector/pgvector-go"

type Chunk struct {
	ID         int64            `json:"id" db:"id"`
	DocumentID string           `json:"documentId" db:"document_id"`
	Page       int32            `json:"page" db:"page"`
	ChunkIndex int32            `json:"chunkIndex" db:"chunk_index"`
	Content    string           `json:"content" db:"content"`
	Embedding  *pgvector.Vector `json:"-" db:"embedding"`
}
