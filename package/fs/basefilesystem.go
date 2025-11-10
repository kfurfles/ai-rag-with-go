package fs

import "io"

type BaseFileSystem interface {
	Save(path string, data io.Reader) (string, error)
	Exist(path string) (bool, error)
	Remove(path string) (bool, error)
	Get(path string) (io.ReadCloser, error)
}
