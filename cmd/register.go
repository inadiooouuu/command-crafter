package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/inadiooouuu/command-crafter/internal/domain"
	"github.com/spf13/cobra"
)

func invokedName() string {
	name := strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe")
	if name == "" {
		return "crafter"
	}
	return name
}

func (a *App) registerDynamicCommands(root *cobra.Command) {
	commands, err := a.svc.List()
	if err != nil {
		a.log.Warn("Failed to load dynamic commands: %v", err)
		return
	}

	for _, command := range commands {
		root.AddCommand(a.dynamicCommand(command))
	}

	if len(commands) > 0 {
		a.log.Info("Loaded %d dynamic command(s)", len(commands))
	}
}

func (a *App) dynamicCommand(command domain.Command) *cobra.Command {
	return &cobra.Command{
		Use:                command.Name,
		Short:              command.Description,
		Long:               fmt.Sprintf("Dynamically loaded command: %s (type: %s)", command.Name, command.Type),
		DisableFlagParsing: true,
		RunE: func(_ *cobra.Command, args []string) error {
			return a.svc.Run(command.Name, args)
		},
	}
}
