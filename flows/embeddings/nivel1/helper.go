package nivel1

import (
	"fmt"
	"time"

	"github.com/kfurfles/hfa/config"
	q "github.com/qdrant/go-client/qdrant"
)

func generateSimpleRecord(property config.Property, ID string) *q.PointStruct {
	payload := map[string]any{
		// Identificação
		"parent_id":  property.ID,
		"source":     property.Meta.Source,
		"source_url": property.Meta.SourceURL,
		"scraped_at": property.Meta.ScrapedAt.Format(time.RFC3339),

		// Tipo e Status
		"type":             string(property.Type),
		"auction":          string(property.Auction),
		"bidding_status":   string(property.BiddingStatus),
		"occupancy_status": string(property.OccupancyStatus),

		// Localização
		"location": property.Location,

		// Área
		"area_square_meters": property.Area.SquareMeters,

		// Preço Inicial
		"starting_price_currency":       string(property.StartingPrice.Currency),
		"starting_price_amount":         property.StartingPrice.Amount.String(),
		"starting_price_amount_numeric": property.StartingPrice.Amount.InexactFloat64(),

		// Lances
		"bids_count":   len(property.Bids),
		"images_count": len(property.Images),
	}

	for i, bid := range property.Bids {
		payload[fmt.Sprintf("bid_%d_value", i)] = bid.Value.Amount.String()
		payload[fmt.Sprintf("bid_%d_currency", i)] = string(bid.Value.Currency)
		payload[fmt.Sprintf("bid_%d_date", i)] = bid.Date.Format(time.RFC3339)
	}

	for i, img := range property.Images {
		payload[fmt.Sprintf("image_%d", i)] = img
	}

	return &q.PointStruct{
		Id:      q.NewIDUUID(ID),
		Vectors: q.NewVectors(),
		Payload: q.NewValueMap(payload),
	}
}
