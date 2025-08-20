package storage

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type FileStorage struct {
	homeDir string
}

func NewFileStorage() *FileStorage {
	homeDir := os.Getenv("HOME")
	if homeDir == "" {
		homeDir = "/tmp"
	}
	
	memoryDir := filepath.Join(homeDir, "basic-memory")
	
	os.MkdirAll(memoryDir, 0755)
	
	return &FileStorage{
		homeDir: memoryDir,
	}
}

func (s *FileStorage) WriteFile(filePath, content string) error {
	fullPath := filepath.Join(s.homeDir, filePath)
	
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}
	
	if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}
	
	return nil
}

func (s *FileStorage) ReadFile(filePath string) (string, error) {
	fullPath := filepath.Join(s.homeDir, filePath)
	
	content, err := os.ReadFile(fullPath)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}
	
	return string(content), nil
}

func (s *FileStorage) GetFileInfo(filePath string) (os.FileInfo, error) {
	fullPath := filepath.Join(s.homeDir, filePath)
	return os.Stat(fullPath)
}

func (s *FileStorage) FindMarkdownFiles() ([]string, error) {
	var files []string
	
	err := filepath.WalkDir(s.homeDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		
		if !d.IsDir() && strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			relPath, err := filepath.Rel(s.homeDir, path)
			if err != nil {
				return err
			}
			files = append(files, relPath)
		}
		
		return nil
	})
	
	return files, err
}

func (s *FileStorage) GetHomeDir() string {
	return s.homeDir
}
