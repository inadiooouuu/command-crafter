package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func newTemplatesCmd(app *App) *cobra.Command {
	templates := &cobra.Command{
		Use:   "templates",
		Short: "Manage custom templates",
	}

	templates.AddCommand(
		&cobra.Command{
			Use:   "add [name] [file-path]",
			Short: "Add a new template from a file",
			Args:  cobra.ExactArgs(2),
			RunE: func(_ *cobra.Command, args []string) error {
				content, err := os.ReadFile(args[1])
				if err != nil {
					return fmt.Errorf("failed to read file: %w", err)
				}
				if err := app.svc.CreateTemplate(args[0], content); err != nil {
					return err
				}
				app.printf("✓ Template '%s' added successfully\n", args[0])
				return nil
			},
		},
		&cobra.Command{
			Use:   "list",
			Short: "List all custom templates",
			RunE: func(_ *cobra.Command, _ []string) error {
				names, err := app.svc.ListTemplates()
				if err != nil {
					return err
				}
				if len(names) == 0 {
					app.printf("No templates found.\n")
					return nil
				}
				app.printf("Custom Templates:\n")
				for _, name := range names {
					app.printf("  - %s\n", name)
				}
				return nil
			},
		},
		&cobra.Command{
			Use:   "remove [name]",
			Short: "Remove a template",
			Args:  cobra.ExactArgs(1),
			RunE: func(_ *cobra.Command, args []string) error {
				if err := app.svc.DeleteTemplate(args[0]); err != nil {
					return err
				}
				app.printf("✓ Template '%s' removed successfully\n", args[0])
				return nil
			},
		},
	)

	return templates
}
