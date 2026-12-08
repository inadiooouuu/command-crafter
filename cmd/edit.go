package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/inadiooouuu/command-crafter/internal/domain"
	"github.com/inadiooouuu/command-crafter/internal/editor"
	"github.com/spf13/cobra"
)

func newEditCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "edit [command-name]",
		Short: "Edit a saved command's script or steps",
		Long: `Open a saved command in your editor.

Script commands open their managed script.
Shell commands open the command line.
Sequence commands open one step per line; empty lines and '#' lines are ignored.

Examples:
  crafter edit backup
  crafter edit deploy`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return app.edit(args[0])
		},
	}
}

func (a *App) edit(name string) error {
	existing, err := a.svc.Get(name)
	if err != nil {
		return fmt.Errorf("failed to load command '%s': %w", name, err)
	}

	switch existing.Type {
	case domain.ScriptCommand:
		return a.editScriptCommand(existing)
	case domain.ShellCommand, domain.SequenceCommand:
		return a.editSteps(existing)
	default:
		return domain.ErrInvalidCommandType
	}
}

func (a *App) editScriptCommand(existing domain.Command) error {
	path, content, err := a.openScript(existing.Name)
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(content))) == 0 {
		return fmt.Errorf("script for '%s' is empty, command not updated", existing.Name)
	}

	if err := a.svc.UpdateWithScript(existing, content); err != nil {
		return fmt.Errorf("failed to update command: %w", err)
	}
	a.printf("✓ Command '%s' updated: %s\n", existing.Name, path)
	return nil
}

func (a *App) editSteps(existing domain.Command) error {
	path, err := writeTemp("crafter-edit-*.txt", stepsFile(existing))
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(path) }()

	if err := editor.Open(path); err != nil {
		return err
	}

	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to read edited steps: %w", err)
	}
	defer file.Close()

	steps, err := editor.ParseSteps(file, existing.Type)
	if err != nil {
		return err
	}
	if len(steps) == 0 {
		return fmt.Errorf("no steps found, command '%s' not updated", existing.Name)
	}

	existing.Steps = steps
	if err := a.svc.Update(existing); err != nil {
		return fmt.Errorf("failed to update command: %w", err)
	}
	a.printf("✓ Command '%s' updated (%d step(s))\n", existing.Name, len(steps))
	return nil
}

func stepsFile(existing domain.Command) string {
	header := "# Edit steps, one per line. Empty lines and '#' lines are ignored.\n"
	if existing.Type == domain.ShellCommand {
		header = "# Edit the shell command. One non-empty line.\n"
	}
	return header + strings.Join(existing.Steps, "\n") + "\n"
}

func writeTemp(pattern, body string) (string, error) {
	file, err := os.CreateTemp("", pattern)
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	path := file.Name()

	if _, err := file.WriteString(body); err != nil {
		_ = file.Close()
		return path, fmt.Errorf("failed to write temp file: %w", err)
	}
	if err := file.Close(); err != nil {
		return path, fmt.Errorf("failed to close temp file: %w", err)
	}
	return path, nil
}
