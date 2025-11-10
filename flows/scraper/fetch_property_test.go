package scraper

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kfurfles/hfa/config"
	"github.com/kfurfles/hfa/package/fs/memory"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

// MockFileSystem é uma implementação mock da interface BaseFileSystem

func TestFetchProperty(t *testing.T) {
	mockHTML := `
	<html>
		<body>
			<div class="page">
				<div class="page-detail open">
					<div class="batch-type">Judicial</div>
					<h1>Casa com 150m² em São Paulo</h1>
					<div class="price">
						<div class="value">R$ 500.000,00</div>
					</div>
					<div class="summary-info">
						<div class="instance">
							<div class="instance-date">01/01/2023 às 14:30</div>
							<div class="card-instance-value">R$ 450.000,00</div>
						</div>
						<div class="instance">
							<div class="instance-date">02/01/2023 às 15:30</div>
							<div class="card-instance-value">R$ 480.000,00</div>
						</div>
					</div>
					<div class="page">
						<div class="owl-carousel">
							<img src="https://placehold.co/600x400/png?text=photo1" />
							<img src="https://placehold.co/600x400/png?text=photo2" />
							<img src="https://placehold.co/600x400/png?text=photo3" />
							<img src="https://placehold.co/600x400/png?text=photo1" />
							<img src="https://placehold.co/600x400/png?text=photo2" />
						</div>
						<div class="main-info">
							<div class="row">
								<div class="item">Imóvel Desocupado</div>
							</div>
						</div>
					</div>
					<div class="locality item">
						<div class="value">São Paulo - SP</div>
					</div>
				</div>
			</div>
		</body>
	</html>
	`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(mockHTML))
	}))
	defer server.Close()

	// Criar mock do filesystem
	memFS := memory.NewMemoryFileSystem()

	// Criar activity de teste com mock filesystem
	activity := &Activity{
		Ctx: context.Background(),
		FS:  memFS,
	}

	// Testar método FetchProperty
	input := FetchPropertyInput{
		Url: server.URL,
	}

	output, err := activity.FetchProperty(context.Background(), input)

	// Verificar resultados
	assert.NoError(t, err)
	assert.NotNil(t, output)

	// verificar page info
	assert.Contains(t, output.TextContent, "Judicial\nCasa com 150m² em São Paulo")
	assert.Contains(t, output.HTML, "<div class=\"batch-type\">Judicial</div><h1>Casa com 150m² em São Paulo</h1>")

	// Verificar detalhes da propriedade
	// Source will be from config, so we just check it's not empty
	assert.NotEmpty(t, output.Data.Meta.Source)
	assert.Equal(t, server.URL, output.Data.Meta.SourceURL)
	assert.Equal(t, config.PropertyHouse, output.Data.Type)
	assert.Equal(t, config.AuctionJudicial, output.Data.Auction)
	assert.Equal(t, config.BiddingOpen, output.Data.BiddingStatus)
	assert.Equal(t, 150, output.Data.Area.SquareMeters)
	assert.Equal(t, 3, len(output.Data.Images))

	// Verificar valores monetários
	expectedAmount, _ := decimal.NewFromString("500000.00")
	assert.Equal(t, config.BRL, output.Data.StartingPrice.Currency)
	assert.True(t, expectedAmount.Equal(output.Data.StartingPrice.Amount))

	// Verificar lances
	assert.Len(t, output.Data.Bids, 2)

	// Primeiro lance
	firstBidDate, _ := time.Parse("02/01/2006 15:04", "01/01/2023 14:30")
	firstBidAmount, _ := decimal.NewFromString("450000.00")
	assert.Equal(t, firstBidDate, output.Data.Bids[0].Date)
	assert.True(t, firstBidAmount.Equal(output.Data.Bids[0].Value.Amount))

	// Segundo lance
	secondBidDate, _ := time.Parse("02/01/2006 15:04", "02/01/2023 15:30")
	secondBidAmount, _ := decimal.NewFromString("480000.00")
	assert.Equal(t, secondBidDate, output.Data.Bids[1].Date)
	assert.True(t, secondBidAmount.Equal(output.Data.Bids[1].Value.Amount))

	// Verificar status de ocupação e localização
	assert.Equal(t, config.OccupancyVacant, output.Data.OccupancyStatus)
	assert.Equal(t, "São Paulo - SP", output.Data.Location)
}
