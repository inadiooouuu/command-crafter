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
	"github.com/inadiooouuu/command-crafter/internal/tui"
	"github.com/spf13/cobra"
)

func newCreateCmd(app *App) *cobra.Command {
	create := &cobra.Command{
		Use:   "create",
		Short: "Create a new custom command",
		Long: `Create a new custom command that will be stored in your config directory.

Run 'crafter create' with no flags for an interactive prompt, or pass flags:
  crafter create --name hello --description "Say hello" --type shell --steps "echo Hello World"
  crafter create --name deploy --description "Deploy app" --type sequence --steps "go build,go test,./deploy.sh"
  crafter create --name backup --description "Run backup" --type script --file /path/to/backup.sh

Omitting --file for a script command names the script after the command
and opens it in $VISUAL, $EDITOR, nvim, nano, or vi.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return app.createFromFlags(cmd)
		},
	}

	create.Flags().StringP("name", "n", "", "Command name")
	create.Flags().StringP("description", "d", "", "Command description")
	create.Flags().StringP("type", "t", "shell", "Command type: shell, script, or sequence")
	create.Flags().StringP("steps", "s", "", "Command steps, comma-separated for sequence")
	create.Flags().StringP("file", "f", "", "Source script file for complex logic")
	create.Flags().Bool("symlink", false, "Create a symlink in the bin directory to run as a standalone command")
	create.Flags().Bool("force", false, "Allow symlinking even if command name already exists in PATH")

	return create
}

func (a *App) createFromFlags(cmd *cobra.Command) error {
	binDir := a.binDir()

	if cmd.Flags().NFlag() == 0 && tui.IsInteractive() {
		return a.createInteractive(binDir)
	}

	name := strings.TrimSpace(stringFlag(cmd, "name"))
	if name == "" {
		return fmt.Errorf("--name flag is required")
	}

	command := domain.Command{
		Name:        name,
		Description: stringFlag(cmd, "description"),
		Type:        domain.CommandType(stringFlag(cmd, "type")),
	}

	if !cmd.Flags().Changed("steps") && !cmd.Flags().Changed("file") && command.Type != domain.ScriptCommand {
		return fmt.Errorf("either --steps or --file flag is required")
	}

	filePath := stringFlag(cmd, "file")
	command.Steps = parseFlagSteps(stringFlag(cmd, "steps"), command.Type)

	if err := a.createCommand(command, filePath); err != nil {
		return err
	}
	a.printf("✓ Command '%s' created successfully\n", name)

	return a.confirmSymlink(cmd, name, binDir)
}

func (a *App) createInteractive(binDir string) error {
	res, err := prompt.RunCreateWizard(prompt.WizardDeps{
		BinDir: binDir,
		CheckExists: func(name string) bool {
			_, err := a.svc.Get(name)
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
		a.printf("Cancelled.\n")
		return nil
	}

	if err := a.createCommand(res.Command, res.FilePath); err != nil {
		return err
	}
	a.printf("✓ Command '%s' created successfully\n", res.Command.Name)

	if res.WantSymlink {
		return a.createSymlink(res.Command.Name, binDir)
	}
	return nil
}

func (a *App) createCommand(command domain.Command, filePath string) error {
	if command.Type != domain.ScriptCommand {
		if err := a.svc.Create(command); err != nil {
			return fmt.Errorf("failed to create command: %w", err)
		}
		return nil
	}

	content, err := a.scriptContent(filePath, command.Name)
	if err != nil {
		return err
	}
	if err := a.svc.CreateWithScript(command, content); err != nil {
		return fmt.Errorf("failed to create command from script: %w", err)
	}
	a.printf("✓ Script saved: %s\n", a.svc.ScriptPath(command.Name))
	return nil
}

func (a *App) confirmSymlink(cmd *cobra.Command, name, binDir string) error {
	wantSymlink, _ := cmd.Flags().GetBool("symlink")
	force, _ := cmd.Flags().GetBool("force")
	conflictPath, hasConflict := symlink.CheckConflict(name, binDir)

	if cmd.Flags().Changed("symlink") {
		if wantSymlink && hasConflict && !force {
			return fmt.Errorf("command '%s' already exists in PATH at %s (use --force to symlink anyway)", name, conflictPath)
		}
	} else if tui.IsInteractive() {
		warning := ""
		if hasConflict {
			warning = fmt.Sprintf("'%s' already exists in PATH at %s", name, conflictPath)
		}
		confirmed, err := prompt.Confirm(fmt.Sprintf("Create symlink for '%s' in %s?", name, binDir), warning, false)
		if err != nil {
			return fmt.Errorf("prompt failed: %w", err)
		}
		wantSymlink = confirmed
	}

	if !wantSymlink {
		return nil
	}
	return a.createSymlink(name, binDir)
}

func (a *App) createSymlink(name, binDir string) error {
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
	a.printf("✓ Symlink created: %s\n", linkPath)
	if !symlink.InPath(binDir) {
		a.printf("Note: add %s to the end of your PATH to run '%s' directly.\n", binDir, name)
	}
	return nil
}

func parseFlagSteps(raw string, typ domain.CommandType) []string {
	if typ != domain.SequenceCommand {
		return []string{raw}
	}

	var steps []string
	for _, step := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(step); trimmed != "" {
			steps = append(steps, trimmed)
		}
	}
	return steps
}

func stringFlag(cmd *cobra.Command, name string) string {
	value, _ := cmd.Flags().GetString(name)
	return value
}

func (a *App) scriptContent(filePath, name string) ([]byte, error) {
	if filePath == "" {
		return a.editScript(name)
	}
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read script file: %w", err)
	}
	return content, nil
}

func (a *App) editScript(name string) ([]byte, error) {
	path, content, err := a.openScript(name)
	if err != nil {
		return nil, err
	}
	if len(strings.TrimSpace(string(content))) == 0 {
		_ = os.Remove(path)
		return nil, fmt.Errorf("script for '%s' is empty, command not created", name)
	}
	return content, nil
}

func (a *App) openScript(name string) (string, []byte, error) {
	path := a.svc.ScriptPath(name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return path, nil, fmt.Errorf("failed to create scripts directory: %w", err)
	}
	if err := editor.Open(path); err != nil {
		return path, nil, err
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return path, nil, fmt.Errorf("failed to read script: %w", err)
	}
	return path, content, nil
}
