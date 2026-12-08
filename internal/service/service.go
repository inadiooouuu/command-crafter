package service

import (
	"fmt"

	"github.com/inadiooouuu/command-crafter/internal/domain"
	"github.com/inadiooouuu/command-crafter/internal/executor"
)

type commandStore interface {
	Save(cmd domain.Command) error
	Load(name string) (domain.Command, error)
	Delete(name string) error
	List() ([]domain.Command, error)
}

type scriptStore interface {
	SaveScript(name string, content []byte) (string, error)
	ScriptPath(name string) string
}

type templateStore interface {
	SaveTemplate(name string, content []byte) (string, error)
	DeleteTemplate(name string) error
	ListTemplates() ([]string, error)
}

type logSink interface {
	Info(format string, args ...interface{})
	Warn(format string, args ...interface{})
	Error(format string, args ...interface{})
}

type CommandService struct {
	commands  commandStore
	scripts   scriptStore
	templates templateStore
	executor  executor.Executor
	logger    logSink
}

type Deps struct {
	Commands  commandStore
	Scripts   scriptStore
	Templates templateStore
	Executor  executor.Executor
	Logger    logSink
}

func New(deps Deps) *CommandService {
	return &CommandService{
		commands:  deps.Commands,
		scripts:   deps.Scripts,
		templates: deps.Templates,
		executor:  deps.Executor,
		logger:    deps.Logger,
	}
}

func (s *CommandService) Create(cmd domain.Command) error {
	if err := cmd.Validate(); err != nil {
		return err
	}
	if _, err := s.commands.Load(cmd.Name); err == nil {
		return domain.ErrCommandAlreadyExists
	}
	return s.save(cmd)
}

func (s *CommandService) Update(cmd domain.Command) error {
	if err := cmd.Validate(); err != nil {
		return err
	}
	return s.save(cmd)
}

func (s *CommandService) save(cmd domain.Command) error {
	if err := s.commands.Save(cmd); err != nil {
		s.logger.Error("Failed to save command '%s': %v", cmd.Name, err)
		return err
	}
	s.logger.Info("Command '%s' created successfully (type: %s, steps: %d)", cmd.Name, cmd.Type, len(cmd.Steps))
	return nil
}

func (s *CommandService) CreateWithScript(cmd domain.Command, scriptContent []byte) error {
	scripted, err := s.withScript(cmd, scriptContent)
	if err != nil {
		return err
	}
	return s.Create(scripted)
}

func (s *CommandService) UpdateWithScript(cmd domain.Command, scriptContent []byte) error {
	scripted, err := s.withScript(cmd, scriptContent)
	if err != nil {
		return err
	}
	return s.Update(scripted)
}

func (s *CommandService) withScript(cmd domain.Command, scriptContent []byte) (domain.Command, error) {
	cmd.Type = domain.ScriptCommand

	scriptPath, err := s.scripts.SaveScript(cmd.Name, scriptContent)
	if err != nil {
		return cmd, fmt.Errorf("failed to save internal script: %w", err)
	}

	cmd.Steps = []string{scriptPath}
	return cmd, nil
}

func (s *CommandService) Delete(name string) error {
	if err := s.commands.Delete(name); err != nil {
		s.logger.Error("Failed to delete command '%s': %v", name, err)
		return err
	}
	s.logger.Info("Command '%s' deleted successfully", name)
	return nil
}

func (s *CommandService) List() ([]domain.Command, error) {
	commands, err := s.commands.List()
	if err != nil {
		s.logger.Error("Failed to list commands: %v", err)
		return nil, err
	}
	return commands, nil
}

func (s *CommandService) Get(name string) (domain.Command, error) {
	return s.commands.Load(name)
}

func (s *CommandService) Run(name string, args []string) error {
	cmd, err := s.commands.Load(name)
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

func (s *CommandService) CreateTemplate(name string, content []byte) error {
	path, err := s.templates.SaveTemplate(name, content)
	if err != nil {
		s.logger.Error("Failed to save template '%s': %v", name, err)
		return err
	}
	s.logger.Info("Template '%s' saved to %s", name, path)
	return nil
}

func (s *CommandService) DeleteTemplate(name string) error {
	if err := s.templates.DeleteTemplate(name); err != nil {
		s.logger.Error("Failed to delete template '%s': %v", name, err)
		return err
	}
	s.logger.Info("Template '%s' deleted", name)
	return nil
}

func (s *CommandService) ListTemplates() ([]string, error) {
	return s.templates.ListTemplates()
}

func (s *CommandService) ScriptPath(name string) string {
	return s.scripts.ScriptPath(name)
}
