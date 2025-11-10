package scraper

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/kfurfles/hfa/config"
	"github.com/kfurfles/hfa/package/fs/memory"
	"github.com/stretchr/testify/assert"
)

func TestSaveWithMemoryFS(t *testing.T) {
	memFS := memory.NewMemoryFileSystem()
	ctx := context.Background()

	activity := &Activity{
		Ctx: ctx,
		FS:  memFS,
	}

	var property config.Property
	inputProperty := `{
	  "meta": {
		"source": "test-source",
		"source_url": "https://example.com/test-property",
		"scraped_at": "2025-10-27T16:22:54.532771-03:00"
	  },
	  "type": "house"
	}`
	err := json.Unmarshal([]byte(inputProperty), &property)
	if err != nil {
		t.Fatalf("Failed to unmarshal property: %v", err)
	}

	htmlContent := "<html><body>Test HTML Content</body></html>"
	textContent := "Test plain text content"

	// Call the Save method
	result, err := activity.Save(ctx, SaveInput{
		Data:        property,
		HTMLContent: htmlContent,
		TextContent: textContent,
	})
	if err != nil {
		t.Fatalf("Failed to save content: %v", err)
	}

	expectedFolder := "vLK7Rga2BC"
	assert.Equal(t, expectedFolder, result.Folder, "Folder name should match expected hash")

	// Check expected file paths
	dataPath := expectedFolder + "/data.json"
	htmlPath := expectedFolder + "/html.txt"
	contentPath := expectedFolder + "/content.txt"

	// Verify all three files exist
	assert.True(t, memFS.AssertSavedPath(dataPath), "Data file should exist")
	assert.True(t, memFS.AssertSavedPath(htmlPath), "HTML file should exist")
	assert.True(t, memFS.AssertSavedPath(contentPath), "Content file should exist")

	// Verify content of HTML and text files
	assert.Equal(t, htmlContent, string(memFS.GetSavedData(htmlPath)), "HTML content should match")
	assert.Equal(t, textContent, string(memFS.GetSavedData(contentPath)), "Text content should match")

	// Verify paths in result
	assert.Equal(t, dataPath, result.DataPath, "Data path should match")
	assert.Equal(t, htmlPath, result.HTMLPath, "HTML path should match")
	assert.Equal(t, contentPath, result.TextContentPath, "Content path should match")
}
