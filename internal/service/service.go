package service

import (
	"fmt"

	"github.com/inadiooouuu/command-crafter/internal/domain"
	"github.com/inadiooouuu/command-crafter/internal/executor"
	"github.com/inadiooouuu/command-crafter/internal/logger"
	"github.com/inadiooouuu/command-crafter/internal/storage"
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
	if err := validate(cmd); err != nil {
		return err
	}

	if _, err := s.storage.Load(cmd.Name); err == nil {
		return domain.ErrCommandAlreadyExists
	}

	return s.save(cmd)
}

// Update validates and overwrites an existing command.
func (s *CommandService) Update(cmd domain.Command) error {
	if err := validate(cmd); err != nil {
		return err
	}
	return s.save(cmd)
}

func validate(cmd domain.Command) error {
	if !domain.IsValidCommandType(string(cmd.Type)) {
		return domain.ErrInvalidCommandType
	}

	if len(cmd.Steps) == 0 {
		return fmt.Errorf("command must have at least one step")
	}

	return nil
}

func (s *CommandService) save(cmd domain.Command) error {
	if err := s.storage.Save(cmd); err != nil {
		s.logger.Error("Failed to save command '%s': %v", cmd.Name, err)
		return err
	}

	s.logger.Info("Command '%s' created successfully (type: %s, steps: %d)", cmd.Name, cmd.Type, len(cmd.Steps))
	return nil
}

// CreateWithScript saves a script content and creates a script-type command.
func (s *CommandService) CreateWithScript(cmd domain.Command, scriptContent []byte) error {
	cmd, err := s.withScript(cmd, scriptContent)
	if err != nil {
		return err
	}
	return s.Create(cmd)
}

// UpdateWithScript overwrites the managed script and saves the command.
func (s *CommandService) UpdateWithScript(cmd domain.Command, scriptContent []byte) error {
	cmd, err := s.withScript(cmd, scriptContent)
	if err != nil {
		return err
	}
	return s.Update(cmd)
}

func (s *CommandService) withScript(cmd domain.Command, scriptContent []byte) (domain.Command, error) {
	cmd.Type = domain.ScriptCommand

	scriptPath, err := s.storage.SaveScript(cmd.Name, scriptContent)
	if err != nil {
		return cmd, fmt.Errorf("failed to save internal script: %w", err)
	}

	cmd.Steps = []string{scriptPath}
	return cmd, nil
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
	return s.storage.ConfigDir()
}

// ScriptPath returns the managed script path for a command name.
func (s *CommandService) ScriptPath(name string) string {
	return s.storage.ScriptPath(name)
}
