package tools

import (
	"context"
	"fmt"
	"math"

	"github.com/kfurfles/hfa/config"
	env "github.com/kfurfles/hfa/config"
	"github.com/kfurfles/hfa/flows/scraper"
	"github.com/kfurfles/hfa/package/ai/gemini"
	"github.com/spf13/cobra"
	"google.golang.org/genai"
)

func formatPropertyForEmbedding(property config.Property) string {
	// Extract nested fields safely
	area := property.Area
	startingPrice := property.StartingPrice

	// Handle optional arrays
	bidsText := ""
	if len(property.Bids) > 0 {
		latestBid := property.Bids[0]
		latestBidValue := latestBid.Value
		bidsText = fmt.Sprintf("Latest bid: %s %s on %s",
			latestBidValue.Amount,
			latestBidValue.Currency,
			latestBid.Date)
	}

	// Create template with logical grouping
	template := `
		Property Type: %s
		Location: %s
		Area: %d square meters
		Price Information:
		- Starting Price: %s %s
		- %s
		Auction Details:
		- Auction Type: %s
		- Bidding Status: %s
		- Occupancy Status: %s
	`

	// Fill template with data
	formattedText := fmt.Sprintf(
		template,
		property.Type,
		property.Location,
		area.SquareMeters,
		startingPrice.Amount, startingPrice.Currency,
		bidsText,
		property.Auction,
		property.BiddingStatus,
		property.OccupancyStatus,
	)

	return formattedText
}

func getProperty(ctx context.Context, url string) *scraper.FetchPropertyOutput {
	act := scraper.NewActivity(ctx)
	property, err := act.FetchProperty(ctx, scraper.FetchPropertyInput{
		Url: url,
	})

	if err != nil {
		panic(err)
	}

	return &scraper.FetchPropertyOutput{
		Data:        property.Data,
		TextContent: property.TextContent,
		HTML:        property.HTML,
	}
}

func cosineSimilarity(a, b []float32) (float64, error) {
	if len(a) != len(b) {
		return 0, fmt.Errorf("vectors must have the same length")
	}

	var dotProduct, aMagnitude, bMagnitude float64
	for i := 0; i < len(a); i++ {
		dotProduct += float64(a[i] * b[i])
		aMagnitude += float64(a[i] * a[i])
		bMagnitude += float64(b[i] * b[i])
	}

	if aMagnitude == 0 || bMagnitude == 0 {
		return 0, nil
	}

	return dotProduct / (math.Sqrt(aMagnitude) * math.Sqrt(bMagnitude)), nil
}

func templ(p config.Property) string {
	return fmt.Sprintf("ID: %s | Endereço: %s | Metros Q: %d | Valor: %s", p.ID, p.Location, p.Area.SquareMeters, p.StartingPrice.Amount)
}

func getEmbeddings(ctx context.Context, properties []config.Property) ([]string, error) {
	g, err := gemini.NewGeminiClient(ctx, env.GEMINI_API)
	if err != nil {
		return nil, fmt.Errorf("failed to create gemini client: %v", err)
	}

	contents := []*genai.Content{}
	for _, p := range properties {
		template := formatPropertyForEmbedding(p)
		contents = append(contents, genai.NewContentFromText(template, genai.RoleUser))
	}

	result, _ := g.Client.Models.EmbedContent(ctx,
		"gemini-embedding-001",
		contents,
		&genai.EmbedContentConfig{
			TaskType: "SEMANTIC_SIMILARITY",
		},
	)

	embeddings := result.Embeddings

	output := []string{}
	for i := 0; i < len(properties); i++ {
		for j := i + 1; j < len(properties); j++ {
			similarity, _ := cosineSimilarity(embeddings[i].Values, embeddings[j].Values)

			result := fmt.Sprintf("Similarity between '%s' and '%s': %.4f\n", templ(properties[i]), templ(properties[j]), similarity)
			output = append(output, result)
		}
	}

	return output, nil
}

func newCosineSimilarityCommand() *cobra.Command {
	var urls []string

	cmd := &cobra.Command{
		Use:   "similarity",
		Short: "Get cosine similarity from embeddings",
		Long:  `Calculate cosine similarity between property embeddings. Provide URLs as flags.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			if len(urls) < 2 {
				return fmt.Errorf("at least 2 URLs are required for similarity comparison")
			}

			properties := []config.Property{}

			for _, link := range urls {
				output := getProperty(ctx, link)
				properties = append(properties, output.Data)
			}

			result, err := getEmbeddings(ctx, properties)
			if err != nil {
				return fmt.Errorf("failed to calculate embeddings: %w", err)
			}

			fmt.Println(result)
			return nil
		},
	}

	cmd.Flags().StringSliceVar(&urls, "urls", []string{}, "List of property URLs to compare (requires at least 2)")
	cmd.MarkFlagRequired("urls")

	return cmd
}
