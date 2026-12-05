/*
Copyright © 2025 Aji Hamdani Ahmad <ajihamdani@gmail.com>
*/
package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/inadiooouuu/command-crafter/internal/domain"
	"github.com/inadiooouuu/command-crafter/internal/executor"
	"github.com/inadiooouuu/command-crafter/internal/logger"
	"github.com/inadiooouuu/command-crafter/internal/service"
	"github.com/inadiooouuu/command-crafter/internal/storage"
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
	store := initApp()
	defer func() {
		_ = store.Close()
		if log != nil {
			log.Close()
		}
	}()

	invoked := strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe")
	if invoked != "" && invoked != "crafter" {
		if err := svc.Run(invoked, os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

// initApp initializes all application dependencies and loads dynamic commands.
// This must run before rootCmd.Execute() so dynamic commands are registered
// and available for Cobra's command resolution.
func initApp() storage.Storage {
	store, err := storage.NewSQLiteStorage()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to initialize storage: %v\n", err)
		os.Exit(1)
	}

	log, err = logger.New(store.ConfigDir())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to initialize logger: %v\n", err)
		os.Exit(1)
	}

	exec := executor.NewShellExecutor()

	svc = service.NewCommandService(store, exec, log)

	loadDynamicCommands()
	return store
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
		DisableFlagParsing: true,
		RunE: func(c *cobra.Command, args []string) error {
			return svc.Run(cmdName, args)
		},
	}

	rootCmd.AddCommand(dynamicCmd)
}
