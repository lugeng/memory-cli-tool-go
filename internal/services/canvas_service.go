package services

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"memory-cli-tool/internal/models"
	"memory-cli-tool/internal/storage"
)

type CanvasService struct {
	storage *storage.FileStorage
}

func NewCanvasService() *CanvasService {
	return &CanvasService{
		storage: storage.NewFileStorage(),
	}
}

func (cs *CanvasService) CreateCanvas(nodes []models.CanvasNode, edges []models.CanvasEdge, title, folder, project string) (string, error) {
	fileName := title
	if !strings.HasSuffix(fileName, ".canvas") {
		fileName = fileName + ".canvas"
	}

	var filePath string
	if folder != "" {
		filePath = filepath.Join(folder, fileName)
	} else {
		filePath = fileName
	}

	canvas := models.Canvas{
		Nodes: nodes,
		Edges: edges,
	}

	canvasJSON, err := json.MarshalIndent(canvas, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal canvas: %w", err)
	}

	if err := cs.storage.WriteFile(filePath, string(canvasJSON)); err != nil {
		return "", fmt.Errorf("failed to write canvas: %w", err)
	}

	result := fmt.Sprintf("# Created: %s\n\nThe canvas is ready to open in Obsidian.", filePath)
	return result, nil
}
