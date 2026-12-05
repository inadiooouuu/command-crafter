package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var templatesCmd = &cobra.Command{
	Use:   "templates",
	Short: "Manage custom templates",
}

var addTemplateCmd = &cobra.Command{
	Use:   "add [name] [file-path]",
	Short: "Add a new template from a file",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		filePath := args[1]

		content, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("failed to read file: %w", err)
		}

		if err := svc.CreateTemplate(name, content); err != nil {
			return err
		}

		fmt.Printf("✓ Template '%s' added successfully\n", name)
		return nil
	},
}

var listTemplatesCmd = &cobra.Command{
	Use:   "list",
	Short: "List all custom templates",
	RunE: func(cmd *cobra.Command, args []string) error {
		templates, err := svc.ListTemplates()
		if err != nil {
			return err
		}

		if len(templates) == 0 {
			fmt.Println("No templates found.")
			return nil
		}

		fmt.Println("Custom Templates:")
		for _, t := range templates {
			fmt.Printf("  - %s\n", t)
		}
		return nil
	},
}

var removeTemplateCmd = &cobra.Command{
	Use:   "remove [name]",
	Short: "Remove a template",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		if err := svc.DeleteTemplate(name); err != nil {
			return err
		}
		fmt.Printf("✓ Template '%s' removed successfully\n", name)
		return nil
	},
}

func init() {
	templatesCmd.AddCommand(addTemplateCmd)
	templatesCmd.AddCommand(listTemplatesCmd)
	templatesCmd.AddCommand(removeTemplateCmd)
	rootCmd.AddCommand(templatesCmd)
}
