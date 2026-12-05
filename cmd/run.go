package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run [command-name]",
	Short: "Run a custom command by name",
	Long: `Execute a previously created custom command.

This is an alternative to using the dynamically loaded sub-commands.
Both 'crafter run hello' and 'crafter hello' will execute the same command.

Examples:
  crafter run hello
  crafter run deploy`,
	Args: cobra.MinimumNArgs(1),
	RunE: runRun,
}

func init() {
	rootCmd.AddCommand(runCmd)
}

func runRun(cmd *cobra.Command, args []string) error {
	name := args[0]
	remainingArgs := args[1:]

	fmt.Printf("⚡ Running command '%s'...\n\n", name)

	if err := svc.Run(name, remainingArgs); err != nil {
		return fmt.Errorf("command '%s' failed: %w", name, err)
	}

	fmt.Printf("\n✓ Command '%s' finished successfully\n", name)
	return nil
}
