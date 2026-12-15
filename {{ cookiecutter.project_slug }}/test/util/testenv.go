package util

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"{{ cookiecutter.import_path }}/internal/config"
	"{{ cookiecutter.import_path }}/internal/db"
	"{{ cookiecutter.import_path }}/internal/service"
	"{{ cookiecutter.import_path }}/migrations"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	_ "github.com/uptrace/bun/driver/pgdriver"
	_ "modernc.org/sqlite"
)

const testPoolSize = 4

var testDBSem = make(chan struct{}, 2)

// TestEnv owns a migrated, isolated database and its service graph.
type TestEnv struct {
	DB       *db.DB
	Services *service.Services
	DBName   string
}

// NewTestServices creates an isolated database and service graph for a test.
func NewTestServices(t *testing.T, secret, apiKey string) *service.Services {
	t.Helper()
	env := NewTestEnv(t)
	services := service.NewServices(env.DB, slog.Default(), secret, apiKey)
	return services
}

// NewTestEnv creates a migrated database for one test. SQLite copies a
// per-package migrated template file; PostgreSQL clones a per-package migrated
// template database into a unique database dropped after the test.
func NewTestEnv(t *testing.T) *TestEnv {
	t.Helper()
	if os.Getenv("APP_DATABASE_DRIVER") == "postgres" && os.Getenv("APP_DATABASE_DSN") != "" {
		return newPostgresTestEnv(t)
	}
	return newSQLiteTestEnv(t)
}

func packageToken() string {
	sum := sha256.Sum256([]byte(os.Args[0]))
	return hex.EncodeToString(sum[:4])
}

func dsnWithDatabase(raw, database string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("parse postgres test DSN: %w", err)
	}
	if u.Scheme == "" {
		return "", fmt.Errorf("postgres test DSN must be a URL (got %q)", raw)
	}
	u.Path = "/" + database
	return u.String(), nil
}

var (
	pgTemplateOnce sync.Once
	pgTemplateName string
	pgTemplateErr  error
)

func ensurePostgresTemplate() (string, error) {
	pgTemplateOnce.Do(func() {
		baseDSN := os.Getenv("APP_DATABASE_DSN")
		adminDSN, err := dsnWithDatabase(baseDSN, "postgres")
		if err != nil {
			pgTemplateErr = err
			return
		}
		admin, err := sql.Open("pg", adminDSN)
		if err != nil {
			pgTemplateErr = err
			return
		}
		defer admin.Close()
		admin.SetMaxOpenConns(1)

		name := fmt.Sprintf("{{ cookiecutter.project_slug }}_tpl_%s_%s", packageToken(), strings.ReplaceAll(uuid.NewString(), "-", "")[:8])
		if _, err = admin.Exec(fmt.Sprintf(`CREATE DATABASE "%s"`, name)); err != nil {
			pgTemplateErr = fmt.Errorf("create postgres template: %w", err)
			return
		}
		templateDSN, err := dsnWithDatabase(baseDSN, name)
		if err != nil {
			pgTemplateErr = err
			return
		}
		fsys, err := migrations.For("postgres")
		if err != nil {
			pgTemplateErr = err
			return
		}
		database, err := db.Open(config.DatabaseConfig{Driver: "postgres", DSN: templateDSN, MaxOpenConns: 1})
		if err != nil {
			pgTemplateErr = err
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		if err := database.Migrate(ctx, "postgres", fsys, slog.Default(), 2*time.Minute); err != nil {
			_ = database.Close()
			pgTemplateErr = fmt.Errorf("migrate postgres template: %w", err)
			return
		}
		if err := database.Close(); err != nil {
			pgTemplateErr = err
			return
		}
		pgTemplateName = name
	})
	return pgTemplateName, pgTemplateErr
}

func newPostgresTestEnv(t *testing.T) *TestEnv {
	t.Helper()
	testDBSem <- struct{}{}
	t.Cleanup(func() { <-testDBSem })

	template, err := ensurePostgresTemplate()
	require.NoError(t, err)

	baseDSN := os.Getenv("APP_DATABASE_DSN")
	adminDSN, err := dsnWithDatabase(baseDSN, "postgres")
	require.NoError(t, err)
	admin, err := sql.Open("pg", adminDSN)
	require.NoError(t, err)
	t.Cleanup(func() { _ = admin.Close() })

	name := fmt.Sprintf("{{ cookiecutter.project_slug }}_test_%s_%s", packageToken(), strings.ReplaceAll(uuid.NewString(), "-", "")[:8])
	_, err = admin.Exec(fmt.Sprintf(`CREATE DATABASE "%s" TEMPLATE "%s"`, name, template))
	require.NoError(t, err)

	// Register the drop before opening the pool so it runs after pool close.
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if _, err = admin.ExecContext(ctx, fmt.Sprintf(`DROP DATABASE IF EXISTS "%s" WITH (FORCE)`, name)); err != nil {
			t.Logf("drop postgres test database %s: %v", name, err)
		}
	})

	testDSN, err := dsnWithDatabase(baseDSN, name)
	require.NoError(t, err)
	database, err := db.Open(config.DatabaseConfig{
		Driver:       "postgres",
		DSN:          testDSN,
		MaxOpenConns: testPoolSize,
		MaxIdleConns: 2,
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	return &TestEnv{
		DB:       database,
		Services: service.NewServices(database, slog.Default(), "test-secret", "test-api-key"),
		DBName:   name,
	}
}

var (
	sqliteTemplateOnce sync.Once
	sqliteTemplatePath string
	sqliteTemplateErr  error
)

func ensureSQLiteTemplate() (string, error) {
	sqliteTemplateOnce.Do(func() {
		dir, err := os.MkdirTemp("", "go-template-sqlite-")
		if err != nil {
			sqliteTemplateErr = err
			return
		}
		path := filepath.Join(dir, "template.db")
		fsys, err := migrations.For("sqlite")
		if err != nil {
			sqliteTemplateErr = err
			return
		}
		database, err := db.Open(config.DatabaseConfig{Driver: "sqlite", DSN: path, MaxOpenConns: 1})
		if err != nil {
			sqliteTemplateErr = err
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		if err := database.Migrate(ctx, "sqlite", fsys, slog.Default(), time.Minute); err != nil {
			_ = database.Close()
			sqliteTemplateErr = err
			return
		}
		_, _ = database.ExecContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)")
		if err := database.Close(); err != nil {
			sqliteTemplateErr = err
			return
		}
		sqliteTemplatePath = path
	})
	return sqliteTemplatePath, sqliteTemplateErr
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}

func newSQLiteTestEnv(t *testing.T) *TestEnv {
	t.Helper()
	template, err := ensureSQLiteTemplate()
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), "test.db")
	require.NoError(t, copyFile(template, path))
	database, err := db.Open(config.DatabaseConfig{
		Driver:       "sqlite",
		DSN:          path,
		MaxOpenConns: testPoolSize,
		MaxIdleConns: 2,
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })
	return &TestEnv{
		DB:       database,
		Services: service.NewServices(database, slog.Default(), "test-secret", "test-api-key"),
		DBName:   path,
	}
}
