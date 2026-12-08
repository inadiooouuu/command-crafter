package editor

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

var fallbacks = []string{"nvim", "nano", "vi"}

// Command returns the editor command line: $VISUAL, then $EDITOR, then the
// first available fallback editor.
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

// Open launches the editor on path and waits for it to exit.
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
