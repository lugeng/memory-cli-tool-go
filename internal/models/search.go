package models

import (
	"time"
)

type SearchResult struct {
	Title      string                 `json:"title"`
	Type       string                 `json:"type"`
	Score      float64                `json:"score"`
	Entity     string                 `json:"entity"`
	Permalink  string                 `json:"permalink"`
	Content    string                 `json:"content"`
	FilePath   string                 `json:"file_path"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
	Category   string                 `json:"category,omitempty"`
	FromEntity string                 `json:"from_entity,omitempty"`
	CreatedAt  *time.Time             `json:"created_at,omitempty"`
}

type SearchResponse struct {
	Results     []SearchResult `json:"results"`
	CurrentPage int            `json:"current_page"`
	PageSize    int            `json:"page_size"`
	TotalCount  int            `json:"total_count,omitempty"`
}

type SearchType string

const (
	SearchTypeText          SearchType = "text"
	SearchTypeTitle         SearchType = "title"
	SearchTypePermalink     SearchType = "permalink"
	SearchTypePermalinkMatch SearchType = "permalink_match"
)
