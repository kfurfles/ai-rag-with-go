package scraper

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/kfurfles/hfa/config"
)

type (
	SaveInput struct {
		Data        config.Property
		HTMLContent string
		TextContent string
	}
	SaveOutput struct {
		Folder          string
		DataPath        string
		HTMLPath        string
		TextContentPath string
	}
)

func (a *Activity) Save(_ context.Context, input SaveInput) (*SaveOutput, error) {
	data, err := json.Marshal(input.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal property: %w", err)
	}
	reader := bytes.NewReader(data)
	baseFolderPath := fmt.Sprintf("%s/%s", input.Data.Meta.ScrapedAt.Format("02-01-2006"), input.Data.Meta.SourceHash)

	dataPath := fmt.Sprintf(config.JsonContentFileTemplate, baseFolderPath)
	htmlPath := fmt.Sprintf(config.HTMLContentFileTemplate, baseFolderPath)
	contentPath := fmt.Sprintf(config.TextContentFileTemplate, baseFolderPath)

	savedDataPath, err := a.FS.Save(dataPath, reader)
	if err != nil {
		return nil, fmt.Errorf("failed to save json data property: %w", err)
	}

	savedHtmlPath, err := a.FS.Save(htmlPath, strings.NewReader(input.HTMLContent))
	if err != nil {
		a.FS.Remove(dataPath)
		return nil, fmt.Errorf("failed to save raw html: %w", err)
	}

	savedTextContentPath, err := a.FS.Save(contentPath, strings.NewReader(input.TextContent))
	if err != nil {
		a.FS.Remove(dataPath)
		a.FS.Remove(htmlPath)
		return nil, fmt.Errorf("failed to save text html content: %w", err)
	}

	return &SaveOutput{
		Folder:          baseFolderPath,
		DataPath:        savedDataPath,
		HTMLPath:        savedHtmlPath,
		TextContentPath: savedTextContentPath,
	}, nil
}
