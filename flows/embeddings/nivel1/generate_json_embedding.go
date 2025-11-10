package nivel1

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/kfurfles/hfa/config"
	"github.com/kfurfles/hfa/package/helpers"
	"github.com/kfurfles/hfa/package/log"
	q "github.com/qdrant/go-client/qdrant"
)

type (
	GenerateEmbeddingsInput struct {
		Folders []string
		Source  string
	}
	GenerateEmbeddingsTemplateInput struct {
		Folders        []string
		Source         string
		Template       string
		CollectionName string
	}
	EmbeddingsItem struct {
		Text     string
		Property config.Property
		Pointer  *q.PointStruct
	}
)

func (a *Activity) GenerateJsonEmbeddings(ctx context.Context, input GenerateEmbeddingsInput) error {
	points := make([]*q.PointStruct, len(input.Folders))
	textContent := make([]string, len(input.Folders))
	fs := a.getFsBySource(input.Source)

	for i, folder := range input.Folders {

		path := fmt.Sprintf(config.JsonContentFileTemplate, folder)
		file, err := fs.Get(path)
		if err != nil {
			return err
		}

		c, err := io.ReadAll(file)

		if err != nil {
			return err
		}

		var property config.Property

		if err := json.Unmarshal(c, &property); err != nil {
			return err
		}

		textContent[i] = string(c)
		JsonContentId := helpers.GenerateUUIDbyText(path).String()
		points[i] = generateSimpleRecord(property, JsonContentId)
	}

	embeddings, err := a.AIClient.GenerateEmbeddings(textContent)

	if err != nil {
		return err
	}

	for i, embed := range embeddings {
		points[i].Vectors = q.NewVectors(embed...)
	}

	wait := true
	_, err = a.QClient.Upsert(ctx, &q.UpsertPoints{
		CollectionName: CollectionJson,
		Wait:           &wait,
		Points:         points,
	})

	if err != nil {
		log.Fatal("Could not upsert points: %v", err)
	}

	log.Info("Upsert", len(points))

	return nil
}
