package services

import (
	"context"
	"docuchat/internal/constants"
	"docuchat/internal/llm"
	"fmt"
	"strings"

	"github.com/pgvector/pgvector-go"
)

type EmbeddingService struct {
	llmProvider llm.Provider
	docuSvc     DocumentService
}

func NewEmbeddingService(llmProvider llm.Provider, docuSvc DocumentService) *EmbeddingService {
	return &EmbeddingService{
		llmProvider: llmProvider,
		docuSvc:     docuSvc,
	}
}

func (svc *EmbeddingService) EmbedDocument(ctx context.Context, documentId string) error {
	document, chunks, fetchErr := svc.docuSvc.GetDocumentDataById(ctx, documentId)
	if fetchErr != nil {
		return fetchErr
	}

	if document.Status == constants.DocumentStatus_READY {
		return nil
	}

	texts := make([]string, 0)
	for _, chunk := range chunks {
		texts = append(texts, strings.TrimSpace(chunk.Content))
	}

	vectors, embedErr := svc.llmProvider.Embed(ctx, texts, llm.TASK_TYPE_RETRIEVAL)
	if embedErr != nil {
		svc.docuSvc.UpdateDocumentStatus(ctx, documentId, constants.DocumentStatus_FAILED)
		return embedErr
	}

	if len(vectors) != len(chunks) {
		return fmt.Errorf("embedding count mismatch: got %d vectors for %d chunks", len(vectors), len(chunks))
	}

	for i, vector := range vectors {
		embedding := pgvector.NewVector(vector)
		chunks[i].Embedding = &embedding
	}

	updateErr := svc.docuSvc.UpdateDocEmbeddings(ctx, document, chunks)
	return updateErr
}
