package gemini

import (
	"time"

	"google.golang.org/genai"
)

const (
	// Processa embeddings em batches para evitar limites da API
	// A API do Gemini suporta até 100 documentos por batch, mas usamos 50 para ser seguro
	MaxBatchSize = 50
)

func (g *Gemini) CallGenerateEmbeddings(content []string) ([][]float32, error) {
	contents := []*genai.Content{}
	for _, content := range content {
		contents = append(contents, genai.NewContentFromText(content, genai.RoleUser))
	}

	result, err := g.Client.Models.EmbedContent(g.Ctx,
		"gemini-embedding-001",
		contents,
		&genai.EmbedContentConfig{
			TaskType: "RETRIEVAL_DOCUMENT",
		},
	)

	if err != nil {
		return [][]float32{}, err
	}

	embeddings := make([][]float32, len(result.Embeddings))
	for i, embed := range result.Embeddings {
		embeddings[i] = embed.Values
	}

	return embeddings, nil
}

func (g *Gemini) GenerateEmbeddings(content []string) ([][]float32, error) {
	allEmbeddings := make([][]float32, len(content))

	for batchStart := 0; batchStart < len(content); batchStart += MaxBatchSize {
		batchEnd := batchStart + MaxBatchSize
		if batchEnd > len(content) {
			batchEnd = len(content)
		}

		batch := content[batchStart:batchEnd]

		embeddings, err := g.CallGenerateEmbeddings(batch)

		if err != nil {
			return [][]float32{}, err
		}
		copy(allEmbeddings[batchStart:batchEnd], embeddings)

		if batchEnd < len(content) {
			time.Sleep(100 * time.Millisecond)
		}
	}

	return allEmbeddings, nil
}
