package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func newListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all custom commands",
		Long: `Display a table of all registered custom commands.

Example:
  crafter list`,
		RunE: func(_ *cobra.Command, _ []string) error {
			return app.list()
		},
	}
}

func (a *App) list() error {
	commands, err := a.svc.List()
	if err != nil {
		return fmt.Errorf("failed to list commands: %w", err)
	}

	if len(commands) == 0 {
		a.printf("No commands found. Use 'crafter create' to add one.\n")
		return nil
	}

	a.printf("\n")
	a.printf("  %-20s %-12s %-30s %s\n", "NAME", "TYPE", "DESCRIPTION", "STEPS")
	a.printf("  %-20s %-12s %-30s %s\n",
		strings.Repeat("─", 20),
		strings.Repeat("─", 12),
		strings.Repeat("─", 30),
		strings.Repeat("─", 30),
	)

	for _, command := range commands {
		a.printf("  %-20s %-12s %-30s %s\n",
			command.Name,
			command.Type,
			truncate(command.Description, 28),
			truncate(strings.Join(command.Steps, " → "), 40),
		)
	}

	a.printf("\n  Total: %d command(s)\n\n", len(commands))
	return nil
}

func truncate(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	return text[:limit-3] + "..."
}
