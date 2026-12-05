package service

import (
	"fmt"

	"github.com/Danni4421/command-crafter/internal/domain"
	"github.com/Danni4421/command-crafter/internal/executor"
	"github.com/Danni4421/command-crafter/internal/logger"
	"github.com/Danni4421/command-crafter/internal/storage"
)

// CommandService provides business logic for command management and execution.
type CommandService struct {
	storage  storage.Storage
	executor executor.Executor
	logger   *logger.Logger
}

// NewCommandService creates a new CommandService with the given dependencies.
func NewCommandService(s storage.Storage, e executor.Executor, l *logger.Logger) *CommandService {
	return &CommandService{
		storage:  s,
		executor: e,
		logger:   l,
	}
}

// Create validates and persists a new command.
func (s *CommandService) Create(cmd domain.Command) error {
	// Validate command type
	if !domain.IsValidCommandType(string(cmd.Type)) {
		return domain.ErrInvalidCommandType
	}

	// Validate steps
	if len(cmd.Steps) == 0 {
		return fmt.Errorf("command must have at least one step")
	}

	// Check for duplicates
	if _, err := s.storage.Load(cmd.Name); err == nil {
		return domain.ErrCommandAlreadyExists
	}

	if err := s.storage.Save(cmd); err != nil {
		s.logger.Error("Failed to save command '%s': %v", cmd.Name, err)
		return err
	}

	s.logger.Info("Command '%s' created successfully (type: %s, steps: %d)", cmd.Name, cmd.Type, len(cmd.Steps))
	return nil
}

// CreateWithScript saves a script content and creates a script-type command.
func (s *CommandService) CreateWithScript(cmd domain.Command, scriptContent []byte) error {
	// Force type to script
	cmd.Type = domain.ScriptCommand

	// Save script file
	scriptPath, err := s.storage.SaveScript(cmd.Name, scriptContent)
	if err != nil {
		return fmt.Errorf("failed to save internal script: %w", err)
	}

	// First step is the script path
	cmd.Steps = []string{scriptPath}

	return s.Create(cmd)
}

// Delete removes a command by name.
func (s *CommandService) Delete(name string) error {
	if err := s.storage.Delete(name); err != nil {
		s.logger.Error("Failed to delete command '%s': %v", name, err)
		return err
	}

	s.logger.Info("Command '%s' deleted successfully", name)
	return nil
}

// List returns all stored commands.
func (s *CommandService) List() ([]domain.Command, error) {
	commands, err := s.storage.List()
	if err != nil {
		s.logger.Error("Failed to list commands: %v", err)
		return nil, err
	}
	return commands, nil
}

// Get retrieves a single command by name.
func (s *CommandService) Get(name string) (domain.Command, error) {
	cmd, err := s.storage.Load(name)
	if err != nil {
		return domain.Command{}, err
	}
	return cmd, nil
}

// Run loads and executes a command by name with optional arguments.
func (s *CommandService) Run(name string, args []string) error {
	cmd, err := s.storage.Load(name)
	if err != nil {
		s.logger.Error("Command '%s' not found: %v", name, err)
		return err
	}

	s.logger.Info("Executing command '%s' (type: %s) with %d arguments", cmd.Name, cmd.Type, len(args))

	if err := s.executor.Execute(cmd, args); err != nil {
		s.logger.Error("Command '%s' execution failed: %v", cmd.Name, err)
		return fmt.Errorf("execution failed: %w", err)
	}

	s.logger.Info("Command '%s' executed successfully", cmd.Name)
	return nil
}

// CreateTemplate saves a template file.
func (s *CommandService) CreateTemplate(name string, content []byte) error {
	path, err := s.storage.SaveTemplate(name, content)
	if err != nil {
		s.logger.Error("Failed to save template '%s': %v", name, err)
		return err
	}
	s.logger.Info("Template '%s' saved to %s", name, path)
	return nil
}

// DeleteTemplate removes a template.
func (s *CommandService) DeleteTemplate(name string) error {
	if err := s.storage.DeleteTemplate(name); err != nil {
		s.logger.Error("Failed to delete template '%s': %v", name, err)
		return err
	}
	s.logger.Info("Template '%s' deleted", name)
	return nil
}

// ListTemplates returns all stored templates.
func (s *CommandService) ListTemplates() ([]string, error) {
	return s.storage.ListTemplates()
}

// ConfigDir returns the path to the configuration directory.
func (s *CommandService) ConfigDir() string {
	return s.storage.(*storage.FileStorage).ConfigDir()
}
