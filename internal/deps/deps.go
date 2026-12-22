package deps

import (
	"docuchat/internal/repositories"
	"docuchat/internal/services"
)

type DocuchatDeps struct {
	DocuchatRepos    DocuchatRepos
	DocuchatServices DocuchatServices
}

type DocuchatRepos struct {
	DocumentRepo *repositories.DocumentRepository
	ChunkRepo    *repositories.ChunkRepository
}

type DocuchatServices struct {
	DocumentService *services.DocumentService
}
