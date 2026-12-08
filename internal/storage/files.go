package storage

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/inadiooouuu/command-crafter/internal/paths"
)

func DBPath(configDir string) string { return filepath.Join(configDir, "crafter.db") }

func (s *SQLiteStorage) SaveScript(name string, content []byte) (string, error) {
	filePath := s.ScriptPath(name)
	if err := os.WriteFile(filePath, content, 0o755); err != nil {
		return "", fmt.Errorf("failed to save script file: %w", err)
	}
	return filePath, nil
}

func (s *SQLiteStorage) ScriptPath(name string) string {
	return paths.Script(s.configDir, name)
}

func (s *SQLiteStorage) removeScript(name string) error {
	return os.Remove(s.ScriptPath(name))
}

func (s *SQLiteStorage) SaveTemplate(name string, content []byte) (string, error) {
	filePath := s.templateFilePath(name)
	if err := os.WriteFile(filePath, content, 0o644); err != nil {
		return "", fmt.Errorf("failed to save template file: %w", err)
	}
	return filePath, nil
}

func (s *SQLiteStorage) DeleteTemplate(name string) error {
	if err := os.Remove(s.templateFilePath(name)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (s *SQLiteStorage) ListTemplates() ([]string, error) {
	entries, err := os.ReadDir(paths.Templates(s.configDir))
	if err != nil {
		return nil, fmt.Errorf("failed to read templates directory: %w", err)
	}

	var templates []string
	for _, entry := range entries {
		if !entry.IsDir() {
			templates = append(templates, entry.Name())
		}
	}
	return templates, nil
}

func (s *SQLiteStorage) templateFilePath(name string) string {
	return filepath.Join(paths.Templates(s.configDir), name)
}
