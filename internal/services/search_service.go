package services

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"memory-cli-tool/internal/models"
	"memory-cli-tool/internal/storage"
	"memory-cli-tool/internal/utils"
)

type SearchService struct {
	storage *storage.FileStorage
}

func NewSearchService() *SearchService {
	return &SearchService{
		storage: storage.NewFileStorage(),
	}
}

func (ss *SearchService) SearchNotes(query, searchType, afterDate string, page, pageSize int) (*models.SearchResponse, error) {
	files, err := ss.storage.FindMarkdownFiles()
	if err != nil {
		return nil, fmt.Errorf("failed to find files: %w", err)
	}

	var results []models.SearchResult
	
	var afterTime *time.Time
	if afterDate != "" {
		parsed, err := utils.ParseTimeframe(afterDate)
		if err == nil {
			afterTime = &parsed
		}
	}

	for _, filePath := range files {
		content, err := ss.storage.ReadFile(filePath)
		if err != nil {
			continue
		}

		fileInfo, err := ss.storage.GetFileInfo(filePath)
		if err != nil {
			continue
		}

		if afterTime != nil && fileInfo.ModTime().Before(*afterTime) {
			continue
		}

		title, permalink, tags := ss.parseFrontmatter(content)
		if title == "" {
			title = filepath.Base(filePath)
		}

		matches := false
		score := 0.0

		switch models.SearchType(searchType) {
		case models.SearchTypeText:
			if strings.Contains(strings.ToLower(content), strings.ToLower(query)) {
				matches = true
				score = ss.calculateTextScore(content, query)
			}
		case models.SearchTypeTitle:
			if strings.Contains(strings.ToLower(title), strings.ToLower(query)) {
				matches = true
				score = ss.calculateTitleScore(title, query)
			}
		case models.SearchTypePermalink:
			if permalink == query {
				matches = true
				score = 1.0
			}
		case models.SearchTypePermalinkMatch:
			if ss.matchesPattern(permalink, query) {
				matches = true
				score = 0.8
			}
		}

		if matches {
			result := models.SearchResult{
				Title:     fmt.Sprintf("%s", title),
				Type:      "entity",
				Score:     score,
				Entity:    permalink,
				Permalink: permalink,
				Content:   ss.truncateContent(content, 200),
				FilePath:  filePath,
				Metadata: map[string]interface{}{
					"entity_type": "note",
					"tags":        tags,
				},
				FromEntity: permalink,
			}
			results = append(results, result)
		}
	}

	start := (page - 1) * pageSize
	end := start + pageSize
	if start > len(results) {
		start = len(results)
	}
	if end > len(results) {
		end = len(results)
	}

	paginatedResults := results[start:end]

	return &models.SearchResponse{
		Results:     paginatedResults,
		CurrentPage: page,
		PageSize:    pageSize,
		TotalCount:  len(results),
	}, nil
}

func (ss *SearchService) parseFrontmatter(content string) (title, permalink string, tags []string) {
	lines := strings.Split(content, "\n")
	if len(lines) < 2 || lines[0] != "---" {
		return "", "", nil
	}

	inFrontmatter := true
	for i := 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "---" {
			inFrontmatter = false
			break
		}
		if !inFrontmatter {
			break
		}

		if strings.HasPrefix(line, "title:") {
			title = strings.TrimSpace(strings.TrimPrefix(line, "title:"))
		} else if strings.HasPrefix(line, "permalink:") {
			permalink = strings.TrimSpace(strings.TrimPrefix(line, "permalink:"))
		} else if strings.HasPrefix(line, "- ") && strings.Contains(content, "tags:") {
			tag := strings.TrimSpace(strings.TrimPrefix(line, "- "))
			tags = append(tags, tag)
		}
	}

	return title, permalink, tags
}

func (ss *SearchService) calculateTextScore(content, query string) float64 {
	contentLower := strings.ToLower(content)
	queryLower := strings.ToLower(query)
	
	count := strings.Count(contentLower, queryLower)
	if count == 0 {
		return 0.0
	}
	
	score := float64(count) / (float64(count) + 10.0)
	
	if len(content) > 100 {
		titleArea := contentLower[:100]
		if strings.Contains(titleArea, queryLower) {
			score *= 1.5
		}
	}
	
	return -score // Negative for sorting (lower is better)
}

func (ss *SearchService) calculateTitleScore(title, query string) float64 {
	titleLower := strings.ToLower(title)
	queryLower := strings.ToLower(query)
	
	if titleLower == queryLower {
		return -1.0 // Exact match
	}
	
	if strings.Contains(titleLower, queryLower) {
		return -0.8 // Partial match
	}
	
	return -0.5
}

func (ss *SearchService) matchesPattern(text, pattern string) bool {
	if !strings.Contains(pattern, "*") {
		return text == pattern
	}
	
	parts := strings.Split(pattern, "*")
	if len(parts) == 0 {
		return true
	}
	
	if len(parts[0]) > 0 && !strings.HasPrefix(text, parts[0]) {
		return false
	}
	
	if len(parts) > 1 && len(parts[len(parts)-1]) > 0 {
		if !strings.HasSuffix(text, parts[len(parts)-1]) {
			return false
		}
	}
	
	return true
}

func (ss *SearchService) truncateContent(content string, maxLen int) string {
	if len(content) <= maxLen {
		return content
	}
	return content[:maxLen] + "..."
}
