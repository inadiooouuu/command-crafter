package paths

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

func ConfigDir() (string, error) {
	if runtime.GOOS == "windows" {
		base := os.Getenv("APPDATA")
		if base == "" {
			return "", fmt.Errorf("APPDATA environment variable is not set")
		}
		return filepath.Join(base, "crafter"), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get user home directory: %w", err)
	}
	return filepath.Join(home, ".crafter"), nil
}

func Scripts(configDir string) string { return filepath.Join(configDir, "scripts") }

func Templates(configDir string) string { return filepath.Join(configDir, "templates") }

func Bin(configDir string) string { return filepath.Join(configDir, "bin") }

func Script(configDir, name string) string {
	return filepath.Join(Scripts(configDir), name+scriptExt())
}

func EnsureDirs(configDir string) error {
	for _, dir := range []string{Scripts(configDir), Templates(configDir)} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}
	return nil
}

func scriptExt() string {
	if runtime.GOOS == "windows" {
		return ".bat"
	}
	return ".sh"
}
