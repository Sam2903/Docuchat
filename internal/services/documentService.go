package services

import (
	"context"
	"docuchat/internal/constants"
	"docuchat/internal/ingest"
	"docuchat/internal/repositories"
	"mime/multipart"
	"sync"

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
	var err error
	var documents []*dbmodels.Documents
	if len(documentIds) == 0 {
		documents, err = svc.docuRepo.GetAllDocuments(ctx)
	} else {
		documents, err = svc.docuRepo.GetDocumentsByIds(ctx, documentIds)
	}

	return documents, err
}

func (svc *DocumentService) GetChunksByDocumentId(ctx context.Context, documentId string) ([]*dbmodels.Chunk, error) {
	return svc.chunkRepo.ListByDocument(ctx, documentId)
}

func (svc *DocumentService) GetDocumentDataById(ctx context.Context, documentId string) (*dbmodels.Documents, []*dbmodels.Chunk, error) {
	var document *dbmodels.Documents
	var chunks []*dbmodels.Chunk

	var docErr, chunkErr error

	wg := sync.WaitGroup{}

	wg.Add(2)

	go func() {
		defer wg.Done()
		documents, err := svc.GetDocuments(ctx, []string{documentId})
		if len(documents) > 0 {
			document = documents[0]
		}
		docErr = err
	}()

	go func() {
		defer wg.Done()

		chunks, chunkErr = svc.GetChunksByDocumentId(ctx, documentId)
	}()

	wg.Wait()

	if docErr != nil {
		return nil, nil, docErr
	}
	if chunkErr != nil {
		return nil, nil, chunkErr
	}

	return document, chunks, nil
}

func (svc *DocumentService) UpdateDocEmbeddings(ctx context.Context, document *dbmodels.Documents, chunks []*dbmodels.Chunk) error {
	updateErr := svc.chunkRepo.UpdateChunkEmbeddings(ctx, chunks)
	if updateErr != nil {
		svc.UpdateDocumentStatus(ctx, document.ID, constants.DocumentStatus_FAILED)
		return updateErr
	}

	return svc.UpdateDocumentStatus(ctx, document.ID, constants.DocumentStatus_READY)
}

func (svc *DocumentService) UpdateDocumentStatus(ctx context.Context, documentId, status string) error {
	return svc.docuRepo.UpdateStatus(ctx, documentId, status)
}
