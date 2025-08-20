package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"memory-cli-tool/internal/models"
	"memory-cli-tool/internal/services"
)

var toolCmd = &cobra.Command{
	Use:   "tool",
	Short: "Access to MCP tools via CLI",
	Long:  "Provides access to all MCP tools functionality through command line interface",
}

var writeNoteCmd = &cobra.Command{
	Use:   "write-note",
	Short: "Create or update a markdown note",
	Long: `Create or update a markdown note. Content can be provided as an argument or read from stdin.

Examples:
  # Using content parameter
  memory-cli-tool tool write-note --title "My Note" --folder "notes" --content "Note content"

  # Using stdin pipe
  echo "# My Note Content" | memory-cli-tool tool write-note --title "My Note" --folder "notes"

  # Reading from a file
  cat document.md | memory-cli-tool tool write-note --title "Document" --folder "docs"`,
	RunE: runWriteNote,
}

var readNoteCmd = &cobra.Command{
	Use:   "read-note [identifier]",
	Short: "Read a markdown note from the knowledge base",
	Args:  cobra.ExactArgs(1),
	RunE:  runReadNote,
}

var searchNotesCmd = &cobra.Command{
	Use:   "search-notes [query]",
	Short: "Search across all content in the knowledge base",
	Args:  cobra.ExactArgs(1),
	RunE:  runSearchNotes,
}

var canvasCmd = &cobra.Command{
	Use:   "canvas",
	Short: "Create an Obsidian canvas file to visualize concepts and connections",
	Long: `Create a .canvas file compatible with Obsidian's Canvas feature,
allowing visualization of relationships between concepts or documents.

Examples:
  memory-cli-tool tool canvas --nodes '[{"id":"node1","type":"text","text":"Hello","x":0,"y":0,"width":200,"height":100}]' --edges '[]' --title "My Canvas" --folder "diagrams"`,
	RunE: runCanvas,
}

var buildContextCmd = &cobra.Command{
	Use:   "build-context [uri]",
	Short: "Get context needed to continue a discussion",
	Args:  cobra.ExactArgs(1),
	RunE:  runBuildContext,
}

var recentActivityCmd = &cobra.Command{
	Use:   "recent-activity",
	Short: "Get recent activity across the knowledge base",
	RunE:  runRecentActivity,
}

var continueConversationCmd = &cobra.Command{
	Use:   "continue-conversation",
	Short: "Prompt to continue a previous conversation or work session",
	RunE:  runContinueConversation,
}

func init() {
	writeNoteCmd.Flags().StringP("title", "t", "", "The title of the note (required)")
	writeNoteCmd.Flags().StringP("folder", "f", "", "The folder to create the note in (required)")
	writeNoteCmd.Flags().StringP("content", "c", "", "The content of the note. If not provided, content will be read from stdin")
	writeNoteCmd.Flags().StringSliceP("tags", "", []string{}, "A list of tags to apply to the note")
	writeNoteCmd.MarkFlagRequired("title")
	writeNoteCmd.MarkFlagRequired("folder")

	readNoteCmd.Flags().IntP("page", "p", 1, "Page number")
	readNoteCmd.Flags().IntP("page-size", "s", 10, "Page size")

	searchNotesCmd.Flags().Bool("permalink", false, "Search permalink values")
	searchNotesCmd.Flags().Bool("title", false, "Search title values")
	searchNotesCmd.Flags().String("after-date", "", "Search results after date, eg. '2d', '1 week'")
	searchNotesCmd.Flags().IntP("page", "p", 1, "Page number")
	searchNotesCmd.Flags().IntP("page-size", "s", 10, "Page size")

	canvasCmd.Flags().StringP("nodes", "n", "", "JSON string of nodes array following JSON Canvas 1.0 spec (required)")
	canvasCmd.Flags().StringP("edges", "e", "", "JSON string of edges array following JSON Canvas 1.0 spec (required)")
	canvasCmd.Flags().StringP("title", "t", "", "The title of the canvas (will be saved as title.canvas) (required)")
	canvasCmd.Flags().StringP("folder", "f", "", "Folder path relative to project root where the canvas should be saved (required)")
	canvasCmd.Flags().String("project", "", "Optional project name to create canvas in")
	canvasCmd.MarkFlagRequired("nodes")
	canvasCmd.MarkFlagRequired("edges")
	canvasCmd.MarkFlagRequired("title")
	canvasCmd.MarkFlagRequired("folder")

	buildContextCmd.Flags().IntP("depth", "d", 1, "Search depth")
	buildContextCmd.Flags().StringP("timeframe", "t", "7d", "Time range")
	buildContextCmd.Flags().IntP("page", "p", 1, "Page number")
	buildContextCmd.Flags().IntP("page-size", "s", 10, "Page size")
	buildContextCmd.Flags().IntP("max-related", "m", 10, "Maximum related items")

	recentActivityCmd.Flags().StringSlice("type", []string{}, "Activity type filter")
	recentActivityCmd.Flags().IntP("depth", "d", 1, "Search depth")
	recentActivityCmd.Flags().StringP("timeframe", "t", "7d", "Time range")
	recentActivityCmd.Flags().IntP("page", "p", 1, "Page number")
	recentActivityCmd.Flags().IntP("page-size", "s", 10, "Page size")
	recentActivityCmd.Flags().IntP("max-related", "m", 10, "Maximum related items")

	continueConversationCmd.Flags().String("topic", "", "Topic or keyword to search for")
	continueConversationCmd.Flags().String("timeframe", "", "How far back to look for activity")

	toolCmd.AddCommand(writeNoteCmd)
	toolCmd.AddCommand(readNoteCmd)
	toolCmd.AddCommand(searchNotesCmd)
	toolCmd.AddCommand(canvasCmd)
	toolCmd.AddCommand(buildContextCmd)
	toolCmd.AddCommand(recentActivityCmd)
	toolCmd.AddCommand(continueConversationCmd)
}

