package services

import (
	"fmt"
	"strings"
	"time"

	"memory-cli-tool/internal/models"
	"memory-cli-tool/internal/utils"
)

type ContextService struct {
	searchService *SearchService
}

func NewContextService() *ContextService {
	return &ContextService{
		searchService: NewSearchService(),
	}
}

func (cs *ContextService) BuildContext(uri string, depth int, timeframe string, page, pageSize, maxRelated int) (*models.ContextResponse, error) {
	identifier := strings.TrimPrefix(uri, "memory://")
	
	var since *time.Time
	if timeframe != "" {
		parsed, err := utils.ParseTimeframe(timeframe)
		if err == nil {
			since = &parsed
		}
	}

	searchResults, err := cs.searchService.SearchNotes(identifier, "permalink", "", 1, 1)
	if err != nil {
		return nil, fmt.Errorf("failed to search for entity: %w", err)
	}

	var results []models.ContextResult
	var primaryCount, relatedCount, totalObservations int

	if len(searchResults.Results) > 0 {
		primaryResult := searchResults.Results[0]
		
		contextResult := models.ContextResult{
			PrimaryResult:  &primaryResult,
			Observations:   []models.SearchResult{},
			RelatedResults: []models.SearchResult{},
		}

		if primaryResult.Content != "" {
			observation := models.SearchResult{
				Title:     fmt.Sprintf("note: %s", strings.Join(cs.extractTags(primaryResult.Content), " ")),
				Type:      "observation",
				Score:     primaryResult.Score,
				Entity:    primaryResult.Entity,
				Permalink: fmt.Sprintf("%s/observations/note/%s", primaryResult.Permalink, utils.GeneratePermalink(primaryResult.Title)),
				Content:   cs.extractTags(primaryResult.Content)[0],
				FilePath:  primaryResult.FilePath,
				Metadata: map[string]interface{}{
					"tags": cs.extractTags(primaryResult.Content),
				},
				Category:   "note",
				FromEntity: primaryResult.Entity,
			}
			contextResult.Observations = append(contextResult.Observations, observation)
			totalObservations++
		}

		results = append(results, contextResult)
		primaryCount = 1
	}

	metadata := models.ContextMetadata{
		URI:               identifier,
		Depth:             depth,
		Timeframe:         cs.formatTimeframe(since),
		GeneratedAt:       time.Now(),
		PrimaryCount:      primaryCount,
		RelatedCount:      relatedCount,
		TotalResults:      len(results),
		TotalRelations:    0,
		TotalObservations: totalObservations,
	}

	return &models.ContextResponse{
		Results:  results,
		Metadata: metadata,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (cs *ContextService) extractTags(content string) []string {
	var tags []string
	lines := strings.Split(content, "\n")
	
	for _, line := range lines {
		if strings.Contains(line, "#") {
			words := strings.Fields(line)
			for _, word := range words {
				if strings.HasPrefix(word, "#") {
					tag := strings.TrimPrefix(word, "#")
					if tag != "" {
						tags = append(tags, tag)
					}
				}
			}
		}
	}
	
	if len(tags) == 0 {
		tags = append(tags, "note")
	}
	
	return tags
}

func (cs *ContextService) formatTimeframe(since *time.Time) string {
	if since == nil {
		return ""
	}
	return since.Format(time.RFC3339)
}
