package handlers

import (
	"docuchat/internal/deps"

	"github.com/gin-gonic/gin"
)

type AskHandler struct {
}

func NewAskHandler() *AskHandler {
	return &AskHandler{}
}

func InitAskRoutes(routerGroup *gin.RouterGroup, deps deps.DocuchatDeps) {
	handler := NewAskHandler()
	routerGroup.POST("/ask", handler.Ask)
}

// Ask is a stub. TODO: embed question, retrieve chunks, build prompt, stream answer.
func (h *AskHandler) Ask(c *gin.Context) {
	Fail(c, 501, "Not implemented yet", "question answering is not built")
}
