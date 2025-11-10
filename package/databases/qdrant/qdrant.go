package qdrant

import (
	"context"

	"github.com/kfurfles/hfa/config"
	"github.com/kfurfles/hfa/package/log"
	q "github.com/qdrant/go-client/qdrant"
)

func NewQdrantClient(ctx context.Context, cfg config.QdrantClientConfig) (*q.Client, error) {
	client, err := q.NewClient(&q.Config{
		Host:   cfg.Address,
		Port:   cfg.Port,
		APIKey: cfg.Api,
	})

	if err != nil {
		return nil, err
	}

	healthCheckResult, err := client.HealthCheck(ctx)
	if err != nil {
		log.Fatal("Could not get health: %v", err)
	}
	log.Info("Qdrant version: %s", healthCheckResult.GetVersion())

	return client, nil
}
