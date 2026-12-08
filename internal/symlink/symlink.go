package symlink

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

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

func Create(name, targetExe, binDir string) (string, error) {
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return "", fmt.Errorf("failed to create bin directory: %w", err)
	}

	linkPath := linkPath(name, binDir)
	if info, err := os.Lstat(linkPath); err == nil {
		if info.Mode()&os.ModeSymlink == 0 {
			return "", fmt.Errorf("non-symlink file already exists at %s", linkPath)
		}
		if err := os.Remove(linkPath); err != nil {
			return "", fmt.Errorf("failed to replace existing symlink: %w", err)
		}
	}

	if err := os.Symlink(targetExe, linkPath); err != nil {
		return "", fmt.Errorf("failed to create symlink: %w", err)
	}
	return linkPath, nil
}

func Remove(name, binDir string) error {
	if err := os.Remove(linkPath(name, binDir)); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove symlink: %w", err)
	}
	return nil
}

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

func linkPath(name, binDir string) string {
	if runtime.GOOS == "windows" && !strings.HasSuffix(strings.ToLower(name), ".exe") {
		name += ".exe"
	}
	return filepath.Join(binDir, name)
}
