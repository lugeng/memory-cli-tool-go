package services

import (
	"fmt"
	"strings"
)

type ConversationService struct {
	searchService *SearchService
}

func NewConversationService() *ConversationService {
	return &ConversationService{
		searchService: NewSearchService(),
	}
}

func (cs *ConversationService) ContinueConversation(topic, timeframe string) (string, error) {
	var builder strings.Builder
	
	if topic != "" {
		builder.WriteString(fmt.Sprintf("# Continuing conversation on: %s\n\n", topic))
		
		searchResults, err := cs.searchService.SearchNotes(topic, "text", timeframe, 1, 5)
		if err == nil && len(searchResults.Results) > 0 {
			builder.WriteString("## Related context from your notes:\n\n")
			for _, result := range searchResults.Results {
				builder.WriteString(fmt.Sprintf("- **%s**: %s\n", result.Title, cs.truncateContent(result.Content, 100)))
			}
			builder.WriteString("\n")
		}
	} else {
		builder.WriteString("# Continuing previous conversation\n\n")
		
		searchResults, err := cs.searchService.SearchNotes("", "text", timeframe, 1, 3)
		if err == nil && len(searchResults.Results) > 0 {
			builder.WriteString("## Recent activity:\n\n")
			for _, result := range searchResults.Results {
				builder.WriteString(fmt.Sprintf("- **%s**: %s\n", result.Title, cs.truncateContent(result.Content, 100)))
			}
			builder.WriteString("\n")
		}
	}
	
	builder.WriteString("## Suggested next steps:\n\n")
	if topic != "" {
		builder.WriteString(fmt.Sprintf("- Continue exploring %s\n", topic))
		builder.WriteString("- Add new observations or insights\n")
		builder.WriteString("- Create connections to related topics\n")
	} else {
		builder.WriteString("- Review recent notes and observations\n")
		builder.WriteString("- Identify patterns or connections\n")
		builder.WriteString("- Plan next actions or research\n")
	}
	
	return builder.String(), nil
}

func (cs *ConversationService) truncateContent(content string, maxLen int) string {
	if len(content) <= maxLen {
		return content
	}
	return content[:maxLen] + "..."
}
