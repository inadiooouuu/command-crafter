/*
Copyright © 2025 Aji Hamdani Ahmad <ajihamdani@gmail.com>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/Danni4421/command-crafter/internal/domain"
	"github.com/Danni4421/command-crafter/internal/executor"
	"github.com/Danni4421/command-crafter/internal/logger"
	"github.com/Danni4421/command-crafter/internal/service"
	"github.com/Danni4421/command-crafter/internal/storage"
	"github.com/spf13/cobra"
)

var (
	svc *service.CommandService
	log *logger.Logger
)

var rootCmd = &cobra.Command{
	Use:   "crafter",
	Short: "Crafter is a dynamic CLI command builder",
	Long: `Crafter lets you create, manage, and execute custom shell commands.
Define reusable commands, multi-step sequences, and script executions 
that are stored as config files and loaded dynamically at startup.`,
}

// Execute initializes all dependencies and runs the root command.
func Execute() {
	initApp()

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

// initApp initializes all application dependencies and loads dynamic commands.
// This must run before rootCmd.Execute() so dynamic commands are registered
// and available for Cobra's command resolution.
func initApp() {
	// Initialize storage
	store, err := storage.NewFileStorage()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to initialize storage: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	log, err = logger.New(store.ConfigDir())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to initialize logger: %v\n", err)
		os.Exit(1)
	}

	// Initialize executor
	exec := executor.NewShellExecutor()

	// Initialize service
	svc = service.NewCommandService(store, exec, log)

	// Load and register dynamic commands
	loadDynamicCommands()
}

// loadDynamicCommands reads all saved commands and registers them as Cobra sub-commands.
func loadDynamicCommands() {
	commands, err := svc.List()
	if err != nil {
		log.Warn("Failed to load dynamic commands: %v", err)
		return
	}

	for _, cmd := range commands {
		registerDynamicCommand(cmd)
	}

	if len(commands) > 0 {
		log.Info("Loaded %d dynamic command(s)", len(commands))
	}
}

// registerDynamicCommand creates and registers a single dynamic Cobra command.
func registerDynamicCommand(cmd domain.Command) {
	cmdName := cmd.Name
	cmdDesc := cmd.Description

	dynamicCmd := &cobra.Command{
		Use:                cmdName,
		Short:              cmdDesc,
		Long:               fmt.Sprintf("Dynamically loaded command: %s (type: %s)", cmdName, cmd.Type),
		DisableFlagParsing: true, // Pass all arguments as-is
		RunE: func(c *cobra.Command, args []string) error {
			return svc.Run(cmdName, args)
		},
	}

	rootCmd.AddCommand(dynamicCmd)
}
