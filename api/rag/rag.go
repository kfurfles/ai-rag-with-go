package rag

import (
	"context"
	"fmt"

	"github.com/kfurfles/hfa/api/config"
	"github.com/kfurfles/hfa/package/ai"
	"github.com/kfurfles/hfa/package/log"
	q "github.com/qdrant/go-client/qdrant"
)

type RagService struct {
	EmbeddingClient ai.Client
	SynthezeClient  ai.Client
	DBVectorClient  *q.Client
	Ctx             context.Context
}

func NewRagService(app *config.AppContext) *RagService {
	return &RagService{
		EmbeddingClient: app.AIEmbeddingClient,
		DBVectorClient:  app.QClient,
		SynthezeClient:  app.AIRetrieveClient,
		Ctx:             app.Ctx,
	}
}

func (r *RagService) GenerateEmbeddingVectorQuery(query string) ([]float32, error) {
	log.Info("Generating embedding for query", map[string]interface{}{"query": query})
	embeddings, err := r.EmbeddingClient.GenerateEmbeddings([]string{query})
	if err != nil {
		log.Error("Failed to generate query vectors: %v", err)
		return []float32{}, fmt.Errorf("failed to generate query vectors: %w", err)
	}

	if len(embeddings) == 0 {
		return []float32{}, fmt.Errorf("no embeddings generated")
	}

	queryVector := embeddings[0]
	log.Info("Generated embedding", map[string]interface{}{"dimension": len(queryVector)})

	return queryVector, nil
}

func (r *RagService) QueryVectorDB(collectionName string, queryVector []float32, topKParam int) ([]*q.ScoredPoint, error) {
	log.Info("Searching in collection", map[string]interface{}{"collection": collectionName, "top_k": topKParam})
	topK := uint64(topKParam)

	searchResult, err := r.DBVectorClient.Query(r.Ctx, &q.QueryPoints{
		CollectionName: collectionName,
		Query:          q.NewQuery(queryVector...),
		Limit:          &topK,
		WithPayload:    q.NewWithPayload(true),
	})

	if err != nil {
		log.Error("Failed to search in Qdrant: %v", err)
		return nil, fmt.Errorf("failed to search in Qdrant: %w", err)
	}

	return searchResult, nil
}

func (r *RagService) Syntheze(systemPrompt, userPrompt string) (string, error) {
	response, err := r.SynthezeClient.Call(systemPrompt, userPrompt)
	if err != nil {
		log.Error("Failed to generate response: %v", err)
		return "", fmt.Errorf("failed to generate response: %w", err)
	}

	log.Info("Response generated successfully", nil)

	return response, nil
}
