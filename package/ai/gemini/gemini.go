package gemini

import (
	"context"
	"log"

	"github.com/kfurfles/hfa/package/ai"
	"google.golang.org/genai"
)

type Gemini struct {
	Ctx    context.Context
	Client *genai.Client
}

func NewGeminiClient(ctx context.Context, apiKey string) (*Gemini, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		log.Fatal(err)
	}

	return &Gemini{
		Ctx:    ctx,
		Client: client,
	}, err
}

func (g *Gemini) Call(role, prompt string) (string, error) {
	result, err := g.Client.Models.GenerateContent(
		g.Ctx,
		"gemini-2.5-flash-lite",
		genai.Text(prompt),
		&genai.GenerateContentConfig{
			SystemInstruction: &genai.Content{Parts: []*genai.Part{{Text: role}}},
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	return result.Text(), err
}

var _ ai.Client = (*Gemini)(nil)
