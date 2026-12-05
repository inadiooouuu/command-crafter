package symlink

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// BinDir returns the directory where command symlinks are stored.
func BinDir(configDir string) string {
	return filepath.Join(configDir, "bin")
}

// CheckConflict checks whether a command with the given name already exists in PATH outside binDir.
func CheckConflict(name, binDir string) (string, bool) {
	found, err := exec.LookPath(name)
	if err != nil {
		return "", false
	}

	absFound, err := filepath.Abs(found)
	if err != nil {
		return found, true
	}

	absBinDir, err := filepath.Abs(binDir)
	if err == nil && filepath.Dir(absFound) == absBinDir {
		return "", false
	}

	return absFound, true
}

// Create creates a symlink for name pointing to targetExe inside binDir.
func Create(name, targetExe, binDir string) (string, error) {
	if err := os.MkdirAll(binDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create bin directory: %w", err)
	}

	linkName := name
	if runtime.GOOS == "windows" && !strings.HasSuffix(strings.ToLower(linkName), ".exe") {
		linkName += ".exe"
	}
	linkPath := filepath.Join(binDir, linkName)

	if info, err := os.Lstat(linkPath); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			if err := os.Remove(linkPath); err != nil {
				return "", fmt.Errorf("failed to replace existing symlink: %w", err)
			}
		} else {
			return "", fmt.Errorf("non-symlink file already exists at %s", linkPath)
		}
	}

	if err := os.Symlink(targetExe, linkPath); err != nil {
		return "", fmt.Errorf("failed to create symlink: %w", err)
	}

	return linkPath, nil
}

// Remove deletes the symlink for name inside binDir if it exists.
func Remove(name, binDir string) error {
	linkName := name
	if runtime.GOOS == "windows" && !strings.HasSuffix(strings.ToLower(linkName), ".exe") {
		linkName += ".exe"
	}
	linkPath := filepath.Join(binDir, linkName)

	if err := os.Remove(linkPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove symlink: %w", err)
	}
	return nil
}

// InPath reports whether dir is present in the PATH environment variable.
func InPath(dir string) bool {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		absDir = dir
	}

	for _, entry := range filepath.SplitList(os.Getenv("PATH")) {
		if entry == "" {
			continue
		}
		absEntry, err := filepath.Abs(entry)
		if err != nil {
			absEntry = entry
		}
		if absEntry == absDir {
			return true
		}
	}
	return false
}
