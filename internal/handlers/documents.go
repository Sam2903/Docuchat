package handlers

import (
	"docuchat/internal/deps"
	dbmodels "docuchat/internal/models/dbModels"
	"docuchat/internal/models/response"
	"docuchat/internal/services"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

type DocumentHandler struct {
	docuSvc *services.DocumentService
}

func NewDocumentHandler(docuSvc *services.DocumentService) *DocumentHandler {
	return &DocumentHandler{
		docuSvc: docuSvc,
	}
}

func InitDocumentRoutes(routerGroup *gin.RouterGroup, docuchatDeps deps.DocuchatDeps) {
	handler := NewDocumentHandler(docuchatDeps.DocuchatServices.DocumentService)
	routerGroup.GET("/documents", handler.ListDocuments)
	routerGroup.POST("/documents", handler.CreateDocument)
	routerGroup.GET("/documents/:id", handler.GetDocumentById)
}

// ListDocuments is a stub; it will read from the documents table.
func (h *DocumentHandler) ListDocuments(c *gin.Context) {
	documentIds := c.Query("documentIds")

	ctx := c.Request.Context()

	var docIds []string
	if strings.TrimSpace(documentIds) != "" {
		docIds = strings.Split(documentIds, ",")
	}

	documents, err := h.docuSvc.GetDocuments(ctx, docIds)
	if err != nil {
		Fail(c, 404, "error while fetching documents", err.Error())
		return
	}

	documentsData := make([]*response.DocumentData, 0)

	for _, doc := range documents {
		documentsData = append(documentsData, &response.DocumentData{
			ID:     doc.ID,
			Name:   doc.Name,
			Status: doc.Status,
		})
	}

	OK(c, "documents fetched", map[string]interface{}{
		"documents": documentsData,
	})
}

func (h *DocumentHandler) GetDocumentById(c *gin.Context) {
	documentId := c.Param("id")
	ctx := c.Request.Context()

	var document *dbmodels.Documents
	var chunks []*dbmodels.Chunk

	var docErr, chunkErr error

	wg := sync.WaitGroup{}

	wg.Add(2)

	go func() {
		defer wg.Done()
		documents, err := h.docuSvc.GetDocuments(ctx, []string{documentId})
		if len(documents) > 0 {
			document = documents[0]
		}
		docErr = err
	}()

	go func() {
		defer wg.Done()

		chunks, chunkErr = h.docuSvc.GetChunksByDocumentId(ctx, documentId)
	}()

	wg.Wait()

	if docErr != nil {
		Fail(c, 404, "error while fetching document by id", docErr.Error())
		return
	}
	if chunkErr != nil {
		Fail(c, 404, "error while fetching document chunks", chunkErr.Error())
		return
	}

	response := &response.DocumentChunkData{
		ID:     documentId,
		Name:   document.Name,
		Status: document.Status,
	}

	content := ""
	page := int32(1)

	for _, chunk := range chunks {
		content += chunk.Content
		if chunk.Page > page {
			page = chunk.Page
		}
	}

	response.Text = content
	response.PageCount = page
	OK(c, "Documents Data Fetched", response)
}

// CreateDocument is a stub. TODO: ingestion (extract text, chunk, embed, store).
func (h *DocumentHandler) CreateDocument(c *gin.Context) {
	fh, err := c.FormFile("0")
	if err != nil {
		Fail(c, 400, "Incorrect File", "incorrect document uploaded")
		return
	}
	ctx := c.Request.Context()
	documentId, uploadErr := h.docuSvc.UploadFile(ctx, fh)
	if uploadErr != nil {
		Fail(c, 400, "Error uploading file", uploadErr.Error())
		return
	}
	responseMap := map[string]interface{}{
		"documentId": documentId,
	}
	OK(c, "document uploaded successfully", responseMap)
}
