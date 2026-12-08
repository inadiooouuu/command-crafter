package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/inadiooouuu/command-crafter/internal/domain"
	"github.com/inadiooouuu/command-crafter/internal/editor"
	"github.com/inadiooouuu/command-crafter/internal/prompt"
	"github.com/inadiooouuu/command-crafter/internal/symlink"
	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new custom command",
	Long: `Create a new custom command that will be stored in your config directory.

Run 'crafter create' with no flags for an interactive prompt, or pass flags:
  crafter create --name hello --description "Say hello" --type shell --steps "echo Hello World"
  crafter create --name deploy --description "Deploy app" --type sequence --steps "go build,go test,./deploy.sh"
  crafter create --name backup --description "Run backup" --type script --file /path/to/backup.sh
  crafter create --name backup --description "Run backup" --type script

Omitting --file for a script command names the script after the command
(~/.crafter/scripts/backup.sh) and opens it in $VISUAL, $EDITOR, nvim, nano, or vi.`,
	RunE: runCreate,
}

func init() {
	createCmd.Flags().StringP("name", "n", "", "Command name")
	createCmd.Flags().StringP("description", "d", "", "Command description")
	createCmd.Flags().StringP("type", "t", "shell", "Command type: shell, script, or sequence")
	createCmd.Flags().StringP("steps", "s", "", "Command steps, comma-separated for sequence")
	createCmd.Flags().StringP("file", "f", "", "Source script file for complex logic")
	createCmd.Flags().Bool("symlink", false, "Create a symlink in ~/.crafter/bin to run as a standalone command")
	createCmd.Flags().Bool("force", false, "Allow symlinking even if command name already exists in PATH")

	rootCmd.AddCommand(createCmd)
}

func runCreate(cmd *cobra.Command, args []string) error {
	binDir := symlink.BinDir(svc.ConfigDir())

	if cmd.Flags().NFlag() == 0 && prompt.IsInteractive() {
		return runInteractiveCreate(binDir)
	}

	name, _ := cmd.Flags().GetString("name")
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("--name flag is required")
	}

	description, _ := cmd.Flags().GetString("description")
	cmdType, _ := cmd.Flags().GetString("type")
	stepsRaw, _ := cmd.Flags().GetString("steps")
	filePath, _ := cmd.Flags().GetString("file")

	if !cmd.Flags().Changed("steps") && !cmd.Flags().Changed("file") && cmdType != string(domain.ScriptCommand) {
		return fmt.Errorf("either --steps or --file flag is required")
	}

	newCmd := domain.Command{
		Name:        name,
		Description: description,
		Type:        domain.CommandType(cmdType),
	}

	if cmdType == string(domain.ScriptCommand) && !cmd.Flags().Changed("file") {
		scriptContent, err := editScript(name)
		if err != nil {
			return err
		}
		if err := svc.CreateWithScript(newCmd, scriptContent); err != nil {
			return fmt.Errorf("failed to create command from script: %w", err)
		}
		fmt.Printf("✓ Script saved: %s\n", svc.ScriptPath(name))
	} else if cmd.Flags().Changed("file") {
		scriptContent, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("failed to read script file: %w", err)
		}

		if err := svc.CreateWithScript(newCmd, scriptContent); err != nil {
			return fmt.Errorf("failed to create command from script: %w", err)
		}
		fmt.Printf("✓ Script saved: %s\n", svc.ScriptPath(name))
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
		return createCommandSymlink(name, binDir)
	}

	return nil
}

func runInteractiveCreate(binDir string) error {
	res, err := prompt.RunCreateWizard(prompt.WizardDeps{
		BinDir: binDir,
		CheckExists: func(name string) bool {
			_, err := svc.Get(name)
			return err == nil
		},
		CheckConflict: func(name string) (string, bool) {
			return symlink.CheckConflict(name, binDir)
		},
	})
	if err != nil {
		return fmt.Errorf("interactive create failed: %w", err)
	}
	if res.Canceled {
		fmt.Println("Cancelled.")
		return nil
	}

	if res.Command.Type == domain.ScriptCommand {
		content, err := scriptContent(res.FilePath, res.Command.Name)
		if err != nil {
			return err
		}
		if err := svc.CreateWithScript(res.Command, content); err != nil {
			return fmt.Errorf("failed to create command from script: %w", err)
		}
		fmt.Printf("✓ Script saved: %s\n", svc.ScriptPath(res.Command.Name))
	} else {
		if err := svc.Create(res.Command); err != nil {
			return fmt.Errorf("failed to create command: %w", err)
		}
	}

	fmt.Printf("✓ Command '%s' created successfully\n", res.Command.Name)

	if res.WantSymlink {
		return createCommandSymlink(res.Command.Name, binDir)
	}
	return nil
}

func scriptContent(filePath, name string) ([]byte, error) {
	if filePath != "" {
		content, err := os.ReadFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("failed to read script file: %w", err)
		}
		return content, nil
	}
	return editScript(name)
}

func editScript(name string) ([]byte, error) {
	path := svc.ScriptPath(name)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, fmt.Errorf("failed to create scripts directory: %w", err)
	}
	if err := editor.Open(path); err != nil {
		return nil, err
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read script: %w", err)
	}
	if len(strings.TrimSpace(string(content))) == 0 {
		_ = os.Remove(path)
		return nil, fmt.Errorf("script for '%s' is empty, command not created", name)
	}
	return content, nil
}

func createCommandSymlink(name, binDir string) error {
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
	return nil
}
