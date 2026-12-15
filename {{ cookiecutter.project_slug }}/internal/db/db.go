// Package db owns database connections, migrations, transactions, and
// dialect-independent error classification.
package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"strings"
	"time"

	"{{ cookiecutter.import_path }}/internal/config"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	_ "github.com/uptrace/bun/driver/pgdriver"
	_ "modernc.org/sqlite"
)

// DB wraps a bun database handle.
type DB struct {
	*bun.DB
}

// Open creates a connection pool for the configured driver and verifies that
// the database is reachable.
func Open(cfg config.DatabaseConfig) (*DB, error) {
	var (
		conn *sql.DB
		err  error
	)

	switch cfg.Driver {
	case "postgres":
		conn, err = sql.Open("pg", cfg.DSN)
	case "sqlite":
		conn, err = sql.Open("sqlite", sqliteDSN(cfg.DSN))
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", cfg.Driver)
	}
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	var bunDB *bun.DB
	switch cfg.Driver {
	case "postgres":
		bunDB = bun.NewDB(conn, pgdialect.New())
	default:
		bunDB = bun.NewDB(conn, sqlitedialect.New())
	}

	if cfg.MaxOpenConns > 0 {
		bunDB.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	if cfg.MaxIdleConns > 0 {
		bunDB.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if cfg.ConnMaxLifetime > 0 {
		bunDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)
	}

	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := conn.PingContext(pingCtx); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return &DB{DB: bunDB}, nil
}

// sqliteDSN adds the pragmas every SQLite connection needs: a busy timeout so
// concurrent writers wait instead of failing with SQLITE_BUSY, immediate
// transactions to avoid deferred-lock upgrade deadlocks, and WAL for file
// databases so readers do not block the writer. The modernc driver applies
// these parameters to every pooled connection.
func sqliteDSN(dsn string) string {
	if strings.Contains(dsn, "_pragma=busy_timeout") || strings.Contains(dsn, "_busy_timeout=") {
		return dsn
	}
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	params := []string{"_pragma=busy_timeout(5000)", "_txlock=immediate"}
	if !strings.Contains(dsn, ":memory:") {
		params = append(params,
			"_pragma=journal_mode(WAL)",
			"_pragma=synchronous(NORMAL)",
		)
	}
	return dsn + sep + strings.Join(params, "&")
}

// newMigrationProvider builds a goose provider over the supplied migration
// filesystem. PostgreSQL uses a session advisory lock so concurrent replicas
// serialize; SQLite is single-writer and needs no locker.
func newMigrationProvider(d *DB, driver string, fsys fs.FS, logger *slog.Logger) (*goose.Provider, error) {
	dialect := driver
	if dialect == "sqlite" {
		dialect = "sqlite3"
	}
	opts := []goose.ProviderOption{
		goose.WithDisableGlobalRegistry(true),
		goose.WithSlog(logger),
	}
	if driver == "postgres" {
		locker, err := lock.NewPostgresSessionLocker(lock.WithLockTimeout(5, 30))
		if err != nil {
			return nil, fmt.Errorf("create postgres migration locker: %w", err)
		}
		opts = append(opts, goose.WithSessionLocker(locker))
	}
	provider, err := goose.NewProvider(goose.Dialect(dialect), d.DB.DB, fsys, opts...)
	if err != nil {
		return nil, fmt.Errorf("create migration provider: %w", err)
	}
	return provider, nil
}

// Migrate applies the embedded goose chain. The provider is deliberately not
// closed because goose's Close closes the application-owned *sql.DB.
func (d *DB) Migrate(ctx context.Context, driver string, fsys fs.FS, logger *slog.Logger, timeout time.Duration) error {
	provider, err := newMigrationProvider(d, driver, fsys, logger)
	if err != nil {
		return err
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	results, err := provider.Up(runCtx)
	if err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	for _, result := range results {
		logger.Info("migration applied", "version", result.Source.Version, "path", result.Source.Path)
	}
	return nil
}

// MigrateDown rolls back the most recent migration.
func (d *DB) MigrateDown(ctx context.Context, driver string, fsys fs.FS, logger *slog.Logger, timeout time.Duration) error {
	provider, err := newMigrationProvider(d, driver, fsys, logger)
	if err != nil {
		return err
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if _, err := provider.Down(runCtx); err != nil {
		return fmt.Errorf("roll back migration: %w", err)
	}
	return nil
}

// MigrationStatus reports the state of every migration without applying it.
func (d *DB) MigrationStatus(ctx context.Context, driver string, fsys fs.FS, logger *slog.Logger) error {
	provider, err := newMigrationProvider(d, driver, fsys, logger)
	if err != nil {
		return err
	}
	statuses, err := provider.Status(ctx)
	if err != nil {
		return fmt.Errorf("migration status: %w", err)
	}
	for _, status := range statuses {
		logger.Info("migration status",
			"version", status.Source.Version,
			"path", status.Source.Path,
			"state", string(status.State))
	}
	return nil
}

// Tx runs fn inside a transaction, committing on success and rolling back on
// error or panic.
func (d *DB) Tx(ctx context.Context, fn func(ctx context.Context, tx bun.Tx) error) (err error) {
	tx, err := d.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	committed := false
	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback()
			panic(r)
		}
		if !committed {
			_ = tx.Rollback()
		}
	}()
	if err := fn(ctx, tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	committed = true
	return nil
}

// IsNotFound reports whether err indicates that no row matched.
func IsNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}

// IsUniqueViolation reports whether err is a unique-constraint violation on
// either supported dialect.
func IsUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "duplicate key") ||
		strings.Contains(msg, "UNIQUE constraint failed") ||
		strings.Contains(msg, "constraint failed: UNIQUE")
}

// Close releases the underlying connection pool.
func (d *DB) Close() error {
	if d == nil || d.DB == nil {
		return nil
	}
	return d.DB.Close()
}
