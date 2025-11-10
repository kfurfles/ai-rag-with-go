package config

import (
	"time"

	"github.com/shopspring/decimal"
)

type CurrencyCode string

const (
	BRL             CurrencyCode = "BRL"
	USD             CurrencyCode = "USD"
	EUR             CurrencyCode = "EUR"
	UnknownCurrency CurrencyCode = "unknown"
)

type OccupancyStatus string

const (
	OccupancyOccupied          OccupancyStatus = "occupied"
	OccupancyVacant            OccupancyStatus = "vacant"
	OccupancyPartiallyOccupied OccupancyStatus = "partially_occupied"
	OccupancyUnknown           OccupancyStatus = "unknown"
)

type AuctionType string

const (
	AuctionJudicial       AuctionType = "judicial"
	AuctionExtrajudicial  AuctionType = "extrajudicial"
	AuctionConventional   AuctionType = "conventional"
	AuctionAdministrative AuctionType = "administrative"
	AuctionUnknown        AuctionType = "unknown"
)

type PropertyType string

const (
	PropertyHouse   PropertyType = "house"
	PropertyUnknown PropertyType = "unknown"
)

type BiddingStatus string

const (
	BiddingOpen    BiddingStatus = "open"
	BiddingWaiting BiddingStatus = "waiting"
	BiddingClosed  BiddingStatus = "closed"
	BiddingUnknown BiddingStatus = "unknown"
)

type Money struct {
	Currency CurrencyCode    `json:"currency"`
	Amount   decimal.Decimal `json:"amount"`
}

type ScraperMeta struct {
	Source     string    `json:"source"`
	SourceHash string    `json:"source_hash"`
	SourceURL  string    `json:"source_url"`
	ScrapedAt  time.Time `json:"scraped_at"`
}

type Location struct {
	City         string `json:"city"`
	State        string `json:"state"`
	Neighborhood string `json:"neighborhood"`
}

type Area struct {
	SquareMeters int `json:"square_meters"`
}

type BidRecord struct {
	Date  time.Time `json:"date"`
	Value Money     `json:"value"`
}

type Property struct {
	ID              string          `json:"id"`
	Meta            ScraperMeta     `json:"meta"`
	Type            PropertyType    `json:"type"`
	Auction         AuctionType     `json:"auction"`
	BiddingStatus   BiddingStatus   `json:"bidding_status"`
	Area            Area            `json:"area"`
	StartingPrice   Money           `json:"starting_price,omitempty"`
	Bids            []BidRecord     `json:"bids"`
	OccupancyStatus OccupancyStatus `json:"occupancy_status"`
	Location        string          `json:"location"`
	Images          []string        `json:"images"`
}
