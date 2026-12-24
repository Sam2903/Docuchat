package repositories

import (
	"context"
	"docuchat/internal/db"
	dbmodels "docuchat/internal/models/dbModels"
)

type DocumentRepository struct {
	DB *db.Store
}

func NewDocumentRepository(dbStore *db.Store) *DocumentRepository {
	return &DocumentRepository{
		DB: dbStore,
	}
}

func (r *DocumentRepository) CreateDocument(ctx context.Context, document *dbmodels.Documents) error {
	err := r.DB.QueryRow(ctx,
		`insert into documents (id, name, status) values ($1, $2, $3)
		 returning id::text, name, status, created_at`, document.ID, document.Name, document.Status,
	).Scan(&document.ID, &document.Name, &document.Status, &document.CreatedAt)
	return mapErr(err)
}

func (r *DocumentRepository) Get(ctx context.Context, id string) (*dbmodels.Documents, error) {
	d := &dbmodels.Documents{}
	err := r.DB.QueryRow(ctx,
		`select id::text, name, status, created_at from documents where id = $1::uuid`, id,
	).Scan(&d.ID, &d.Name, &d.Status, &d.CreatedAt)
	return d, mapErr(err)
}

func (r *DocumentRepository) GetDocumentsByIds(ctx context.Context, ids []string) ([]*dbmodels.Documents, error) {
	rows, err := r.DB.Query(ctx,
		`select id::text, name, status, created_at from documents where id = ANY($1::uuid[])`, ids,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	documents := make([]*dbmodels.Documents, 0)

	for rows.Next() {
		doc := &dbmodels.Documents{}
		if err := rows.Scan(&doc.ID, &doc.Name, &doc.Status, &doc.CreatedAt); err != nil {
			return nil, err
		}
		documents = append(documents, doc)
	}

	return documents, nil
}

func (r *DocumentRepository) GetAllDocuments(ctx context.Context) ([]*dbmodels.Documents, error) {
	rows, err := r.DB.Query(ctx, `select id::text, name, status, created_at from documents`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	documents := make([]*dbmodels.Documents, 0)

	for rows.Next() {
		doc := &dbmodels.Documents{}
		if err := rows.Scan(&doc.ID, &doc.Name, &doc.Status, &doc.CreatedAt); err != nil {
			return nil, err
		}
		documents = append(documents, doc)
	}

	return documents, nil
}

func (r *DocumentRepository) UpdateStatus(ctx context.Context, id, status string) error {
	tag, err := r.DB.Exec(ctx, `update documents set status = $2 where id = $1::uuid`, id, status)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
