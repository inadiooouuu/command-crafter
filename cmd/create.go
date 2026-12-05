package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/Danni4421/command-crafter/internal/domain"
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
		// Parse steps: split by comma for sequence, single item for shell/script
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
	return nil
}
