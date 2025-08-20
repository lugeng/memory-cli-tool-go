package services

import (
	"fmt"
	"time"

	"memory-cli-tool/internal/models"
	"memory-cli-tool/internal/utils"
)

type ActivityService struct {
	searchService *SearchService
}

func NewActivityService() *ActivityService {
	return &ActivityService{
		searchService: NewSearchService(),
	}
}

func (as *ActivityService) GetRecentActivity(activityTypes []string, depth int, timeframe string, page, pageSize, maxRelated int) (*models.ActivityResponse, error) {
	var since *time.Time
	if timeframe != "" {
		parsed, err := utils.ParseTimeframe(timeframe)
		if err == nil {
			since = &parsed
		}
	}

	searchResults, err := as.searchService.SearchNotes("", "text", timeframe, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to search for recent activity: %w", err)
	}

	var results []models.ContextResult
	var primaryCount, relatedCount, totalObservations int

	for _, result := range searchResults.Results {
		contextResult := models.ContextResult{
			PrimaryResult:  &result,
			Observations:   []models.SearchResult{},
			RelatedResults: []models.SearchResult{},
		}

		if result.Content != "" {
			observation := models.SearchResult{
				Title:     fmt.Sprintf("note: %s", result.Title),
				Type:      "observation",
				Score:     result.Score,
				Entity:    result.Entity,
				Permalink: fmt.Sprintf("%s/observations/note/%s", result.Permalink, utils.GeneratePermalink(result.Title)),
				Content:   result.Content,
				FilePath:  result.FilePath,
				Metadata:  result.Metadata,
				Category:  "note",
				FromEntity: result.Entity,
			}
			contextResult.Observations = append(contextResult.Observations, observation)
			totalObservations++
		}

		results = append(results, contextResult)
		primaryCount++
	}

	metadata := models.ContextMetadata{
		URI:               "",
		Depth:             depth,
		Timeframe:         as.formatTimeframe(since),
		GeneratedAt:       time.Now(),
		PrimaryCount:      primaryCount,
		RelatedCount:      relatedCount,
		TotalResults:      len(results),
		TotalRelations:    0,
		TotalObservations: totalObservations,
	}

	return &models.ActivityResponse{
		Results:  results,
		Metadata: metadata,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (as *ActivityService) formatTimeframe(since *time.Time) string {
	if since == nil {
		return ""
	}
	return since.Format(time.RFC3339)
}
