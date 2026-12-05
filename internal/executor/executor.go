package executor

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Danni4421/command-crafter/internal/domain"
)

// Executor defines the interface for running commands.
type Executor interface {
	// Execute runs a command based on its type (shell, script, sequence).
	Execute(cmd domain.Command, args []string) error
}

// ShellExecutor implements Executor using os/exec.
type ShellExecutor struct{}

// NewShellExecutor creates a new ShellExecutor.
func NewShellExecutor() *ShellExecutor {
	return &ShellExecutor{}
}

// Execute dispatches the command to the appropriate execution strategy.
func (e *ShellExecutor) Execute(cmd domain.Command, args []string) error {
	// Root directory for placeholders
	home, _ := os.UserHomeDir()
	configDir := filepath.Join(home, ".crafter")
	if runtime.GOOS == "windows" {
		configDir = filepath.Join(os.Getenv("APPDATA"), "crafter")
	}

	steps := e.replacePlaceholders(cmd.Steps, args, configDir)

	switch cmd.Type {
	case domain.ShellCommand:
		return e.executeShell(steps)
	case domain.ScriptCommand:
		return e.executeScript(steps)
	case domain.SequenceCommand:
		return e.executeSequence(steps)
	default:
		return domain.ErrInvalidCommandType
	}
}

// replacePlaceholders substitutes placeholders in steps.
// Supports: $1, $2 (args), {{templates}}, {{config}}
func (e *ShellExecutor) replacePlaceholders(steps []string, args []string, configDir string) []string {
	templatesDir := filepath.Join(configDir, "templates")

	result := make([]string, len(steps))
	for i, step := range steps {
		replaced := step

		// Replace positional arguments
		for j, arg := range args {
			placeholder := fmt.Sprintf("$%d", j+1)
			replaced = strings.ReplaceAll(replaced, placeholder, arg)
		}

		// Replace directory placeholders
		replaced = strings.ReplaceAll(replaced, "{{templates}}", templatesDir)
		replaced = strings.ReplaceAll(replaced, "{{config}}", configDir)

		result[i] = replaced
	}
	return result
}

// executeShell runs a single shell command.
func (e *ShellExecutor) executeShell(steps []string) error {
	if len(steps) == 0 {
		return fmt.Errorf("no command steps provided")
	}

	command := strings.Join(steps, " ")
	return e.runCommand(command)
}

// executeScript runs a script file (.sh on Linux/macOS, .bat on Windows).
func (e *ShellExecutor) executeScript(steps []string) error {
	if len(steps) == 0 {
		return fmt.Errorf("no script path provided")
	}

	scriptPath := steps[0]

	// Verify script file exists
	if _, err := os.Stat(scriptPath); os.IsNotExist(err) {
		return fmt.Errorf("script file not found: %s", scriptPath)
	}

	var shellCmd *exec.Cmd
	if runtime.GOOS == "windows" {
		shellCmd = exec.Command("cmd", "/C", scriptPath)
	} else {
		shellCmd = exec.Command("sh", scriptPath)
	}

	shellCmd.Stdout = os.Stdout
	shellCmd.Stderr = os.Stderr
	shellCmd.Stdin = os.Stdin

	fmt.Printf("▶ Running script: %s\n", scriptPath)

	if err := shellCmd.Run(); err != nil {
		return fmt.Errorf("script execution failed: %w", err)
	}

	return nil
}

// executeSequence runs multiple commands sequentially, stopping on first error.
func (e *ShellExecutor) executeSequence(steps []string) error {
	if len(steps) == 0 {
		return fmt.Errorf("no command steps provided")
	}

	for i, step := range steps {
		fmt.Printf("▶ Step [%d/%d]: %s\n", i+1, len(steps), step)

		if err := e.runCommand(step); err != nil {
			return fmt.Errorf("step %d failed (%s): %w", i+1, step, err)
		}

		fmt.Printf("✓ Step [%d/%d] completed\n", i+1, len(steps))
	}

	return nil
}

// runCommand executes a single command string via the system shell.
func (e *ShellExecutor) runCommand(command string) error {
	var shellCmd *exec.Cmd

	if runtime.GOOS == "windows" {
		shellCmd = exec.Command("cmd", "/C", command)
	} else {
		shellCmd = exec.Command("sh", "-c", command)
	}

	shellCmd.Stdout = os.Stdout
	shellCmd.Stderr = os.Stderr
	shellCmd.Stdin = os.Stdin

	return shellCmd.Run()
}
