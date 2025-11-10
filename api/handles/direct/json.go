package direct

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/kfurfles/hfa/api/helpers"
	"github.com/kfurfles/hfa/flows/embeddings/nivel1"
	globalhelpers "github.com/kfurfles/hfa/package/helpers"
	"github.com/kfurfles/hfa/package/log"
)

type RequestBody struct {
	Prompt string `json:"prompt"`
}

type BlockContentResponse struct {
	Type    string `json:"type"`
	Content string `json:"content,omitempty"`
	Href    string `json:"href,omitempty"`
	URL     string `json:"url,omitempty"`
	Alt     string `json:"alt,omitempty"`
}

type BlockResponse struct {
	Blocks []BlockContentResponse `json:"blocks"`
}

const (
	JsonCollection = nivel1.CollectionJson
	JsonTopK       = 5
	JsonModel      = "gemini-2.5-flash-lite" // Modelo Gemini padrão
)

func (h *Handler) HandleJson(w http.ResponseWriter, r *http.Request) {
	var body RequestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		log.Error("Failed to decode request: %v", err)
		helpers.WriteError(w, http.StatusInternalServerError, "syntheze_api_error", err.Error())
		return
	}

	userQuery := body.Prompt

	if userQuery == "" {
		helpers.WriteError(w, http.StatusInternalServerError, "syntheze_api_error", "Prompt não pode ser vazio")
		return
	}

	queryVector, err := h.Rag.GenerateEmbeddingVectorQuery(userQuery)

	if err != nil {
		helpers.WriteError(w, http.StatusInternalServerError, "syntheze_api_error", err.Error())
		return
	}

	points, err := h.Rag.QueryVectorDB(JsonCollection, queryVector, JsonTopK)
	results := make([]RetrievalResult, 0, len(points))

	for _, point := range points {
		// Extrair o conteúdo do payload
		payload := point.GetPayload()

		// Converter payload do Qdrant para map[string]interface{}
		payloadMap := make(map[string]interface{})
		for key, value := range payload {
			payloadMap[key] = convertQdrantValue(value)
		}

		// Formatar como texto legível para o LLM
		content := h.FormatPayloadAsText(payloadMap)

		if content == "" {
			log.Warn("Point with empty payload, skipping", nil)
			continue
		}

		results = append(results, RetrievalResult{
			Content: content,
			Score:   point.GetScore(),
		})
	}

	response, err := h.Generate(userQuery, results)
	if err != nil {
		log.Error("Failed to generate response: %v", err)
		helpers.WriteError(w, http.StatusInternalServerError, "generation_error", fmt.Sprintf("Failed to generate response: %v", err))
		return
	}

	// Debug: Log da resposta bruta antes da sanitização
	log.Info("RAW LLM Response:", map[string]interface{}{
		"length": len(response),
		"sample": func() string {
			if len(response) > 300 {
				return response[:300]
			}
			return response
		}(),
	})

	response = globalhelpers.SanitizeLLMJSON(response)

	// Debug: Log da resposta após sanitização
	log.Info("SANITIZED Response:", map[string]interface{}{
		"length": len(response),
		"sample": func() string {
			if len(response) > 300 {
				return response[:300]
			}
			return response
		}(),
	})

	output := BlockResponse{}
	if err := json.Unmarshal([]byte(response), &output); err != nil {
		log.Error("JSON Unmarshal Error:", map[string]interface{}{
			"error": err.Error(),
			"response": func() string {
				if len(response) > 1000 {
					return response[:1000]
				}
				return response
			}(),
		})
		helpers.WriteError(w, http.StatusInternalServerError, "json_unmarshal_error", fmt.Sprintf("Failed to parse JSON: %v", err))
		return
	}

	if err := json.NewEncoder(w).Encode(output); err != nil {
		log.Error("Failed to encode response: %v", err)
		helpers.WriteError(w, http.StatusInternalServerError, "generation_error", fmt.Sprintf("Failed to generate response: %v", err))
		return
	}

	log.Info("Chat request completed successfully", nil)
}
