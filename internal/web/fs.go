// Lab 7: Implement a local filesystem video content service

package web

import (
	"os"
	"path/filepath"
)

// FSVideoContentService implements VideoContentService using the local filesystem.
type FSVideoContentService struct {
	ContentServiceOptions string
}

func (F FSVideoContentService) Read(videoId string, filename string) ([]byte, error) {
	filePath := filepath.Join(F.ContentServiceOptions, videoId, filename)
	return os.ReadFile(filePath)
}

func (F FSVideoContentService) Write(videoId string, filename string, data []byte) error {
	dirPath := filepath.Join(F.ContentServiceOptions, videoId)
	err := os.MkdirAll(dirPath, os.ModePerm)
	err = os.WriteFile(filepath.Join(dirPath, filename), data, 0666)
	return err
}

// Uncomment the following line to ensure FSVideoContentService implements VideoContentService
var _ VideoContentService = (*FSVideoContentService)(nil)
