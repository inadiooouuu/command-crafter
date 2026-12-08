package editor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCommandPrefersVisual(t *testing.T) {
	t.Setenv("VISUAL", "my-visual")
	t.Setenv("EDITOR", "my-editor")
	if got := Command(); got != "my-visual" {
		t.Fatalf("Command() = %q, want my-visual", got)
	}

	t.Setenv("VISUAL", "")
	if got := Command(); got != "my-editor" {
		t.Fatalf("Command() = %q, want my-editor", got)
	}
}

func TestOpenRunsEditor(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "ran")
	fake := filepath.Join(dir, "fake-editor")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\ntouch "+marker+"\n"), 0755); err != nil {
		t.Fatalf("write fake editor: %v", err)
	}

	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", fake)

	path := filepath.Join(dir, "script.sh")
	if err := os.WriteFile(path, nil, 0644); err != nil {
		t.Fatalf("write script: %v", err)
	}
	if err := Open(path); err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("editor did not run: %v", err)
	}
}
