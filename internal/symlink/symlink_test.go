package symlink

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/inadiooouuu/command-crafter/internal/paths"
)

func TestSymlinkCreateCheckRemove(t *testing.T) {
	tmp := t.TempDir()
	binDir := paths.Bin(tmp)

	target := filepath.Join(tmp, "crafter")
	if err := os.WriteFile(target, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("write target: %v", err)
	}

	linkPath, err := Create("mycmd", target, binDir)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	dest, err := os.Readlink(linkPath)
	if err != nil || dest != target {
		t.Fatalf("Readlink = %q (%v), want %q", dest, err, target)
	}

	if _, conflict := CheckConflict("sh", binDir); !conflict {
		t.Fatalf("expected conflict for system command 'sh'")
	}

	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	if path, conflict := CheckConflict("mycmd", binDir); conflict {
		t.Fatalf("unexpected self-conflict for mycmd at %s", path)
	}

	if err := Remove("mycmd", binDir); err != nil {
		t.Fatalf("Remove failed: %v", err)
	}
	if _, err := os.Lstat(linkPath); !os.IsNotExist(err) {
		t.Fatalf("expected symlink removed, got err=%v", err)
	}
}
