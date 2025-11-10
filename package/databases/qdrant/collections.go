package qdrant

import (
	"context"
	"fmt"

	q "github.com/qdrant/go-client/qdrant"
)

func CreateCollection(ctx context.Context, client *q.Client, collectionName string, size uint64) error {
	collections, err := client.ListCollections(ctx)

	if err != nil {
		return err
	}

	for _, col := range collections {
		if col == collectionName {
			fmt.Printf("Collection %s already exist\n", collectionName)
			return nil
		}
	}

	return client.CreateCollection(ctx, &q.CreateCollection{
		CollectionName: collectionName,
		VectorsConfig: q.NewVectorsConfig(&q.VectorParams{
			Size:     size,
			Distance: q.Distance_Cosine,
		}),
	})
}
