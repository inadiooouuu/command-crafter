package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Danni4421/command-crafter/internal/domain"
	"github.com/Danni4421/command-crafter/internal/prompt"
	"github.com/Danni4421/command-crafter/internal/symlink"
	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new custom command",
	Long: `Create a new custom command that will be stored in your config directory.

Examples:
  # Create a single shell command
  crafter create --name hello --description "Say hello" --type shell --steps "echo Hello World"

  # Create a multi-step sequence
  crafter create --name deploy --description "Deploy app" --type sequence --steps "go build,go test,./deploy.sh"

  # Create a script command
  crafter create --name backup --description "Run backup" --type script --steps "/path/to/backup.sh"`,
	RunE: runCreate,
}

func init() {
	createCmd.Flags().StringP("name", "n", "", "Command name (required)")
	createCmd.Flags().StringP("description", "d", "", "Command description")
	createCmd.Flags().StringP("type", "t", "shell", "Command type: shell, script, or sequence")
	createCmd.Flags().StringP("steps", "s", "", "Command steps, comma-separated for sequence")
	createCmd.Flags().StringP("file", "f", "", "Source script file for complex logic")
	createCmd.Flags().Bool("symlink", false, "Create a symlink in ~/.crafter/bin to run as a standalone command")
	createCmd.Flags().Bool("force", false, "Allow symlinking even if command name already exists in PATH")

	createCmd.MarkFlagRequired("name")

	rootCmd.AddCommand(createCmd)
}

func runCreate(cmd *cobra.Command, args []string) error {
	name, _ := cmd.Flags().GetString("name")
	description, _ := cmd.Flags().GetString("description")
	cmdType, _ := cmd.Flags().GetString("type")
	stepsRaw, _ := cmd.Flags().GetString("steps")
	filePath, _ := cmd.Flags().GetString("file")

	if !cmd.Flags().Changed("steps") && !cmd.Flags().Changed("file") {
		return fmt.Errorf("either --steps or --file flag is required")
	}

	newCmd := domain.Command{
		Name:        name,
		Description: description,
		Type:        domain.CommandType(cmdType),
	}

	if cmd.Flags().Changed("file") {
		scriptContent, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("failed to read script file: %w", err)
		}

		if err := svc.CreateWithScript(newCmd, scriptContent); err != nil {
			return fmt.Errorf("failed to create command from script: %w", err)
		}
	} else {
		var steps []string
		if cmdType == "sequence" {
			for _, s := range strings.Split(stepsRaw, ",") {
				trimmed := strings.TrimSpace(s)
				if trimmed != "" {
					steps = append(steps, trimmed)
				}
			}
		} else {
			steps = []string{stepsRaw}
		}
		newCmd.Steps = steps

		if err := svc.Create(newCmd); err != nil {
			return fmt.Errorf("failed to create command: %w", err)
		}
	}

	fmt.Printf("✓ Command '%s' created successfully\n", name)

	wantSymlink, _ := cmd.Flags().GetBool("symlink")
	force, _ := cmd.Flags().GetBool("force")
	binDir := symlink.BinDir(svc.ConfigDir())
	conflictPath, hasConflict := symlink.CheckConflict(name, binDir)

	if cmd.Flags().Changed("symlink") {
		if wantSymlink && hasConflict && !force {
			return fmt.Errorf("command '%s' already exists in PATH at %s (use --force to symlink anyway)", name, conflictPath)
		}
	} else if prompt.IsInteractive() {
		var warning string
		if hasConflict {
			warning = fmt.Sprintf("'%s' already exists in PATH at %s", name, conflictPath)
		}
		confirmed, err := prompt.Confirm(fmt.Sprintf("Create symlink for '%s' in %s?", name, binDir), warning, false)
		if err != nil {
			return fmt.Errorf("prompt failed: %w", err)
		}
		wantSymlink = confirmed
	}

	if wantSymlink {
		exePath, err := os.Executable()
		if err != nil {
			return fmt.Errorf("failed to locate crafter executable: %w", err)
		}
		if resolved, err := filepath.EvalSymlinks(exePath); err == nil {
			exePath = resolved
		}

		linkPath, err := symlink.Create(name, exePath, binDir)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Symlink created: %s\n", linkPath)
		if !symlink.InPath(binDir) {
			fmt.Printf("Note: add %s to the end of your PATH to run '%s' directly.\n", binDir, name)
		}
	}

	return nil
}
