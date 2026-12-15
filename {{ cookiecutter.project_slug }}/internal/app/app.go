// Package app is the composition root. It constructs every dependency in
// order and owns their lifecycle.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
{% if cookiecutter.include_orm == "y" %}

	"{{ cookiecutter.import_path }}/internal/db"
	"{{ cookiecutter.import_path }}/internal/service"
	"{{ cookiecutter.import_path }}/migrations"
{% endif %}{% if cookiecutter.include_workers == "y" %}
	"{{ cookiecutter.import_path }}/internal/worker"

	"github.com/hibiken/asynq"
{% endif %}
	"{{ cookiecutter.import_path }}/internal/config"
	"{{ cookiecutter.import_path }}/internal/handler"
)

// Options configures Build.
type Options struct {
	Config *config.Config
	Logger *slog.Logger
{% if cookiecutter.include_frontend == "y" %}
	// SPA serves the embedded frontend. Nil disables the SPA fallback.
	SPA http.Handler
{% endif %}
}

// App owns the constructed runtime and shuts it down in reverse order.
type App struct {
	cfg    *config.Config
	logger *slog.Logger
	server *handler.Server
	http   *http.Server
{% if cookiecutter.include_orm == "y" %}
	db       *db.DB
	services *service.Services
{% endif %}{% if cookiecutter.include_workers == "y" %}
	asynq *asynq.Server
{% endif %}
}

// Build constructs the application graph.
func Build(ctx context.Context, opts Options) (*App, error) {
	cfg := opts.Config
	logger := opts.Logger
	if cfg == nil {
		return nil, errors.New("app: config is required")
	}
	if logger == nil {
		logger = slog.Default()
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
{% if cookiecutter.include_web == "y" %}
	if cfg.Server.Environment == "production" {
		if err := cfg.ValidateForProduction(); err != nil {
			return nil, fmt.Errorf("production config invalid: %w", err)
		}
	}
{% endif %}

{% if cookiecutter.include_orm == "y" %}
	database, err := db.Open(cfg.Database)
	if err != nil {
		return nil, err
	}
	migrationFS, err := migrations.For(cfg.Database.Driver)
	if err != nil {
		_ = database.Close()
		return nil, err
	}
	migrationTimeout := time.Duration(cfg.Database.MigrationTimeout) * time.Second
	if migrationTimeout <= 0 {
		migrationTimeout = 300 * time.Second
	}
	if err := database.Migrate(ctx, cfg.Database.Driver, migrationFS, logger, migrationTimeout); err != nil {
		_ = database.Close()
		return nil, err
	}
	services := service.NewServices(database, logger, cfg.Auth.JwtSecret, cfg.Auth.APIKey)
{% endif %}

{% if cookiecutter.include_orm == "y" %}
	server := handler.NewServer(logger, services)
{% else %}
	server := handler.NewServer(logger)
{% endif %}
{% if cookiecutter.include_orm == "y" and cookiecutter.include_frontend == "y" %}
	router := newRouter(cfg, logger, server, database, opts.SPA)
{% elif cookiecutter.include_orm == "y" %}
	router := newRouter(cfg, logger, server, database)
{% elif cookiecutter.include_frontend == "y" %}
	router := newRouter(cfg, logger, server, opts.SPA)
{% else %}
	router := newRouter(cfg, logger, server)
{% endif %}
	httpServer := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:           router,
		ReadTimeout:       time.Duration(cfg.Server.ReadTimeout) * time.Second,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      time.Duration(cfg.Server.WriteTimeout) * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	app := &App{
		cfg:    cfg,
		logger: logger,
		server: server,
		http:   httpServer,
	}
{% if cookiecutter.include_orm == "y" %}
	app.db = database
	app.services = services
{% endif %}
{% if cookiecutter.include_workers == "y" %}
	if cfg.Redis.Addr != "" {
		redisOpt := asynq.RedisClientOpt{
			Addr:     cfg.Redis.Addr,
			Password: cfg.Redis.Password,
			DB:       cfg.Redis.DB,
		}
		app.asynq = worker.NewServer(redisOpt, logger)
	}
{% endif %}
	return app, nil
}

// Run starts background workers and the HTTP listener, blocking until ctx is
// canceled or the listener fails. It always shuts down in reverse order.
func (a *App) Run(ctx context.Context) error {
{% if cookiecutter.include_workers == "y" %}
	if a.asynq != nil {
		if err := a.asynq.Start(worker.NewMux(a.logger)); err != nil {
			_ = a.Shutdown(context.Background())
			return fmt.Errorf("start worker server: %w", err)
		}
		a.logger.Info("worker server started")
	}
{% endif %}

	errCh := make(chan error, 1)
	go func() {
		a.logger.Info("server starting", slog.String("addr", a.http.Addr))
		if err := a.http.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	var runErr error
	select {
	case <-ctx.Done():
		a.logger.Info("shutting down")
	case runErr = <-errCh:
		a.logger.Info("shutting down after server error", "error", runErr)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := a.Shutdown(shutdownCtx); err != nil {
		a.logger.Error("shutdown failed", slog.String("error", err.Error()))
		if runErr == nil {
			runErr = err
		}
	} else {
		a.logger.Info("shutdown complete")
	}
	return runErr
}

// Shutdown stops the listener first, then background work and the database.
func (a *App) Shutdown(ctx context.Context) error {
	return ShutdownAll(ctx, a.closers())
}

// closers returns shutdown steps in dependency order.
func (a *App) closers() []Closer {
	closers := []Closer{
		{Name: "http", Close: a.http.Shutdown},
	}
{% if cookiecutter.include_workers == "y" %}
	if a.asynq != nil {
		closers = append(closers, Closer{Name: "worker", Close: func(context.Context) error {
			a.asynq.Shutdown()
			return nil
		}})
	}
{% endif %}
{% if cookiecutter.include_orm == "y" %}
	if a.db != nil {
		closers = append(closers, Closer{Name: "database", Close: func(context.Context) error {
			return a.db.Close()
		}})
	}
{% endif %}
	return closers
}
