---
name: adding-cli-commands
description: Add Cobra subcommands to the CLI, wire config/database access, and test behavior.
license: MIT
compatibility: Requires Go {{ cookiecutter.go_version }} and cobra.
---

# Adding CLI Commands

The CLI entry point is `cmd/cli/main.go`; commands live in `internal/cli/`.
`NewRootCommand` registers subcommands such as `migrate` and `version`.

## Workflow

1. Add `internal/cli/<command>.go` with a `new<Command>Command(...) *cobra.Command`.
2. Use `RunE` and return errors; `main` logs and exits non-zero.
3. Register the command in `internal/cli/root.go`.
4. Load configuration with `config.Load()` and validate with `cfg.Validate()`
   (and `ValidateForProduction()` when appropriate).
5. For database commands, open the database through `internal/db` and use the
   embedded migrations from `migrations.For(driver)`; do not duplicate goose
   provider setup. `internal/cli/migrate.go` shows the pattern.
6. Add tests for non-trivial command logic.

```go
func newWidgetsCommand(logger *slog.Logger) *cobra.Command {
    return &cobra.Command{
        Use:   "widgets",
        Short: "Manage widgets",
        RunE: func(cmd *cobra.Command, args []string) error {
            cfg, err := config.Load()
            if err != nil {
                return fmt.Errorf("load config: %w", err)
            }
            if err = cfg.Validate(); err != nil {
                return fmt.Errorf("validate config: %w", err)
            }
            logger.Info("widgets command", slog.Int("args", len(args)))
            return nil
        },
    }
}
```

Register in `NewRootCommand`:

```go
cmd.AddCommand(newWidgetsCommand(logger))
```

## Built-in commands

- `just build-cli` / `just run-cli`
- `./bin/cli version` prints version, commit, and build date.
- `./bin/cli migrate up|down|status` uses the same provider, advisory lock, and
  timeout as startup migrations and `cmd/migrate`.

## Common failures

- Re-creating goose providers manually instead of using `internal/db`: lock
  and timeout behavior diverges. Reuse the helpers.
- Calling `os.Exit` inside command logic: return errors so callers and tests
  can handle them.
- Reading migration files from the working directory: use the embedded
  `migrations` package so distroless images and arbitrary working directories
  work.
