package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func Execute() {
	app, err := New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	defer app.Close()

	if name := invokedName(); name != "crafter" {
		if err := app.svc.Run(name, os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	if err := newRootCmd(app).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newRootCmd(app *App) *cobra.Command {
	root := &cobra.Command{
		Use:   "crafter",
		Short: "Crafter is a dynamic CLI command builder",
		Long: `Crafter lets you create, manage, and execute custom shell commands.
Define reusable commands, multi-step sequences, and script executions
that are stored as config files and loaded dynamically at startup.`,
	}

	root.AddCommand(
		newCreateCmd(app),
		newEditCmd(app),
		newRunCmd(app),
		newListCmd(app),
		newDeleteCmd(app),
		newTemplatesCmd(app),
	)
	app.registerDynamicCommands(root)
	return root
}
