package progress

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"go-tutor/types"
)

const progressFileName = ".go-tutor-progress.json"

// Manager handles saving and loading progress
type Manager struct {
	filePath string
}

// NewManager creates a new progress manager
func NewManager() *Manager {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "."
	}
	return &Manager{
		filePath: filepath.Join(homeDir, progressFileName),
	}
}

// Save saves the progress to disk
func (m *Manager) Save(progress *types.Progress) error {
	data, err := json.MarshalIndent(progress, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal progress: %w", err)
	}

	err = os.WriteFile(m.filePath, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write progress file: %w", err)
	}

	return nil
}

// Load loads the progress from disk
func (m *Manager) Load() (*types.Progress, error) {
	data, err := os.ReadFile(m.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			// No progress file exists, return new progress
			return types.NewProgress(), nil
		}
		return nil, fmt.Errorf("failed to read progress file: %w", err)
	}

	var progress types.Progress
	err = json.Unmarshal(data, &progress)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal progress: %w", err)
	}

	// Ensure map is initialized
	if progress.CompletedLessons == nil {
		progress.CompletedLessons = make(map[string]types.LessonProgress)
	}

	return &progress, nil
}

// Reset clears all progress
func (m *Manager) Reset() error {
	err := os.Remove(m.filePath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to reset progress: %w", err)
	}
	return nil
}
