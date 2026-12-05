package cmd

import (
	"fmt"

	"github.com/inadiooouuu/command-crafter/internal/symlink"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete [command-name]",
	Short: "Delete a custom command",
	Long: `Delete a previously created custom command by name.

Example:
  crafter delete hello`,
	Args: cobra.ExactArgs(1),
	RunE: runDelete,
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}

func runDelete(cmd *cobra.Command, args []string) error {
	name := args[0]

	if err := svc.Delete(name); err != nil {
		return fmt.Errorf("failed to delete command '%s': %w", name, err)
	}

	_ = symlink.Remove(name, symlink.BinDir(svc.ConfigDir()))

	fmt.Printf("✓ Command '%s' deleted successfully\n", name)
	return nil
}
