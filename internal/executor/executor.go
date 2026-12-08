package executor

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/inadiooouuu/command-crafter/internal/domain"
)

type Executor interface {
	Execute(cmd domain.Command, args []string) error
}

type ShellExecutor struct {
	configDir string
	out       io.Writer
}

func New(configDir string, out io.Writer) *ShellExecutor {
	if out == nil {
		out = io.Discard
	}
	return &ShellExecutor{configDir: configDir, out: out}
}

func (e *ShellExecutor) Execute(cmd domain.Command, args []string) error {
	steps := substitute(cmd.Steps, args, e.configDir)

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

func (e *ShellExecutor) executeShell(steps []string) error {
	if len(steps) == 0 {
		return fmt.Errorf("no command steps provided")
	}
	return e.runCommand(strings.Join(steps, " "))
}

func (e *ShellExecutor) executeScript(steps []string) error {
	if len(steps) == 0 {
		return fmt.Errorf("no script path provided")
	}

	scriptPath := steps[0]
	if _, err := os.Stat(scriptPath); os.IsNotExist(err) {
		return fmt.Errorf("script file not found: %s", scriptPath)
	}

	fmt.Fprintf(e.out, "▶ Running script: %s\n", scriptPath)
	name, args := shellArgs(scriptPath)
	return e.run(name, args...)
}

func (e *ShellExecutor) executeSequence(steps []string) error {
	if len(steps) == 0 {
		return fmt.Errorf("no command steps provided")
	}

	for i, step := range steps {
		fmt.Fprintf(e.out, "▶ Step [%d/%d]: %s\n", i+1, len(steps), step)
		if err := e.runCommand(step); err != nil {
			return fmt.Errorf("step %d failed (%s): %w", i+1, step, err)
		}
		fmt.Fprintf(e.out, "✓ Step [%d/%d] completed\n", i+1, len(steps))
	}
	return nil
}

func (e *ShellExecutor) runCommand(command string) error {
	name, args := commandArgs(command)
	return e.run(name, args...)
}

func (e *ShellExecutor) run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func shellArgs(scriptPath string) (string, []string) {
	if runtime.GOOS == "windows" {
		return "cmd", []string{"/C", scriptPath}
	}
	return "sh", []string{scriptPath}
}

func commandArgs(command string) (string, []string) {
	if runtime.GOOS == "windows" {
		return "cmd", []string{"/C", command}
	}
	return "sh", []string{"-c", command}
}
