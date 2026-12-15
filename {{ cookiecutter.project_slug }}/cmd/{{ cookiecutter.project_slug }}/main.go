package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"{{ cookiecutter.import_path }}/internal/app"
	"{{ cookiecutter.import_path }}/internal/config"

	_ "github.com/danielgtaylor/huma/v2/formats/cbor"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "{{ cookiecutter.project_slug }}: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if err = cfg.Validate(); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}
	var level slog.Level
	if err = level.UnmarshalText([]byte(cfg.Log.Level)); err != nil {
		level = slog.LevelInfo
	}
	var logHandler slog.Handler
	if cfg.Log.Format == "json" {
		logHandler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})
	} else {
		logHandler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level})
	}
	logger := slog.New(logHandler)
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	opts := app.Options{Config: cfg, Logger: logger}
{% if cookiecutter.include_frontend == "y" %}
	opts.SPA = spaHandler()
{% endif %}
	application, err := app.Build(ctx, opts)
	if err != nil {
		return err
	}
	if err := application.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}
