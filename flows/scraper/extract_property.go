package scraper

import (
	"context"
	"fmt"

	"github.com/kfurfles/hfa/config"
)

type (
	ExtractPropertyByUrlInput struct {
		Url string
	}
	ExtractPropertyByUrlOutput struct {
		Folder string
	}
)

func (a *Activity) ExtractPropertyByUrl(ctx context.Context, input ExtractPropertyByUrlInput) (*ExtractPropertyByUrlOutput, error) {
	baseFolderPath := generatePropertyID(input.Url)

	// TODO: melhorar isso aqui, para não ficar hardcoded
	dataPath := fmt.Sprintf(config.JsonContentFileTemplate, baseFolderPath)
	htmlPath := fmt.Sprintf(config.HTMLContentFileTemplate, baseFolderPath)
	contentPath := fmt.Sprintf(config.TextContentFileTemplate, baseFolderPath)

	dataExist, _ := a.FS.Exist(dataPath)
	htmlExist, _ := a.FS.Exist(htmlPath)
	contentExist, _ := a.FS.Exist(contentPath)

	if dataExist && htmlExist && contentExist {
		return &ExtractPropertyByUrlOutput{
			Folder: baseFolderPath,
		}, nil
	}

	fetchOutput, err := a.FetchProperty(ctx, FetchPropertyInput{
		Url: input.Url,
	})

	if err != nil {
		return nil, err
	}

	saveOutput, err := a.Save(ctx, SaveInput{
		Data:        fetchOutput.Data,
		HTMLContent: fetchOutput.HTML,
		TextContent: fetchOutput.TextContent,
	})
	if err != nil {
		return nil, err
	}

	return &ExtractPropertyByUrlOutput{
		Folder: saveOutput.Folder,
	}, nil
}
