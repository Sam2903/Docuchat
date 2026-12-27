package repositories

import (
	"context"
	"fmt"

	"docuchat/internal/db"
	dbmodels "docuchat/internal/models/dbModels"
)

type ChunkRepository struct {
	DB *db.Store
}

func NewChunkRepo(store *db.Store) *ChunkRepository {
	return &ChunkRepository{
		DB: store,
	}
}

// InsertBatch stores all chunks of a document in one statement.
// Embeddings stay NULL until the embedding step runs.
func (r *ChunkRepository) InsertBatch(ctx context.Context, documentID string, chunks []*dbmodels.Chunk) error {
	if len(chunks) == 0 {
		return nil
	}
	pages := make([]int32, len(chunks))
	idx := make([]int32, len(chunks))
	texts := make([]string, len(chunks))
	for i, c := range chunks {
		pages[i], idx[i], texts[i] = c.Page, c.ChunkIndex, c.Content
	}
	_, err := r.DB.Exec(ctx,
		`insert into chunks (document_id, page, chunk_index, content)
		 select $1::uuid, t.page, t.idx, t.content
		 from unnest($2::int[], $3::int[], $4::text[]) as t(page, idx, content)`,
		documentID, pages, idx, texts)
	return mapErr(err)
}

// ListByDocument returns chunks in reading order, without the large embedding column.
func (r *ChunkRepository) ListByDocument(ctx context.Context, documentID string) ([]*dbmodels.Chunk, error) {
	rows, err := r.DB.Query(ctx,
		`select id, document_id::text, page, chunk_index, content
		 from chunks where document_id = $1::uuid order by chunk_index`, documentID)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()

	out := []*dbmodels.Chunk{}
	for rows.Next() {
		c := &dbmodels.Chunk{}
		if err := rows.Scan(&c.ID, &c.DocumentID, &c.Page, &c.ChunkIndex, &c.Content); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *ChunkRepository) UpdateChunkEmbeddings(ctx context.Context, chunks []*dbmodels.Chunk) error {
	if len(chunks) == 0 {
		return nil
	}

	tx, err := r.DB.BeginTxn(ctx) // or r.DB.BeginTx(ctx, nil) if using *sql.DB
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	const query = `
		UPDATE chunks
		SET embedding = $1
		WHERE id = $2
	`

	for _, c := range chunks {
		ct, err := tx.Exec(ctx, query, c.Embedding, c.ID)
		if err != nil {
			return fmt.Errorf("update embedding for chunk %v: %w", c.ID, err)
		}
		if ct.RowsAffected() == 0 {
			return fmt.Errorf("chunk %v not found", c.ID)
		}
	}

	return tx.Commit(ctx)
}
