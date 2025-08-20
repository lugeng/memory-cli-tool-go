package services

import (
	"crypto/md5"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"memory-cli-tool/internal/models"
	"memory-cli-tool/internal/storage"
	"memory-cli-tool/internal/utils"
)

type NoteService struct {
	storage *storage.FileStorage
}

func NewNoteService() *NoteService {
	return &NoteService{
		storage: storage.NewFileStorage(),
	}
}

func (ns *NoteService) WriteNote(title, content, folder string, tags []string) (string, error) {
	note := &models.Note{
		ID:          utils.GenerateID(),
		Title:       title,
		Content:     content,
		Folder:      folder,
		Tags:        tags,
		EntityType:  "note",
		ContentType: "text",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	fileName := fmt.Sprintf("%s.md", title)
	if folder != "" {
		note.FilePath = filepath.Join(folder, fileName)
		note.Permalink = utils.GeneratePermalink(filepath.Join(folder, title))
	} else {
		note.FilePath = fileName
		note.Permalink = utils.GeneratePermalink(title)
	}

	note.Checksum = fmt.Sprintf("%x", md5.Sum([]byte(content)))

	markdownContent := ns.createMarkdownContent(note)

	if err := ns.storage.WriteFile(note.FilePath, markdownContent); err != nil {
		return "", fmt.Errorf("failed to write note: %w", err)
	}

	result := fmt.Sprintf("# Created: %s\n\nThe note is ready and has been indexed for search.", note.FilePath)
	return result, nil
}

func (ns *NoteService) ReadNote(identifier string, page, pageSize int) (string, error) {
	filePath := ns.findNoteFile(identifier)
	if filePath == "" {
		return "", fmt.Errorf("note not found: %s", identifier)
	}

	content, err := ns.storage.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read note: %w", err)
	}

	return content, nil
}

func (ns *NoteService) createMarkdownContent(note *models.Note) string {
	var builder strings.Builder

	builder.WriteString("---\n")
	builder.WriteString(fmt.Sprintf("title: %s\n", note.Title))
	builder.WriteString("type: note\n")
	builder.WriteString(fmt.Sprintf("permalink: %s\n", note.Permalink))
	if len(note.Tags) > 0 {
		builder.WriteString("tags:\n")
		for _, tag := range note.Tags {
			builder.WriteString(fmt.Sprintf("- %s\n", tag))
		}
	}
	builder.WriteString("---\n\n")

	builder.WriteString(note.Content)

	return builder.String()
}

func (ns *NoteService) findNoteFile(identifier string) string {
	possiblePaths := []string{
		identifier,
		identifier + ".md",
		filepath.Join("docs", identifier+".md"),
		filepath.Join("notes", identifier+".md"),
		filepath.Join("meetings", identifier+".md"),
		filepath.Join("projects", identifier+".md"),
	}

	homeDir := ns.storage.GetHomeDir()
	for _, path := range possiblePaths {
		fullPath := filepath.Join(homeDir, path)
		if _, err := os.Stat(fullPath); err == nil {
			return path
		}
	}

	return ""
}
