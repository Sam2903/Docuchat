package llm

import (
	"context"
	"errors"
	"os"

	"google.golang.org/genai"
)

const (
	TaskType       = "RETRIEVAL_DOCUMENT"
	EmbeddingModel = "gemini-embedding-001"
)

var ErrNotImplemented = errors.New("llm provider not implemented")

var llmClient *genai.Client

// Provider is the seam for swapping Gemini, Groq, Hugging Face, etc.
type Provider interface {
	Embed(ctx context.Context, texts []string) ([][]float32, error)
	Generate(ctx context.Context, prompt string) (string, error)
}

func GetGenAIClient() *genai.Client {
	if llmClient == nil {
		llmClient = NewGenAIClient()
	}
	return llmClient
}

// StubProvider is a placeholder until a real provider is wired in.
type StubProvider struct {
	client          *genai.Client
	embeddingConfig *genai.EmbedContentConfig
}

func NewStubProvider() *StubProvider {
	return &StubProvider{
		client:          GetGenAIClient(),
		embeddingConfig: NewEmbeddingConfig(),
	}
}

func NewGenAIClient() *genai.Client {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  os.Getenv("GENAI_API_KEY"),
		Backend: genai.BackendGeminiAPI, // or genai.BackendGroq, genai.BackendHuggingFace, etc.
	})
	if err != nil {
		panic(err)
	}
	return client
}

func NewEmbeddingConfig() *genai.EmbedContentConfig {
	dim := int32(768)
	return &genai.EmbedContentConfig{
		TaskType:             TaskType,
		OutputDimensionality: &dim,
	}
}

func (p *StubProvider) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	contents := make([]*genai.Content, 0)

	for _, t := range texts {
		contents = append(contents, &genai.Content{
			Parts: []*genai.Part{
				{Text: string(t)},
			},
			Role: genai.RoleUser,
		})
	}

	resp, err := p.client.Models.EmbedContent(ctx, EmbeddingModel, contents, p.embeddingConfig)
	if err != nil {
		return nil, err
	}

	vectors := make([][]float32, 0)
	for _, embeddings := range resp.Embeddings {
		vectors = append(vectors, embeddings.Values)
	}

	return vectors, nil
}

func (p *StubProvider) Generate(ctx context.Context, prompt string) (string, error) {
	return "", ErrNotImplemented
}
