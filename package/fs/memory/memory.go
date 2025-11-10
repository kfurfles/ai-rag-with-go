package memory

import (
	"bytes"
	"errors"
	"io"
	"sync"

	"github.com/kfurfles/hfa/package/fs"
)

type FileSystem struct {
	mu    sync.RWMutex
	files map[string][]byte
}

func NewMemoryFileSystem() *FileSystem {
	return &FileSystem{
		files: make(map[string][]byte),
	}
}

func (m *FileSystem) Save(path string, data io.Reader) (string, error) {
	if data == nil {
		return "", errors.New("nil data provided")
	}

	content, err := io.ReadAll(data)
	if err != nil {
		return "", err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.files[path] = content
	return path, nil
}

func (m *FileSystem) Exist(path string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	_, exists := m.files[path]
	return exists, nil
}

func (m *FileSystem) Remove(path string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.files[path]; exists {
		delete(m.files, path)
		return true, nil
	}
	return false, nil
}

func (m *FileSystem) Get(path string) (io.ReadCloser, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if content, exists := m.files[path]; exists {
		return io.NopCloser(bytes.NewReader(content)), nil
	}
	return nil, errors.New("file not found")
}

func (m *FileSystem) ListFiles() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var files []string
	for file := range m.files {
		files = append(files, file)
	}
	return files
}

// GetSavedData retorna o conteúdo de um arquivo específico
func (m *FileSystem) GetSavedData(path string) []byte {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if data, exists := m.files[path]; exists {
		return data
	}
	return nil
}

// AssertSavedPath verifica se um arquivo foi salvo no caminho especificado
func (m *FileSystem) AssertSavedPath(path string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	_, exists := m.files[path]
	return exists
}

var _ fs.BaseFileSystem = (*FileSystem)(nil)
