package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/inadiooouuu/command-crafter/internal/domain"
	"github.com/inadiooouuu/command-crafter/internal/editor"
	"github.com/spf13/cobra"
)

var editCmd = &cobra.Command{
	Use:   "edit [command-name]",
	Short: "Edit a saved command's script or steps",
	Long: `Open a saved command in your editor.

Script commands open their managed script (~/.crafter/scripts/<name>.sh).
Shell commands open the command line.
Sequence commands open one step per line; empty lines and '#' lines are ignored.

Examples:
  crafter edit backup
  crafter edit deploy`,
	Args: cobra.ExactArgs(1),
	RunE: runEdit,
}

func init() {
	rootCmd.AddCommand(editCmd)
}

func runEdit(cmd *cobra.Command, args []string) error {
	name := args[0]

	existing, err := svc.Get(name)
	if err != nil {
		return fmt.Errorf("failed to load command '%s': %w", name, err)
	}

	switch existing.Type {
	case domain.ScriptCommand:
		return editScriptCommand(existing)
	case domain.ShellCommand, domain.SequenceCommand:
		return editSteps(existing)
	default:
		return domain.ErrInvalidCommandType
	}
}

func editScriptCommand(existing domain.Command) error {
	path := svc.ScriptPath(existing.Name)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("failed to create scripts directory: %w", err)
	}

	if err := editor.Open(path); err != nil {
		return err
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read script: %w", err)
	}
	if len(strings.TrimSpace(string(content))) == 0 {
		return fmt.Errorf("script for '%s' is empty, command not updated", existing.Name)
	}

	if err := svc.UpdateWithScript(existing, content); err != nil {
		return fmt.Errorf("failed to update command: %w", err)
	}

	fmt.Printf("✓ Command '%s' updated: %s\n", existing.Name, path)
	return nil
}

func editSteps(existing domain.Command) error {
	tmp, err := os.CreateTemp("", "crafter-edit-*.txt")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	path := tmp.Name()
	defer func() { _ = os.Remove(path) }()

	header := "# Edit steps, one per line. Empty lines and '#' lines are ignored.\n"
	if existing.Type == domain.ShellCommand {
		header = "# Edit the shell command. One non-empty line.\n"
	}

	body := header + strings.Join(existing.Steps, "\n") + "\n"
	if _, err := tmp.WriteString(body); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("failed to write temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("failed to close temp file: %w", err)
	}

	if err := editor.Open(path); err != nil {
		return err
	}

	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to read edited steps: %w", err)
	}
	defer f.Close()

	steps, err := parseSteps(f, existing.Type)
	if err != nil {
		return err
	}
	if len(steps) == 0 {
		return fmt.Errorf("no steps found, command '%s' not updated", existing.Name)
	}

	existing.Steps = steps
	if err := svc.Update(existing); err != nil {
		return fmt.Errorf("failed to update command: %w", err)
	}

	fmt.Printf("✓ Command '%s' updated (%d step(s))\n", existing.Name, len(steps))
	return nil
}

func parseSteps(r io.Reader, typ domain.CommandType) ([]string, error) {
	var steps []string

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		steps = append(steps, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read steps: %w", err)
	}

	if typ == domain.ShellCommand && len(steps) > 1 {
		return nil, fmt.Errorf("shell command must be one line, got %d", len(steps))
	}

	return steps, nil
}
