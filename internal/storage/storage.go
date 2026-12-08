package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/inadiooouuu/command-crafter/internal/domain"
	"github.com/inadiooouuu/command-crafter/internal/paths"
	_ "modernc.org/sqlite"
)

type CommandStore interface {
	Save(cmd domain.Command) error
	Load(name string) (domain.Command, error)
	Delete(name string) error
	List() ([]domain.Command, error)
}

type ScriptStore interface {
	SaveScript(name string, content []byte) (string, error)
	ScriptPath(name string) string
}

type TemplateStore interface {
	SaveTemplate(name string, content []byte) (string, error)
	DeleteTemplate(name string) error
	ListTemplates() ([]string, error)
}

type Storage interface {
	CommandStore
	ScriptStore
	TemplateStore
	ConfigDir() string
	Close() error
}

type SQLiteStorage struct {
	db        *sql.DB
	configDir string
}

func NewSQLiteStorage() (*SQLiteStorage, error) {
	configDir, err := paths.ConfigDir()
	if err != nil {
		return nil, fmt.Errorf("failed to resolve config directory: %w", err)
	}
	return NewSQLiteStorageAt(configDir)
}

func NewSQLiteStorageAt(configDir string) (*SQLiteStorage, error) {
	if err := paths.EnsureDirs(configDir); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite", DBPath(configDir))
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite database: %w", err)
	}

	if err := initSchema(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("failed to initialize database schema: %w", err)
	}

	return &SQLiteStorage{db: db, configDir: configDir}, nil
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

func (s *SQLiteStorage) ConfigDir() string { return s.configDir }

func (s *SQLiteStorage) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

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

func (s *SQLiteStorage) Load(name string) (domain.Command, error) {
	var cmd domain.Command
	var cmdType, stepsJSON string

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

func (s *SQLiteStorage) Delete(name string) error {
	_ = s.removeScript(name)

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

func (s *SQLiteStorage) List() ([]domain.Command, error) {
	rows, err := s.db.Query(`SELECT name, description, type, steps FROM commands ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("failed to list commands: %w", err)
	}
	defer rows.Close()

	var commands []domain.Command
	for rows.Next() {
		var cmd domain.Command
		var cmdType, stepsJSON string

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
