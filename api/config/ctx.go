package config

import (
	"context"

	"github.com/kfurfles/hfa/config"
	"github.com/kfurfles/hfa/package/ai"
	"github.com/kfurfles/hfa/package/ai/gemini"
	"github.com/kfurfles/hfa/package/ai/local"
	"github.com/kfurfles/hfa/package/databases/qdrant"
	"github.com/kfurfles/hfa/package/log"
	q "github.com/qdrant/go-client/qdrant"
)

type AppContext struct {
	AIEmbeddingClient ai.Client
	AIRetrieveClient  ai.Client
	QClient           *q.Client
	Ctx               context.Context
}

func NewAppContext(ctx context.Context) *AppContext {
	ollamaClient, err := local.NewOllamaClient(ctx, config.OLLAMA_BASE_URL, config.OLLAMA_MODEL)
	if err != nil {
		log.Fatal("failed to create Ollama client:", err)
	}

	qdrantClient, err := qdrant.NewQdrantClient(ctx, config.QdrantClientConfig{
		Address: config.QDRANT_ADDRESS,
		Port:    config.QDRANT_PORT,
	})

	if err != nil {
		log.Fatal("failed to create Qdrant client: %v", err)
	}

	geminiClient, err := gemini.NewGeminiClient(ctx, config.GEMINI_API)
	if err != nil {
		log.Fatal("failed to create Gemini client: %v", err)
	}

	return &AppContext{
		AIEmbeddingClient: ollamaClient,
		AIRetrieveClient:  geminiClient,
		QClient:           qdrantClient,
		Ctx:               ctx,
	}
}
