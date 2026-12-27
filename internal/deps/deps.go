package deps

import (
	"docuchat/internal/llm"
	"docuchat/internal/repositories"
	"docuchat/internal/services"
)

type DocuchatDeps struct {
	DocuchatRepos     DocuchatRepos
	DocuchatServices  DocuchatServices
	DocuchatProviders DocuchatProviders
}

type DocuchatRepos struct {
	DocumentRepo *repositories.DocumentRepository
	ChunkRepo    *repositories.ChunkRepository
}

type DocuchatServices struct {
	DocumentService  *services.DocumentService
	EmbeddingService *services.EmbeddingService
}

type DocuchatProviders struct {
	GeminiProvider llm.Provider
}
