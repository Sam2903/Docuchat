package services

import (
	"context"
	"docuchat/internal/ingest"
	"docuchat/internal/repositories"
	"errors"
	"mime/multipart"

	dbmodels "docuchat/internal/models/dbModels"
)

type DocumentService struct {
	docuRepo  *repositories.DocumentRepository
	chunkRepo *repositories.ChunkRepository
}

func NewDocumentService(docuRepo *repositories.DocumentRepository, chunkRepo *repositories.ChunkRepository) *DocumentService {
	return &DocumentService{
		docuRepo:  docuRepo,
		chunkRepo: chunkRepo,
	}
}

func (svc *DocumentService) UploadFile(ctx context.Context, fh *multipart.FileHeader) (string, error) {
	document, chunks, ingestErr := ingest.ChunksFromUpload(fh)
	if ingestErr != nil {
		return "", ingestErr
	}

	documentErr := svc.docuRepo.CreateDocument(ctx, document)
	if documentErr != nil {
		return "", documentErr
	}
	chunkErr := svc.chunkRepo.InsertBatch(ctx, document.ID, chunks)
	return document.ID, chunkErr
}

func (svc *DocumentService) GetDocuments(ctx context.Context, documentIds []string) ([]*dbmodels.Documents, error) {
	if len(documentIds) == 0 {
		return nil, errors.New("no ids provided")
	}

	documents, err := svc.docuRepo.GetDocumentsByIds(ctx, documentIds)
	return documents, err
}
