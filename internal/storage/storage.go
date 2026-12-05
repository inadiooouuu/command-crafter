package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Danni4421/command-crafter/internal/domain"
)

// Storage defines the interface for command persistence.
type Storage interface {
	// Save persists a command to storage.
	Save(cmd domain.Command) error
	// Load loads a command by name.
	Load(name string) (domain.Command, error)
	// Delete removes a command from storage.
	Delete(name string) error
	// List returns all stored commands.
	List() ([]domain.Command, error)
	// SaveScript persists a script file and returns its path.
	SaveScript(name string, content []byte) (string, error)
	// SaveTemplate persists a template file.
	SaveTemplate(name string, content []byte) (string, error)
	// DeleteTemplate removes a template file.
	DeleteTemplate(name string) error
	// ListTemplates returns all stored template names.
	ListTemplates() ([]string, error)
}

// FileStorage implements Storage using JSON files on the filesystem.
type FileStorage struct {
	configDir string
}

// NewFileStorage creates a new FileStorage and ensures the config directory exists.
func NewFileStorage() (*FileStorage, error) {
	configDir, err := resolveConfigDir()
	if err != nil {
		return nil, fmt.Errorf("failed to resolve config directory: %w", err)
	}

	// Ensure commands, scripts, and templates directories exist
	for _, dir := range []string{"commands", "scripts", "templates"} {
		path := filepath.Join(configDir, dir)
		if err := os.MkdirAll(path, 0755); err != nil {
			return nil, fmt.Errorf("failed to create %s directory: %w", dir, err)
		}
	}

	return &FileStorage{configDir: configDir}, nil
}

// ConfigDir returns the base config directory path.
func (fs *FileStorage) ConfigDir() string {
	return fs.configDir
}

// Save writes a command as a JSON file.
func (fs *FileStorage) Save(cmd domain.Command) error {
	filePath := fs.commandFilePath(cmd.Name)

	data, err := json.MarshalIndent(cmd, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal command: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write command file: %w", err)
	}

	return nil
}

// SaveScript saves a shell script internally.
func (fs *FileStorage) SaveScript(name string, content []byte) (string, error) {
	filePath := fs.scriptFilePath(name)

	// Determine extension: .bat for Windows, .sh for others
	ext := ".sh"
	if runtime.GOOS == "windows" {
		ext = ".bat"
	}
	if !strings.HasSuffix(filePath, ext) {
		filePath += ext
	}

	if err := os.WriteFile(filePath, content, 0755); err != nil {
		return "", fmt.Errorf("failed to save script file: %w", err)
	}

	return filePath, nil
}

// Load reads a command from its JSON file.
func (fs *FileStorage) Load(name string) (domain.Command, error) {
	filePath := fs.commandFilePath(name)

	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return domain.Command{}, domain.ErrCommandNotFound
		}
		return domain.Command{}, fmt.Errorf("failed to read command file: %w", err)
	}

	var cmd domain.Command
	if err := json.Unmarshal(data, &cmd); err != nil {
		return domain.Command{}, fmt.Errorf("failed to unmarshal command: %w", err)
	}

	return cmd, nil
}

// Delete removes a command's JSON file and any associated script.
func (fs *FileStorage) Delete(name string) error {
	// Try to delete script if it exists
	scriptFile := fs.scriptFilePath(name)
	ext := ".sh"
	if runtime.GOOS == "windows" {
		ext = ".bat"
	}
	scriptFile += ext

	if _, err := os.Stat(scriptFile); err == nil {
		_ = os.Remove(scriptFile)
	}

	filePath := fs.commandFilePath(name)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return domain.ErrCommandNotFound
	}

	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("failed to delete command file: %w", err)
	}

	return nil
}

// List reads all command JSON files from the commands directory.
func (fs *FileStorage) List() ([]domain.Command, error) {
	commandsDir := filepath.Join(fs.configDir, "commands")

	entries, err := os.ReadDir(commandsDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read commands directory: %w", err)
	}

	var commands []domain.Command
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		name := strings.TrimSuffix(entry.Name(), ".json")
		cmd, err := fs.Load(name)
		if err != nil {
			continue // Skip corrupted files
		}
		commands = append(commands, cmd)
	}

	return commands, nil
}

// SaveTemplate saves a template file internally.
func (fs *FileStorage) SaveTemplate(name string, content []byte) (string, error) {
	filePath := fs.templateFilePath(name)
	if err := os.WriteFile(filePath, content, 0644); err != nil {
		return "", fmt.Errorf("failed to save template file: %w", err)
	}
	return filePath, nil
}

// DeleteTemplate removes a template file.
func (fs *FileStorage) DeleteTemplate(name string) error {
	filePath := fs.templateFilePath(name)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil
	}
	return os.Remove(filePath)
}

// ListTemplates returns all stored template names.
func (fs *FileStorage) ListTemplates() ([]string, error) {
	templatesDir := filepath.Join(fs.configDir, "templates")
	entries, err := os.ReadDir(templatesDir)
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

// commandFilePath returns the full path for a command's JSON file.
func (fs *FileStorage) commandFilePath(name string) string {
	return filepath.Join(fs.configDir, "commands", name+".json")
}

// scriptFilePath returns the full path for internal scripts.
func (fs *FileStorage) scriptFilePath(name string) string {
	return filepath.Join(fs.configDir, "scripts", name)
}

// templateFilePath returns the full path for internal templates.
func (fs *FileStorage) templateFilePath(name string) string {
	return filepath.Join(fs.configDir, "templates", name)
}

// resolveConfigDir determines the config directory based on the OS.
//   - Linux/macOS: ~/.crafter
//   - Windows:     %APPDATA%/crafter
func resolveConfigDir() (string, error) {
	var baseDir string

	switch runtime.GOOS {
	case "windows":
		baseDir = os.Getenv("APPDATA")
		if baseDir == "" {
			return "", fmt.Errorf("APPDATA environment variable is not set")
		}
	default:
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to get user home directory: %w", err)
		}
		baseDir = homeDir
	}

	if runtime.GOOS == "windows" {
		return filepath.Join(baseDir, "crafter"), nil
	}
	return filepath.Join(baseDir, ".crafter"), nil
}
