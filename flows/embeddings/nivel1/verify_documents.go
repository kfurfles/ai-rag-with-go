package nivel1

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/kfurfles/hfa/config"
	"github.com/kfurfles/hfa/package/fs"
)

type (
	CheckOutput struct {
		Exist   bool
		Error   error
		Content []byte
	}
	Document struct {
		Exist bool
		Error error
	}
	Item struct {
		Folder string
		Errors []error
	}
	VerifyPropertyDocumentsInput struct {
		Folders []string
		Source  string
	}
	VerifyPropertyDocumentsOutput struct {
		Success []Item
		Failed  []Item
	}
)

func checkFile(fileSystem fs.BaseFileSystem, path string) CheckOutput {
	file, err := fileSystem.Get(path)

	if err != nil {
		return CheckOutput{
			Exist: false,
			Error: fmt.Errorf("failed to retrieve document from fs path %s: %v", path, err),
		}
	}

	content, err := io.ReadAll(file)
	if err != nil {
		return CheckOutput{
			Exist: true,
			Error: fmt.Errorf("failed to read document content: %v", err),
		}
	}

	return CheckOutput{
		Exist:   true,
		Content: content,
		Error:   nil,
	}
}

func checkType(fileSystem fs.BaseFileSystem, folder string, extension string) Document {
	if extension == "txt" || extension == "html" {
		path := fmt.Sprintf("%s/content.%s", folder, extension)
		result := checkFile(fileSystem, path)
		return Document{
			Exist: result.Exist,
			Error: result.Error,
		}
	}

	path := fmt.Sprintf(config.JsonContentFileTemplate, folder)
	doc := checkFile(fileSystem, path)

	if doc.Error != nil {
		return Document{
			Exist: false,
			Error: fmt.Errorf("failed to retrieve document from fs path %s: %v", path, doc.Error),
		}
	}

	var property config.Property
	if err := json.Unmarshal(doc.Content, &property); err != nil {
		return Document{
			Exist: true,
			Error: fmt.Errorf("failed to parse document data for embedding: %v", err),
		}
	}

	return Document{
		Exist: true,
		Error: nil,
	}

}

func (a *Activity) VerifyPropertyDocuments(input VerifyPropertyDocumentsInput) (VerifyPropertyDocumentsOutput, error) {
	fileSystem := a.getFsBySource(input.Source)

	if fileSystem == nil {
		message := fmt.Sprintf("failed to create by source %s", input.Source)
		return VerifyPropertyDocumentsOutput{}, errors.New(message)
	}

	output := VerifyPropertyDocumentsOutput{
		Failed:  make([]Item, 0),
		Success: make([]Item, 0),
	}

	for _, folder := range input.Folders {

		data := checkType(fileSystem, folder, "json")
		text := checkType(fileSystem, folder, "txt")
		html := checkType(fileSystem, folder, "html")
		element := Item{
			Folder: folder,
			Errors: make([]error, 0),
		}

		if data.Error != nil {
			element.Errors = append(element.Errors, data.Error)
		}

		if text.Error != nil {
			element.Errors = append(element.Errors, text.Error)
		}

		if html.Error != nil {
			element.Errors = append(element.Errors, html.Error)
		}

		if len(element.Errors) > 0 {
			output.Failed = append(output.Failed, element)
			continue
		}

		output.Success = append(output.Success, element)
	}

	return output, nil
}
