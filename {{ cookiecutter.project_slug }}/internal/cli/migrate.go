package cli

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"{{ cookiecutter.import_path }}/internal/config"
	"{{ cookiecutter.import_path }}/internal/db"
	"{{ cookiecutter.import_path }}/migrations"

	"github.com/spf13/cobra"
)

func openDB(logger *slog.Logger) (*db.DB, *config.Config, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, nil, fmt.Errorf("load config: %w", err)
	}
	if err = cfg.Validate(); err != nil {
		return nil, nil, fmt.Errorf("validate config: %w", err)
	}
	database, err := db.Open(cfg.Database)
	if err != nil {
		return nil, nil, err
	}
	return database, cfg, nil
}

func migrationTimeout(cfg *config.Config) time.Duration {
	timeout := time.Duration(cfg.Database.MigrationTimeout) * time.Second
	if timeout <= 0 {
		timeout = 300 * time.Second
	}
	return timeout
}

func newMigrateCommand(logger *slog.Logger) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Run database migrations",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "up",
		Short: "Apply all pending migrations",
		RunE: func(cmd *cobra.Command, args []string) error {
			database, cfg, err := openDB(logger)
			if err != nil {
				return err
			}
			defer func() { _ = database.Close() }()
			fsys, err := migrations.For(cfg.Database.Driver)
			if err != nil {
				return err
			}
			return database.Migrate(cmd.Context(), cfg.Database.Driver, fsys, logger, migrationTimeout(cfg))
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "down",
		Short: "Roll back the most recent migration",
		RunE: func(cmd *cobra.Command, args []string) error {
			database, cfg, err := openDB(logger)
			if err != nil {
				return err
			}
			defer func() { _ = database.Close() }()
			fsys, err := migrations.For(cfg.Database.Driver)
			if err != nil {
				return err
			}
			return database.MigrateDown(cmd.Context(), cfg.Database.Driver, fsys, logger, migrationTimeout(cfg))
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "status",
		Short: "Show migration status",
		RunE: func(cmd *cobra.Command, args []string) error {
			database, cfg, err := openDB(logger)
			if err != nil {
				return err
			}
			defer func() { _ = database.Close() }()
			fsys, err := migrations.For(cfg.Database.Driver)
			if err != nil {
				return err
			}
			return database.MigrationStatus(context.Background(), cfg.Database.Driver, fsys, logger)
		},
	})
	return cmd
}
