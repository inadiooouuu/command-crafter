package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all custom commands",
	Long: `Display a table of all registered custom commands.

Example:
  crafter list`,
	RunE: runList,
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func runList(cmd *cobra.Command, args []string) error {
	commands, err := svc.List()
	if err != nil {
		return fmt.Errorf("failed to list commands: %w", err)
	}

	if len(commands) == 0 {
		fmt.Println("No commands found. Use 'crafter create' to add one.")
		return nil
	}

	// Print table header
	fmt.Println()
	fmt.Printf("  %-20s %-12s %-30s %s\n", "NAME", "TYPE", "DESCRIPTION", "STEPS")
	fmt.Printf("  %-20s %-12s %-30s %s\n",
		strings.Repeat("─", 20),
		strings.Repeat("─", 12),
		strings.Repeat("─", 30),
		strings.Repeat("─", 30),
	)

	for _, c := range commands {
		stepsPreview := strings.Join(c.Steps, " → ")
		if len(stepsPreview) > 40 {
			stepsPreview = stepsPreview[:37] + "..."
		}

		desc := c.Description
		if len(desc) > 28 {
			desc = desc[:25] + "..."
		}

		fmt.Printf("  %-20s %-12s %-30s %s\n", c.Name, c.Type, desc, stepsPreview)
	}

	fmt.Printf("\n  Total: %d command(s)\n\n", len(commands))

	return nil
}
