package server

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"docuchat/internal/config"
	"docuchat/internal/db"
	"docuchat/internal/deps"
	"docuchat/internal/handlers"
	"docuchat/internal/llm"
	"docuchat/internal/repositories"
	"docuchat/internal/services"
)

func New(cfg config.Config, store *db.Store) http.Handler {
	r := gin.New()
	r.Use(Logger(), Recovery(), CORS(cfg.AllowedOrigins))

	handlers.InitHealthRoutes(r, store)

	// LLM Providers
	geminiProvider := llm.NewGeminiProvider(cfg)

	// Init Repos here
	docuRepo := repositories.NewDocumentRepository(store)
	chunkRepo := repositories.NewChunkRepo(store)

	// Init Services here
	docuSvc := services.NewDocumentService(docuRepo, chunkRepo)
	embeddingSvc := services.NewEmbeddingService(geminiProvider, *docuSvc)

	deps := deps.DocuchatDeps{
		DocuchatRepos: deps.DocuchatRepos{
			DocumentRepo: docuRepo,
			ChunkRepo:    chunkRepo,
		},
		DocuchatServices: deps.DocuchatServices{
			DocumentService:  docuSvc,
			EmbeddingService: embeddingSvc,
		},
		DocuchatProviders: deps.DocuchatProviders{
			GeminiProvider: geminiProvider,
		},
	}

	InitRoutes(r, deps)
	return r
}

func InitRoutes(routerEngine *gin.Engine, deps deps.DocuchatDeps) {
	v1 := routerEngine.Group("/api/v1")
	handlers.InitDocumentRoutes(v1, deps)
	handlers.InitAskRoutes(v1, deps)
}
