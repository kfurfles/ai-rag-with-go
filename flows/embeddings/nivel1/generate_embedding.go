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
	GenerateEmbeddingInput struct {
		Template   string
		Collection string
	}
)

func (a *Activity) GenerateByFileEmbeddings(ctx context.Context, input GenerateEmbeddingsTemplateInput) error {
	points := make([]*q.PointStruct, len(input.Folders))
	textContent := make([]string, len(input.Folders))
	fs := a.getFsBySource(input.Source)

	for i, folder := range input.Folders {
		// 1. Sempre ler o JSON para extrair os metadados
		jsonPath := fmt.Sprintf(config.JsonContentFileTemplate, folder)
		jsonFile, err := fs.Get(jsonPath)
		if err != nil {
			return err
		}

		jsonContent, err := io.ReadAll(jsonFile)
		if err != nil {
			return err
		}

		var property config.Property
		if err := json.Unmarshal(jsonContent, &property); err != nil {
			return err
		}

		// 2. Ler o arquivo específico do template para gerar embedding
		templatePath := fmt.Sprintf(input.Template, folder)
		templateFile, err := fs.Get(templatePath)
		if err != nil {
			return err
		}

		templateContent, err := io.ReadAll(templateFile)
		if err != nil {
			return err
		}

		// 3. Usar o conteúdo do template para embedding
		textContent[i] = string(templateContent)
		ContentId := helpers.GenerateUUIDbyText(templatePath).String()

		// 4. Criar record com metadados do JSON
		points[i] = generateSimpleRecord(property, ContentId)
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
		CollectionName: input.CollectionName,
		Wait:           &wait,
		Points:         points,
	})

	if err != nil {
		log.Fatal("Could not upsert points: %v", err)
	}

	log.Info("Upsert", len(points))

	return nil
}
