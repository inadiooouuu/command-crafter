package editor

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/inadiooouuu/command-crafter/internal/domain"
)

var fallbacks = []string{"nvim", "nano", "vi"}

func Command() string {
	for _, env := range []string{"VISUAL", "EDITOR"} {
		if v := strings.TrimSpace(os.Getenv(env)); v != "" {
			return v
		}
	}
	for _, bin := range fallbacks {
		if _, err := exec.LookPath(bin); err == nil {
			return bin
		}
	}
	return ""
}

func Open(path string) error {
	cmdline := Command()
	if cmdline == "" {
		return fmt.Errorf("no editor found: set $VISUAL or $EDITOR")
	}

	fields := strings.Fields(cmdline)
	c := exec.Command(fields[0], append(fields[1:], path)...)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr

	if err := c.Run(); err != nil {
		return fmt.Errorf("editor %q failed: %w", fields[0], err)
	}
	return nil
}

func ParseSteps(r io.Reader, typ domain.CommandType) ([]string, error) {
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
