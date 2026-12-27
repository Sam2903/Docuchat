package llm

import (
	"context"
	"errors"

	"google.golang.org/genai"
)

type TaskType string

const (
	TASK_TYPE_RETRIEVAL TaskType = "RETRIEVAL_DOCUMENT"
	TASK_TYPE_QUERY     TaskType = "RETRIEVAL_QUERY"
)

var AllTaskTypes = []TaskType{
	TASK_TYPE_RETRIEVAL,
	TASK_TYPE_QUERY,
}

const (
	EmbeddingModel = "gemini-embedding-001"
)

var ErrNotImplemented = errors.New("llm provider not implemented")

var (
	geminiClient *genai.Client
)

// Provider is the seam for swapping Gemini, Groq, Hugging Face, etc.
type Provider interface {
	Embed(ctx context.Context, texts []string, taskType TaskType) ([][]float32, error)
	Generate(ctx context.Context, prompt string) (string, error)
}

func (taskType TaskType) String() string {
	switch taskType {
	case TASK_TYPE_RETRIEVAL:
		return "RETRIEVAL_DOCUMENT"
	case TASK_TYPE_QUERY:
		return "RETRIEVAL_QUERY"
	default:
		return ""
	}
}
