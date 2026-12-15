// Command migrate applies or reports the embedded goose migration chain using
// the same provider, advisory lock, and timeout as the application.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	"{{ cookiecutter.import_path }}/internal/config"
	"{{ cookiecutter.import_path }}/internal/db"
	"{{ cookiecutter.import_path }}/migrations"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "migrate: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	status := flag.Bool("status", false, "print migration status instead of applying")
	down := flag.Bool("down", false, "roll back the most recent migration")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if err = cfg.Validate(); err != nil {
		return fmt.Errorf("validate config: %w", err)
	}
	database, err := db.Open(cfg.Database)
	if err != nil {
		return err
	}
	defer func() { _ = database.Close() }()

	fsys, err := migrations.For(cfg.Database.Driver)
	if err != nil {
		return err
	}
	if *status {
		return database.MigrationStatus(context.Background(), cfg.Database.Driver, fsys, logger)
	}
	timeout := time.Duration(cfg.Database.MigrationTimeout) * time.Second
	if timeout <= 0 {
		timeout = 300 * time.Second
	}
	if *down {
		return database.MigrateDown(context.Background(), cfg.Database.Driver, fsys, logger, timeout)
	}
	return database.Migrate(context.Background(), cfg.Database.Driver, fsys, logger, timeout)
}
