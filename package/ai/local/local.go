package local

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/kfurfles/hfa/package/ai"
)

type Ollama struct {
	Ctx     context.Context
	BaseURL string
	Model   string
	Client  *http.Client
}

type OllamaEmbedRequest struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}

type OllamaEmbedResponse struct {
	Model      string      `json:"model"`
	Embeddings [][]float32 `json:"embeddings"`
}

type OllamaGenerateRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	System string `json:"system,omitempty"`
	Stream bool   `json:"stream"`
}

type OllamaGenerateResponse struct {
	Model         string `json:"model"`
	Response      string `json:"response"`
	Done          bool   `json:"done"`
	Context       []int  `json:"context,omitempty"`
	TotalDuration int64  `json:"total_duration,omitempty"`
}

func NewOllamaClient(ctx context.Context, baseURL, model string) (*Ollama, error) {
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	if model == "" {
		model = "mxbai-embed-large"
	}

	return &Ollama{
		Ctx:     ctx,
		BaseURL: baseURL,
		Model:   model,
		Client:  &http.Client{},
	}, nil
}

func (o *Ollama) Call(role, prompt string) (string, error) {
	reqBody := OllamaGenerateRequest{
		Model:  o.Model,
		Prompt: prompt,
		System: role,
		Stream: false,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("error marshaling request: %w", err)
	}

	req, err := http.NewRequestWithContext(o.Ctx, "POST", o.BaseURL+"/api/generate", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := o.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("error making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}

	var response OllamaGenerateResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", fmt.Errorf("error decoding response: %w", err)
	}

	return response.Response, nil
}

func (o *Ollama) CallGenerateEmbeddings(content []string) ([][]float32, error) {
	reqBody := OllamaEmbedRequest{
		Model: o.Model,
		Input: content,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("error marshaling request: %w", err)
	}

	req, err := http.NewRequestWithContext(o.Ctx, "POST", o.BaseURL+"/api/embed", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := o.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}

	var response OllamaEmbedResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}

	return response.Embeddings, nil
}

func (o *Ollama) GenerateEmbeddings(content []string) ([][]float32, error) {
	// Ollama pode processar múltiplos inputs em uma única requisição
	// Mas podemos dividir em batches para evitar timeouts
	const MaxBatchSize = 30

	allEmbeddings := make([][]float32, len(content))

	for batchStart := 0; batchStart < len(content); batchStart += MaxBatchSize {
		batchEnd := batchStart + MaxBatchSize
		if batchEnd > len(content) {
			batchEnd = len(content)
		}

		batch := content[batchStart:batchEnd]

		embeddings, err := o.CallGenerateEmbeddings(batch)
		if err != nil {
			return nil, fmt.Errorf("error generating embeddings for batch %d-%d: %w", batchStart, batchEnd, err)
		}

		copy(allEmbeddings[batchStart:batchEnd], embeddings)
	}

	return allEmbeddings, nil
}

// Verificação em tempo de compilação que Ollama implementa ai.Client
var _ ai.Client = (*Ollama)(nil)
