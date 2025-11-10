package memory

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMemoryFileSystem_Save(t *testing.T) {
	fs := NewMemoryFileSystem()

	// Test saving a file
	content := "hello world"
	path, err := fs.Save("test.txt", strings.NewReader(content))

	require.NoError(t, err, "Failed to save file")
	assert.Equal(t, "test.txt", path, "Path should be returned as-is")

	// Verify content was saved correctly
	assert.True(t, fs.AssertSavedPath("test.txt"), "File should exist in memory")
	assert.Equal(t, content, string(fs.GetSavedData("test.txt")), "Content should match what was saved")
}

func TestMemoryFileSystem_Exist(t *testing.T) {
	fs := NewMemoryFileSystem()

	// Save a file
	_, err := fs.Save("test.txt", strings.NewReader("content"))
	require.NoError(t, err, "Failed to save file")

	// Test existing file
	exists, err := fs.Exist("test.txt")
	require.NoError(t, err, "Error checking file existence")
	assert.True(t, exists, "File should exist")

	// Test non-existing file
	exists, err = fs.Exist("nonexistent.txt")
	require.NoError(t, err, "Error checking file existence")
	assert.False(t, exists, "File should not exist")
}

func TestMemoryFileSystem_Remove(t *testing.T) {
	fs := NewMemoryFileSystem()

	// Save a file
	_, err := fs.Save("test.txt", strings.NewReader("content"))
	require.NoError(t, err, "Failed to save file")

	// Remove the file
	removed, err := fs.Remove("test.txt")
	require.NoError(t, err, "Error removing file")
	assert.True(t, removed, "File should have been removed")

	// Verify it's gone
	exists, _ := fs.Exist("test.txt")
	assert.False(t, exists, "File should not exist after removal")

	// Try removing non-existent file
	removed, err = fs.Remove("nonexistent.txt")
	require.NoError(t, err, "Error removing non-existent file")
	assert.False(t, removed, "Should not report success when removing non-existent file")
}

func TestMemoryFileSystem_Get(t *testing.T) {
	fs := NewMemoryFileSystem()

	// Save a file
	originalContent := "hello world"
	_, err := fs.Save("test.txt", strings.NewReader(originalContent))
	require.NoError(t, err, "Failed to save file")

	// Get the file
	reader, err := fs.Get("test.txt")
	require.NoError(t, err, "Error getting file")
	require.NotNil(t, reader, "Reader should not be nil")

	// Read content
	content, err := io.ReadAll(reader)
	require.NoError(t, err, "Error reading file content")
	reader.Close()

	assert.Equal(t, originalContent, string(content), "Content should match original")

	// Try getting non-existent file
	_, err = fs.Get("nonexistent.txt")
	assert.Error(t, err, "Should get error when trying to read non-existent file")
}

func TestMemoryFileSystem_ListFiles(t *testing.T) {
	fs := NewMemoryFileSystem()

	// Save some files
	files := []string{"file1.txt", "dir/file2.txt", "dir/subdir/file3.txt"}
	for _, file := range files {
		_, err := fs.Save(file, strings.NewReader("content"))
		require.NoError(t, err, "Failed to save file")
	}

	// List all files
	listedFiles := fs.ListFiles()

	// Check if we have the expected number of files
	assert.GreaterOrEqual(t, len(listedFiles), 3, "Should have at least 3 files")

	// Check all expected files are in the list
	assert.Contains(t, listedFiles, "file1.txt", "file1.txt should be in the list")
	assert.Contains(t, listedFiles, "dir/file2.txt", "dir/file2.txt should be in the list")
	assert.Contains(t, listedFiles, "dir/subdir/file3.txt", "dir/subdir/file3.txt should be in the list")
}

func TestMemoryFileSystem_SaveOverwrite(t *testing.T) {
	fs := NewMemoryFileSystem()

	// Save a file
	_, err := fs.Save("test.txt", strings.NewReader("original"))
	require.NoError(t, err)

	// Overwrite the file
	_, err = fs.Save("test.txt", strings.NewReader("updated"))
	require.NoError(t, err)

	// Verify content was updated
	reader, err := fs.Get("test.txt")
	require.NoError(t, err)

	content, err := io.ReadAll(reader)
	require.NoError(t, err)
	reader.Close()

	assert.Equal(t, "updated", string(content), "Content should be updated")
}

func TestMemoryFileSystem_DataIndependence(t *testing.T) {
	fs := NewMemoryFileSystem()

	// Create a mutable buffer
	buffer := bytes.NewBufferString("original")

	// Save the buffer content
	_, err := fs.Save("test.txt", buffer)
	require.NoError(t, err)

	// Modify the buffer after saving
	buffer.Reset()
	buffer.WriteString("modified")

	// Verify the saved content is unchanged
	reader, err := fs.Get("test.txt")
	require.NoError(t, err)

	content, err := io.ReadAll(reader)
	require.NoError(t, err)
	reader.Close()

	assert.Equal(t, "original", string(content), "Saved content should remain unchanged")

	// Get a copy of the data and verify it's independent
	savedData := fs.GetSavedData("test.txt")
	assert.NotEmpty(t, savedData, "Should get data for saved file")

	// Modify the copied data
	copyToModify := make([]byte, len(savedData))
	copy(copyToModify, savedData)
	copyToModify[0] = 'M'

	// Verify the original in the filesystem is unchanged
	reader, err = fs.Get("test.txt")
	require.NoError(t, err)

	content, err = io.ReadAll(reader)
	require.NoError(t, err)
	reader.Close()

	assert.Equal(t, "original", string(content), "Content in filesystem should remain unchanged")
}

func TestMemoryFileSystem_GetSavedData(t *testing.T) {
	fs := NewMemoryFileSystem()

	content := "test content"
	_, err := fs.Save("test.txt", strings.NewReader(content))
	require.NoError(t, err)

	// Get data using helper
	data := fs.GetSavedData("test.txt")
	assert.Equal(t, content, string(data), "GetSavedData should return correct content")

	// Get non-existent data
	data = fs.GetSavedData("nonexistent.txt")
	assert.Nil(t, data, "GetSavedData should return nil for non-existent file")
}

func TestMemoryFileSystem_AssertSavedPath(t *testing.T) {
	fs := NewMemoryFileSystem()

	_, err := fs.Save("test.txt", strings.NewReader("content"))
	require.NoError(t, err)

	// Check existing file
	assert.True(t, fs.AssertSavedPath("test.txt"), "AssertSavedPath should return true for existing file")

	// Check non-existent file
	assert.False(t, fs.AssertSavedPath("nonexistent.txt"), "AssertSavedPath should return false for non-existent file")
}
