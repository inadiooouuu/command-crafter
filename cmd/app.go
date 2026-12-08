package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/inadiooouuu/command-crafter/internal/executor"
	"github.com/inadiooouuu/command-crafter/internal/logger"
	"github.com/inadiooouuu/command-crafter/internal/paths"
	"github.com/inadiooouuu/command-crafter/internal/service"
	"github.com/inadiooouuu/command-crafter/internal/storage"
)

type App struct {
	svc       *service.CommandService
	log       *logger.Logger
	store     storage.Storage
	configDir string
	out       io.Writer
}

func New() (*App, error) {
	configDir, err := paths.ConfigDir()
	if err != nil {
		return nil, fmt.Errorf("failed to resolve config directory: %w", err)
	}

	store, err := storage.NewSQLiteStorageAt(configDir)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize storage: %w", err)
	}

	log, err := logger.New(configDir)
	if err != nil {
		_ = store.Close()
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}

	app := &App{
		store:     store,
		log:       log,
		configDir: configDir,
		out:       os.Stdout,
	}
	app.svc = service.New(service.Deps{
		Commands:  store,
		Scripts:   store,
		Templates: store,
		Executor:  executor.New(configDir, os.Stdout),
		Logger:    log,
	})
	return app, nil
}

func (a *App) Close() {
	_ = a.store.Close()
	a.log.Close()
}

func (a *App) binDir() string { return paths.Bin(a.configDir) }

func (a *App) printf(format string, args ...interface{}) {
	fmt.Fprintf(a.out, format, args...)
}
