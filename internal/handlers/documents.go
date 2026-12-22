package handlers

import (
	"docuchat/internal/deps"
	"docuchat/internal/services"
	"strings"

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
}

// ListDocuments is a stub; it will read from the documents table.
func (h *DocumentHandler) ListDocuments(c *gin.Context) {
	documentIds := c.Query("documentIds")

	if strings.TrimSpace(documentIds) == "" {
		Fail(c, 404, "incorrect document id", "document ids not provided")
	}

	ctx := c.Request.Context()

	documents, err := h.docuSvc.GetDocuments(ctx, strings.Split(documentIds, ","))
	if err != nil {
		Fail(c, 404, "error while fetching documents", err.Error())
		return
	}
	OK(c, "documents fetched", map[string]interface{}{"documents": documents})
}

// CreateDocument is a stub. TODO: ingestion (extract text, chunk, embed, store).
func (h *DocumentHandler) CreateDocument(c *gin.Context) {
	fh, err := c.FormFile("0")
	if err != nil {
		Fail(c, 400, "Incorrect File", "incorrect document uploaded")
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
