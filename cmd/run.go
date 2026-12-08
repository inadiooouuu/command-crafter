package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newRunCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "run [command-name]",
		Short: "Run a custom command by name",
		Long: `Execute a previously created custom command.

This is an alternative to using the dynamically loaded sub-commands.
Both 'crafter run hello' and 'crafter hello' will execute the same command.

Examples:
  crafter run hello
  crafter run deploy`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return app.run(args[0], args[1:])
		},
	}
}

func (a *App) run(name string, args []string) error {
	a.printf("⚡ Running command '%s'...\n\n", name)

	if err := a.svc.Run(name, args); err != nil {
		return fmt.Errorf("command '%s' failed: %w", name, err)
	}

	a.printf("\n✓ Command '%s' finished successfully\n", name)
	return nil
}