func runWriteNote(cmd *cobra.Command, args []string) error {
	title, _ := cmd.Flags().GetString("title")
	folder, _ := cmd.Flags().GetString("folder")
	content, _ := cmd.Flags().GetString("content")
	tags, _ := cmd.Flags().GetStringSlice("tags")

	if content == "" {
		stat, _ := os.Stdin.Stat()
		if (stat.Mode() & os.ModeCharDevice) == 0 {
			bytes, err := io.ReadAll(os.Stdin)
			if err != nil {
				return fmt.Errorf("error reading from stdin: %w", err)
			}
			content = string(bytes)
		} else {
			return fmt.Errorf("no content provided. Please provide content via --content or by piping to stdin")
		}
	}

	if strings.TrimSpace(content) == "" {
		return fmt.Errorf("empty content provided. Please provide non-empty content")
	}

	noteService := services.NewNoteService()
	result, err := noteService.WriteNote(title, content, folder, tags)
	if err != nil {
		return fmt.Errorf("error during write_note: %w", err)
	}

	fmt.Println(result)
	return nil
}

func runReadNote(cmd *cobra.Command, args []string) error {
	identifier := args[0]
	page, _ := cmd.Flags().GetInt("page")
	pageSize, _ := cmd.Flags().GetInt("page-size")

	noteService := services.NewNoteService()
	result, err := noteService.ReadNote(identifier, page, pageSize)
	if err != nil {
		return fmt.Errorf("error during read_note: %w", err)
	}

	fmt.Println(result)
	return nil
}

func runSearchNotes(cmd *cobra.Command, args []string) error {
	query := args[0]
	permalink, _ := cmd.Flags().GetBool("permalink")
	title, _ := cmd.Flags().GetBool("title")
	afterDate, _ := cmd.Flags().GetString("after-date")
	page, _ := cmd.Flags().GetInt("page")
	pageSize, _ := cmd.Flags().GetInt("page-size")

	if permalink && title {
		return fmt.Errorf("cannot search both permalink and title")
	}

	searchType := "text"
	if permalink {
		searchType = "permalink"
		if strings.Contains(query, "*") {
			searchType = "permalink_match"
		}
	} else if title {
		searchType = "title"
	}

	searchService := services.NewSearchService()
	results, err := searchService.SearchNotes(query, searchType, afterDate, page, pageSize)
	if err != nil {
		return fmt.Errorf("error during search: %w", err)
	}

	jsonBytes, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshaling results: %w", err)
	}

	fmt.Println(string(jsonBytes))
	return nil
}

func runCanvas(cmd *cobra.Command, args []string) error {
	nodesStr, _ := cmd.Flags().GetString("nodes")
	edgesStr, _ := cmd.Flags().GetString("edges")
	title, _ := cmd.Flags().GetString("title")
	folder, _ := cmd.Flags().GetString("folder")
	project, _ := cmd.Flags().GetString("project")

	var nodes []models.CanvasNode
	var edges []models.CanvasEdge

	if err := json.Unmarshal([]byte(nodesStr), &nodes); err != nil {
		return fmt.Errorf("invalid JSON format for nodes: %w", err)
	}

	if err := json.Unmarshal([]byte(edgesStr), &edges); err != nil {
		return fmt.Errorf("invalid JSON format for edges: %w", err)
	}

	canvasService := services.NewCanvasService()
	result, err := canvasService.CreateCanvas(nodes, edges, title, folder, project)
	if err != nil {
		return fmt.Errorf("error during canvas creation: %w", err)
	}

	fmt.Println(result)
	return nil
}

func runBuildContext(cmd *cobra.Command, args []string) error {
	uri := args[0]
	depth, _ := cmd.Flags().GetInt("depth")
	timeframe, _ := cmd.Flags().GetString("timeframe")
	page, _ := cmd.Flags().GetInt("page")
	pageSize, _ := cmd.Flags().GetInt("page-size")
	maxRelated, _ := cmd.Flags().GetInt("max-related")

	contextService := services.NewContextService()
	result, err := contextService.BuildContext(uri, depth, timeframe, page, pageSize, maxRelated)
	if err != nil {
		return fmt.Errorf("error during build_context: %w", err)
	}

	jsonBytes, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshaling results: %w", err)
	}

	fmt.Println(string(jsonBytes))
	return nil
}

func runRecentActivity(cmd *cobra.Command, args []string) error {
	activityTypes, _ := cmd.Flags().GetStringSlice("type")
	depth, _ := cmd.Flags().GetInt("depth")
	timeframe, _ := cmd.Flags().GetString("timeframe")
	page, _ := cmd.Flags().GetInt("page")
	pageSize, _ := cmd.Flags().GetInt("page-size")
	maxRelated, _ := cmd.Flags().GetInt("max-related")

	activityService := services.NewActivityService()
	result, err := activityService.GetRecentActivity(activityTypes, depth, timeframe, page, pageSize, maxRelated)
	if err != nil {
		return fmt.Errorf("error during recent activity: %w", err)
	}

	jsonBytes, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshaling results: %w", err)
	}

	fmt.Println(string(jsonBytes))
	return nil
}

func runContinueConversation(cmd *cobra.Command, args []string) error {
	topic, _ := cmd.Flags().GetString("topic")
	timeframe, _ := cmd.Flags().GetString("timeframe")

	conversationService := services.NewConversationService()
	result, err := conversationService.ContinueConversation(topic, timeframe)
	if err != nil {
		return fmt.Errorf("error continuing conversation: %w", err)
	}

	fmt.Println(result)
	return nil
}
