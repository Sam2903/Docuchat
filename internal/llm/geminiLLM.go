package llm

import (
	"context"
	"docuchat/internal/config"
	"strings"

	"google.golang.org/genai"
)

type GeminiProvider struct {
	client           *genai.Client
	embeddingConfigs map[TaskType]*genai.EmbedContentConfig
}

func GetGeminiClient(cfg config.Config) *genai.Client {
	if geminiClient == nil {
		geminiClient = NewGeminiClient(cfg)
	}
	return geminiClient
}

func NewGeminiProvider(cfg config.Config) *GeminiProvider {
	return &GeminiProvider{
		client:           GetGeminiClient(cfg),
		embeddingConfigs: NewEmbeddingConfigs(),
	}
}

func NewGeminiClient(cfg config.Config) *genai.Client {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  cfg.LLMAPIKey,
		Backend: genai.BackendGeminiAPI, // or genai.BackendGroq, genai.BackendHuggingFace, etc.
	})
	if err != nil {
		panic(err)
	}
	return client
}

func NewEmbeddingConfigs() map[TaskType]*genai.EmbedContentConfig {
	dim := int32(768)
	embeddingConfigs := make(map[TaskType]*genai.EmbedContentConfig)

	for _, taskType := range AllTaskTypes {
		embeddingConfigs[taskType] = &genai.EmbedContentConfig{
			TaskType:             taskType.String(),
			OutputDimensionality: &dim,
		}
	}
	return embeddingConfigs
}

func (p *GeminiProvider) Embed(ctx context.Context, texts []string, taskType TaskType) ([][]float32, error) {
	contents := make([]*genai.Content, 0)

	for _, t := range texts {
		contents = append(contents, &genai.Content{
			Parts: []*genai.Part{
				{Text: string(strings.TrimSpace(t))},
			},
			Role: genai.RoleUser,
		})
	}

	resp, err := p.client.Models.EmbedContent(ctx, EmbeddingModel, contents, p.embeddingConfigs[taskType])
	if err != nil {
		return nil, err
	}

	vectors := make([][]float32, 0)
	for _, embeddings := range resp.Embeddings {
		vectors = append(vectors, embeddings.Values)
	}

	return vectors, nil
}

func (p *GeminiProvider) Generate(ctx context.Context, prompt string) (string, error) {
	return "", ErrNotImplemented
}
