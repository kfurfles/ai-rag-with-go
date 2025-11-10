package nivel1

import (
	"context"
	"fmt"
	"io"

	"github.com/kfurfles/hfa/package/log"
	q "github.com/qdrant/go-client/qdrant"
)

func (a *Activity) GenerateHtmlEmbeddings(ctx context.Context, input GenerateEmbeddingsInput) error {
	points := make([]*q.PointStruct, len(input.Folders))
	textContent := make([]string, len(input.Folders))
	fs := a.getFsBySource(input.Source)

	for i, folder := range input.Folders {
		// Ler arquivo content.html
		file, err := fs.Get(fmt.Sprintf("%s/content.html", folder))
		if err != nil {
			return err
		}

		c, err := io.ReadAll(file)
		if err != nil {
			return err
		}

		textContent[i] = string(c)

		// Criar record simples com metadata básico
		points[i] = &q.PointStruct{
			Id:      q.NewIDNum(uint64(i)), // TODO: Usar ID adequado
			Vectors: q.NewVectors(),
			Payload: q.NewValueMap(map[string]any{
				"folder":       folder,
				"source":       input.Source,
				"content_type": "html",
			}),
		}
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
		CollectionName: CollectionHtml,
		Wait:           &wait,
		Points:         points,
	})

	if err != nil {
		log.Fatal("Could not upsert html points: %v", err)
	}

	log.Info("HTML Upsert", len(points))

	return nil
}
