package models

import (
	"time"
)

type ContextResult struct {
	PrimaryResult  *SearchResult   `json:"primary_result,omitempty"`
	Observations   []SearchResult  `json:"observations"`
	RelatedResults []SearchResult  `json:"related_results"`
}

type ContextMetadata struct {
	URI               string    `json:"uri"`
	Depth             int       `json:"depth"`
	Timeframe         string    `json:"timeframe"`
	GeneratedAt       time.Time `json:"generated_at"`
	PrimaryCount      int       `json:"primary_count"`
	RelatedCount      int       `json:"related_count"`
	TotalResults      int       `json:"total_results"`
	TotalRelations    int       `json:"total_relations"`
	TotalObservations int       `json:"total_observations"`
}

type ContextResponse struct {
	Results  []ContextResult `json:"results"`
	Metadata ContextMetadata `json:"metadata"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

type ActivityResponse struct {
	Results  []ContextResult `json:"results"`
	Metadata ContextMetadata `json:"metadata"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}
