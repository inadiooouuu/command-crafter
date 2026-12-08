package cmd

import (
	"fmt"

	"github.com/inadiooouuu/command-crafter/internal/symlink"
	"github.com/spf13/cobra"
)

func newDeleteCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "delete [command-name]",
		Short: "Delete a custom command",
		Long: `Delete a previously created custom command by name.

Example:
  crafter delete hello`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return app.delete(args[0])
		},
	}
}

func (a *App) delete(name string) error {
	if err := a.svc.Delete(name); err != nil {
		return fmt.Errorf("failed to delete command '%s': %w", name, err)
	}

	_ = symlink.Remove(name, a.binDir())
	a.printf("✓ Command '%s' deleted successfully\n", name)
	return nil
}
