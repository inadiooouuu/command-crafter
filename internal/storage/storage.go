package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/inadiooouuu/command-crafter/internal/domain"
	_ "modernc.org/sqlite"
)

// Storage defines the interface for command persistence.
type Storage interface {
	Save(cmd domain.Command) error
	Load(name string) (domain.Command, error)
	Delete(name string) error
	List() ([]domain.Command, error)
	SaveScript(name string, content []byte) (string, error)
	ScriptPath(name string) string
	SaveTemplate(name string, content []byte) (string, error)
	DeleteTemplate(name string) error
	ListTemplates() ([]string, error)
	ConfigDir() string
	Close() error
}

// SQLiteStorage implements Storage using a local SQLite database and asset directories.
type SQLiteStorage struct {
	db        *sql.DB
	configDir string
}

// NewSQLiteStorage creates a SQLiteStorage in the default OS config directory.
func NewSQLiteStorage() (*SQLiteStorage, error) {
	configDir, err := resolveConfigDir()
	if err != nil {
		return nil, fmt.Errorf("failed to resolve config directory: %w", err)
	}
	return NewSQLiteStorageAt(configDir)
}

// NewSQLiteStorageAt creates a SQLiteStorage at the given directory path.
func NewSQLiteStorageAt(configDir string) (*SQLiteStorage, error) {
	for _, dir := range []string{"scripts", "templates"} {
		path := filepath.Join(configDir, dir)
		if err := os.MkdirAll(path, 0755); err != nil {
			return nil, fmt.Errorf("failed to create %s directory: %w", dir, err)
		}
	}

	dbPath := filepath.Join(configDir, "crafter.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite database: %w", err)
	}

	if err := initSchema(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("failed to initialize database schema: %w", err)
	}

	return &SQLiteStorage{
		db:        db,
		configDir: configDir,
	}, nil
}

func initSchema(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS commands (
			name TEXT PRIMARY KEY,
			description TEXT NOT NULL DEFAULT '',
			type TEXT NOT NULL,
			steps TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`)
	return err
}

// ConfigDir returns the base config directory path.
func (s *SQLiteStorage) ConfigDir() string {
	return s.configDir
}

// Close closes the underlying SQLite database connection.
func (s *SQLiteStorage) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

// Save persists a command to the SQLite database.
func (s *SQLiteStorage) Save(cmd domain.Command) error {
	stepsJSON, err := json.Marshal(cmd.Steps)
	if err != nil {
		return fmt.Errorf("failed to marshal steps: %w", err)
	}

	_, err = s.db.Exec(`
		INSERT INTO commands (name, description, type, steps)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET
			description = excluded.description,
			type = excluded.type,
			steps = excluded.steps
	`, cmd.Name, cmd.Description, string(cmd.Type), string(stepsJSON))
	if err != nil {
		return fmt.Errorf("failed to save command: %w", err)
	}

	return nil
}

// Load retrieves a command by name from the SQLite database.
func (s *SQLiteStorage) Load(name string) (domain.Command, error) {
	var cmd domain.Command
	var cmdType string
	var stepsJSON string

	err := s.db.QueryRow(
		`SELECT name, description, type, steps FROM commands WHERE name = ?`,
		name,
	).Scan(&cmd.Name, &cmd.Description, &cmdType, &stepsJSON)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Command{}, domain.ErrCommandNotFound
		}
		return domain.Command{}, fmt.Errorf("failed to load command: %w", err)
	}

	cmd.Type = domain.CommandType(cmdType)
	if err := json.Unmarshal([]byte(stepsJSON), &cmd.Steps); err != nil {
		return domain.Command{}, fmt.Errorf("failed to unmarshal steps: %w", err)
	}

	return cmd, nil
}

// Delete removes a command from the SQLite database and any associated script file.
func (s *SQLiteStorage) Delete(name string) error {
	scriptFile := s.ScriptPath(name)
	if _, err := os.Stat(scriptFile); err == nil {
		_ = os.Remove(scriptFile)
	}

	res, err := s.db.Exec(`DELETE FROM commands WHERE name = ?`, name)
	if err != nil {
		return fmt.Errorf("failed to delete command: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check deleted rows: %w", err)
	}
	if rows == 0 {
		return domain.ErrCommandNotFound
	}

	return nil
}

// List returns all commands stored in the SQLite database.
func (s *SQLiteStorage) List() ([]domain.Command, error) {
	rows, err := s.db.Query(`SELECT name, description, type, steps FROM commands ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("failed to list commands: %w", err)
	}
	defer rows.Close()

	var commands []domain.Command
	for rows.Next() {
		var cmd domain.Command
		var cmdType string
		var stepsJSON string

		if err := rows.Scan(&cmd.Name, &cmd.Description, &cmdType, &stepsJSON); err != nil {
			return nil, fmt.Errorf("failed to scan command: %w", err)
		}

		cmd.Type = domain.CommandType(cmdType)
		if err := json.Unmarshal([]byte(stepsJSON), &cmd.Steps); err != nil {
			continue
		}
		commands = append(commands, cmd)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate commands: %w", err)
	}

	return commands, nil
}

// SaveScript saves a shell script internally and returns its path.
func (s *SQLiteStorage) SaveScript(name string, content []byte) (string, error) {
	filePath := s.ScriptPath(name)

	if err := os.WriteFile(filePath, content, 0755); err != nil {
		return "", fmt.Errorf("failed to save script file: %w", err)
	}

	return filePath, nil
}

// SaveTemplate saves a template file internally.
func (s *SQLiteStorage) SaveTemplate(name string, content []byte) (string, error) {
	filePath := s.templateFilePath(name)
	if err := os.WriteFile(filePath, content, 0644); err != nil {
		return "", fmt.Errorf("failed to save template file: %w", err)
	}
	return filePath, nil
}

// DeleteTemplate removes a template file.
func (s *SQLiteStorage) DeleteTemplate(name string) error {
	filePath := s.templateFilePath(name)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil
	}
	return os.Remove(filePath)
}

// ListTemplates returns all stored template names.
func (s *SQLiteStorage) ListTemplates() ([]string, error) {
	templatesDir := filepath.Join(s.configDir, "templates")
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

func (s *SQLiteStorage) scriptFilePath(name string) string {
	return filepath.Join(s.configDir, "scripts", name)
}

// ScriptPath returns the managed script path for a command name.
func (s *SQLiteStorage) ScriptPath(name string) string {
	return s.scriptFilePath(name) + scriptExt()
}

func (s *SQLiteStorage) templateFilePath(name string) string {
	return filepath.Join(s.configDir, "templates", name)
}

func scriptExt() string {
	if runtime.GOOS == "windows" {
		return ".bat"
	}
	return ".sh"
}

func resolveConfigDir() (string, error) {
	var baseDir string

	switch runtime.GOOS {
	case "windows":
		baseDir = os.Getenv("APPDATA")
		if baseDir == "" {
			return "", fmt.Errorf("APPDATA environment variable is not set")
		}
		return filepath.Join(baseDir, "crafter"), nil
	default:
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to get user home directory: %w", err)
		}
		return filepath.Join(homeDir, ".crafter"), nil
	}
}
