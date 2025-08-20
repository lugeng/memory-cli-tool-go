package models

import (
	"time"
)

type Note struct {
	ID          string                 `json:"id"`
	Title       string                 `json:"title"`
	Content     string                 `json:"content"`
	Folder      string                 `json:"folder"`
	FilePath    string                 `json:"file_path"`
	Permalink   string                 `json:"permalink"`
	Tags        []string               `json:"tags"`
	EntityType  string                 `json:"entity_type"`
	ContentType string                 `json:"content_type"`
	Checksum    string                 `json:"checksum"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}
