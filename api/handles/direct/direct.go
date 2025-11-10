package direct

import (
	"github.com/kfurfles/hfa/api/rag"
)

type RetrievalResult struct {
	Content string
	Score   float32
}

type Handler struct {
	Rag *rag.RagService
	// app *config.AppContext
}

func NewDirectHandler(rag *rag.RagService) *Handler {
	return &Handler{
		Rag: rag,
	}
}
