package handlers

import (
	"context"
	"docuchat/internal/db"
	"time"

	"github.com/gin-gonic/gin"
)

// Handler holds shared dependencies for all routes.
type HealthHandler struct {
	DB *db.Store
}

func NewHealthHandler(store *db.Store) *HealthHandler {
	return &HealthHandler{
		DB: store,
	}
}

func InitHealthRoutes(r *gin.Engine, store *db.Store) {
	handlers := NewHealthHandler(store)
	r.GET("/health", handlers.Health)
	r.GET("/ready", handlers.Ready)
	r.GET("/ping", handlers.Ping)
}

// Health has no dependencies, so hosts can use it as a liveness check.
func (h *HealthHandler) Health(c *gin.Context) { c.String(200, "ok") }

func (h *HealthHandler) Ping(c *gin.Context) { OK(c, "pong", gin.H{"pong": true}) }

// Ready checks that the database is reachable.
func (h *HealthHandler) Ready(c *gin.Context) {
	if h.DB == nil {
		Fail(c, 503, "Database not configured", "DATABASE_URL is missing")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	if err := h.DB.Ping(ctx); err != nil {
		Fail(c, 503, "Database unavailable", err.Error())
		return
	}
	OK(c, "ready", gin.H{"database": "ok"})
}
